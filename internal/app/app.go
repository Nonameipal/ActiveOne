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

	"ActiveOne/internal/configs"
	delivery "ActiveOne/internal/delivery/http"
	"ActiveOne/internal/delivery/http/handlers/system"
	"ActiveOne/internal/infrastructure/database"
	"ActiveOne/internal/keys"
	"ActiveOne/internal/logger"
)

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

	healthHandler := system.NewHealthHandler(gormDB)
	jwksHandler, err := system.NewJWKSHandler(keySet)
	if err != nil {
		return err
	}

	router := delivery.InitRoutes(delivery.Handlers{
		Health: healthHandler,
		JWKS:   jwksHandler,
	})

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
