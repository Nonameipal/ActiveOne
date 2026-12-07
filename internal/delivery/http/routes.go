package http

import (
	"net/http"
	"time"

	authlib "github.com/Nonameipal/AO"
	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "ActiveOne/docs"
	"ActiveOne/internal/configs"
	"ActiveOne/internal/delivery/http/handlers/auth"
	"ActiveOne/internal/delivery/http/handlers/employee"
	"ActiveOne/internal/delivery/http/handlers/system"
	"ActiveOne/internal/delivery/http/middleware"
	"ActiveOne/internal/delivery/http/response"
)

const requestTimeout = 15 * time.Second

type Handlers struct {
	Health    *system.HealthHandler
	JWKS      *system.JWKSHandler
	Auth      *auth.AuthHandler
	Employee  *employee.EmployeeHandler
	Directory *employee.DirectoryHandler
}

func InitRoutes(h Handlers, authMiddleware *authlib.Middleware, adminAccess *middleware.AdminAccess) http.Handler {
	r := mux.NewRouter()

	r.NotFoundHandler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		response.WriteJSON(w, http.StatusNotFound, response.CommonError{Error: "маршрут не найден"})
	})
	r.MethodNotAllowedHandler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		response.WriteJSON(w, http.StatusMethodNotAllowed, response.CommonError{Error: "метод не поддерживается"})
	})

	if configs.AppSettings.AppParams.EnableSwagger {
		r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)
	}

	r.HandleFunc("/health", h.Health.Health).Methods(http.MethodGet)
	r.HandleFunc("/ready", h.Health.Ready).Methods(http.MethodGet)
	r.HandleFunc("/.well-known/jwks.json", h.JWKS.GetJWKS).Methods(http.MethodGet)
	r.HandleFunc("/.well-known/openid-configuration", h.JWKS.GetOpenIDConfiguration).Methods(http.MethodGet)

	r.HandleFunc("/auth/login", h.Auth.Login).Methods(http.MethodPost)
	r.Handle("/auth/refresh", middleware.OriginCheckMiddleware(http.HandlerFunc(h.Auth.Refresh))).Methods(http.MethodPost)
	r.Handle("/auth/logout", middleware.OriginCheckMiddleware(http.HandlerFunc(h.Auth.Logout))).Methods(http.MethodPost)

	authorized := func(handler http.HandlerFunc) http.Handler {
		return authMiddleware.RequireAuth(handler)
	}

	admin := func(handler http.HandlerFunc) http.Handler {
		return adminAccess.Require(handler)
	}

	r.Handle("/auth/logout-all", authorized(h.Auth.LogoutAll)).Methods(http.MethodPost)
	r.Handle("/auth/me", authorized(h.Employee.Me)).Methods(http.MethodGet)

	r.Handle("/auth/employees", admin(h.Employee.GetAll)).Methods(http.MethodGet)
	r.Handle("/auth/employees", admin(h.Employee.Create)).Methods(http.MethodPost)
	r.Handle("/auth/employees/{id:[0-9]+}", admin(h.Employee.GetByID)).Methods(http.MethodGet)
	r.Handle("/auth/employees/{id:[0-9]+}", admin(h.Employee.Update)).Methods(http.MethodPatch)

	r.Handle("/auth/departments", admin(h.Directory.GetDepartments)).Methods(http.MethodGet)
	r.Handle("/auth/departments", admin(h.Directory.CreateDepartment)).Methods(http.MethodPost)
	r.Handle("/auth/departments/{id:[0-9]+}", admin(h.Directory.UpdateDepartment)).Methods(http.MethodPatch)
	r.Handle("/auth/departments/{id:[0-9]+}", admin(h.Directory.DeleteDepartment)).Methods(http.MethodDelete)

	r.Handle("/auth/sub-departments", admin(h.Directory.GetSubDepartments)).Methods(http.MethodGet)
	r.Handle("/auth/sub-departments", admin(h.Directory.CreateSubDepartment)).Methods(http.MethodPost)
	r.Handle("/auth/sub-departments/{id:[0-9]+}", admin(h.Directory.UpdateSubDepartment)).Methods(http.MethodPatch)
	r.Handle("/auth/sub-departments/{id:[0-9]+}", admin(h.Directory.DeleteSubDepartment)).Methods(http.MethodDelete)

	r.Handle("/auth/positions", admin(h.Directory.GetPositions)).Methods(http.MethodGet)
	r.Handle("/auth/positions", admin(h.Directory.CreatePosition)).Methods(http.MethodPost)
	r.Handle("/auth/positions/{id:[0-9]+}", admin(h.Directory.UpdatePosition)).Methods(http.MethodPatch)
	r.Handle("/auth/positions/{id:[0-9]+}", admin(h.Directory.DeletePosition)).Methods(http.MethodDelete)

	var handler http.Handler = r
	handler = http.TimeoutHandler(handler, requestTimeout, `{"error":"превышено время ожидания"}`)
	handler = middleware.RecoverMiddleware(handler)
	handler = middleware.LoggerMiddleware(handler)
	return handler
}
