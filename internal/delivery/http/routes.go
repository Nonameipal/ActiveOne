package http

import (
	"net/http"
	"time"

	"github.com/gorilla/mux"

	"ActiveOne/internal/delivery/http/handlers/auth"
	"ActiveOne/internal/delivery/http/handlers/employee"
	"ActiveOne/internal/delivery/http/handlers/system"
	"ActiveOne/internal/delivery/http/middleware"
	"ActiveOne/internal/delivery/http/response"
	"ActiveOne/internal/domain"
)

const requestTimeout = 15 * time.Second

type Handlers struct {
	Health    *system.HealthHandler
	JWKS      *system.JWKSHandler
	Auth      *auth.AuthHandler
	Employee  *employee.EmployeeHandler
	Directory *employee.DirectoryHandler
}

func InitRoutes(h Handlers, authMiddleware *middleware.AuthMiddleware) http.Handler {
	r := mux.NewRouter()

	r.NotFoundHandler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		response.WriteJSON(w, http.StatusNotFound, response.CommonError{Error: "маршрут не найден"})
	})
	r.MethodNotAllowedHandler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		response.WriteJSON(w, http.StatusMethodNotAllowed, response.CommonError{Error: "метод не поддерживается"})
	})

	r.HandleFunc("/health", h.Health.Health).Methods(http.MethodGet)
	r.HandleFunc("/ready", h.Health.Ready).Methods(http.MethodGet)
	r.HandleFunc("/.well-known/jwks.json", h.JWKS.GetJWKS).Methods(http.MethodGet)
	r.HandleFunc("/.well-known/openid-configuration", h.JWKS.GetOpenIDConfiguration).Methods(http.MethodGet)

	r.HandleFunc("/auth/login", h.Auth.Login).Methods(http.MethodPost)
	r.Handle("/auth/refresh", middleware.OriginCheckMiddleware(http.HandlerFunc(h.Auth.Refresh))).Methods(http.MethodPost)
	r.Handle("/auth/logout", middleware.OriginCheckMiddleware(http.HandlerFunc(h.Auth.Logout))).Methods(http.MethodPost)

	// Любой авторизованный сотрудник.
	authorized := func(handler http.HandlerFunc) http.Handler {
		return authMiddleware.RequireAuth(handler)
	}
	// Только super_admin.
	superAdmin := func(handler http.HandlerFunc) http.Handler {
		return authMiddleware.RequireAuth(authMiddleware.RequireRoles(domain.RoleSuperAdmin)(handler))
	}

	r.Handle("/auth/logout-all", authorized(h.Auth.LogoutAll)).Methods(http.MethodPost)
	r.Handle("/auth/me", authorized(h.Employee.Me)).Methods(http.MethodGet)

	r.Handle("/auth/employees", superAdmin(h.Employee.GetAll)).Methods(http.MethodGet)
	r.Handle("/auth/employees/{id:[0-9]+}", superAdmin(h.Employee.GetByID)).Methods(http.MethodGet)
	r.Handle("/auth/departments", superAdmin(h.Directory.GetDepartments)).Methods(http.MethodGet)
	r.Handle("/auth/sub-departments", superAdmin(h.Directory.GetSubDepartments)).Methods(http.MethodGet)
	r.Handle("/auth/positions", superAdmin(h.Directory.GetPositions)).Methods(http.MethodGet)

	var handler http.Handler = r
	handler = http.TimeoutHandler(handler, requestTimeout, `{"error":"превышено время ожидания"}`)
	handler = middleware.RecoverMiddleware(handler)
	handler = middleware.LoggerMiddleware(handler)
	return handler
}
