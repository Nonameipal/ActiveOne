package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	authlib "github.com/Nonameipal/AO"

	"ActiveOne/internal/configs"
	delivery "ActiveOne/internal/delivery/http"
	"ActiveOne/internal/delivery/http/handlers/auth"
	"ActiveOne/internal/delivery/http/handlers/employee"
	"ActiveOne/internal/delivery/http/handlers/system"
	"ActiveOne/internal/delivery/http/middleware"
	"ActiveOne/internal/infrastructure/database"
	"ActiveOne/internal/keys"
	"ActiveOne/internal/ldap"
	"ActiveOne/internal/logger"
	"ActiveOne/internal/repository"
	"ActiveOne/internal/service"
)

// @title Auth Service API
// @version 1.0
// @description Вход сотрудников через Active Directory, токены и данные сотрудников для сервисов ActiveOne.
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите: Bearer <accessToken> (из /auth/login)

// @securityDefinitions.apikey ServiceKey
// @in header
// @name X-Service-Key
// @description Ключ внутреннего сервиса (SERVICE_API_KEY)

func Run() error {
	log := logger.GetLogger()
	if err := configs.Load(); err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	logger.Configure(configs.AppSettings.AppParams.Debug)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	authParams := configs.AppSettings.AuthParams
	keySet, err := keys.LoadKeys(authParams.KeysDir, authParams.ActiveKID)
	if err != nil {
		return fmt.Errorf("load signing keys: %w", err)
	}
	log.Info().Str("active_kid", keySet.ActiveKey().KID).Int("keys", len(keySet.AllKeys())).Msg("signing keys loaded")

	gormDB, err := database.InitConnection(ctx)
	if err != nil {
		return err
	}
	defer database.CloseConnection(gormDB)

	employeeRepo := repository.NewEmployeeRepository(gormDB)
	refreshTokenRepo := repository.NewRefreshTokenRepository(gormDB)
	tokenSvc := service.NewTokenService(keySet)
	ldapClient := ldap.NewClient(configs.AppSettings.ADParams)
	authSvc := service.NewAuthService(employeeRepo, refreshTokenRepo, tokenSvc, ldapClient)
	authHandler := auth.NewAuthHandler(authSvc)
	authMiddleware := authlib.NewWithKeys(authlib.Config{
		Issuer:   authParams.Issuer,
		Audience: authParams.Audience,
	}, keySet)

	directoryRepo := repository.NewDirectoryRepository(gormDB)
	roleRepo := repository.NewRoleRepository(gormDB)

	employeeSvc := service.NewEmployeeService(employeeRepo, directoryRepo, refreshTokenRepo, roleRepo)
	employeeHandler := employee.NewEmployeeHandler(employeeSvc)

	directorySvc := service.NewDirectoryService(directoryRepo)
	directoryHandler := employee.NewDirectoryHandler(directorySvc)

	roleSvc := service.NewRoleService(roleRepo, employeeRepo)
	roleHandler := employee.NewRoleHandler(roleSvc)

	healthHandler := system.NewHealthHandler(gormDB)
	jwksHandler, err := system.NewJWKSHandler(keySet)
	if err != nil {
		return err
	}

	router := delivery.InitRoutes(delivery.Handlers{
		Health:    healthHandler,
		JWKS:      jwksHandler,
		Auth:      authHandler,
		Employee:  employeeHandler,
		Directory: directoryHandler,
		Role:      roleHandler,
	}, authMiddleware, middleware.NewAccess(authMiddleware, configs.AppSettings.AppParams.ServiceAPIKey))

	server := &http.Server{
		Addr:              ":" + configs.AppSettings.AppParams.PortRun,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Info().Str("address", server.Addr).Msg("server listening")
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		log.Info().Msg("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}
