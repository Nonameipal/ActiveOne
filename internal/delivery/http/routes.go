package http

import (
	"net/http"
	"time"

	"github.com/gorilla/mux"

	"ActiveOne/internal/delivery/http/handlers/system"
	"ActiveOne/internal/delivery/http/middleware"
	"ActiveOne/internal/delivery/http/response"
)

const requestTimeout = 15 * time.Second

type Handlers struct {
	Health *system.HealthHandler
	JWKS   *system.JWKSHandler
}

func InitRoutes(h Handlers) http.Handler {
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

	// Следующий этап:
	// r.HandleFunc("/auth/login", h.Auth.Login).Methods(http.MethodPost)
	// r.HandleFunc("/auth/refresh", h.Auth.Refresh).Methods(http.MethodPost)
	// r.HandleFunc("/auth/logout", h.Auth.Logout).Methods(http.MethodPost)

	var handler http.Handler = r
	handler = http.TimeoutHandler(handler, requestTimeout, `{"error":"превышено время ожидания"}`)
	handler = middleware.RecoverMiddleware(handler)
	handler = middleware.LoggerMiddleware(handler)
	return handler
}
