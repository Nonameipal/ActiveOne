package middleware

import (
	"crypto/subtle"
	"net/http"

	authlib "github.com/Nonameipal/AO"

	"ActiveOne/internal/delivery/http/response"
	"ActiveOne/internal/errs"
)

const serviceKeyHeader = "X-Service-Key"

type Access struct {
	authMiddleware *authlib.Middleware
	serviceKey     []byte
}

func NewAccess(authMiddleware *authlib.Middleware, serviceKey string) *Access {
	return &Access{authMiddleware: authMiddleware, serviceKey: []byte(serviceKey)}
}

func (a *Access) RequireAdmin(next http.Handler) http.Handler {
	return a.withServiceKey(next, a.authMiddleware.RequireAuth(a.authMiddleware.RequireRoles(authlib.RoleSuperAdmin)(next)))
}

func (a *Access) RequireAuth(next http.Handler) http.Handler {
	return a.withServiceKey(next, a.authMiddleware.RequireAuth(next))
}

func (a *Access) withServiceKey(next, withoutKey http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get(serviceKeyHeader)
		if key == "" {
			withoutKey.ServeHTTP(w, r)
			return
		}
		if len(a.serviceKey) == 0 || subtle.ConstantTimeCompare([]byte(key), a.serviceKey) != 1 {
			response.HandleError(w, errs.ErrUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
