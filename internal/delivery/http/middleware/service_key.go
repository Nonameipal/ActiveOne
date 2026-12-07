package middleware

import (
	"crypto/subtle"
	"net/http"

	authlib "github.com/Nonameipal/AO"

	"ActiveOne/internal/delivery/http/response"
	"ActiveOne/internal/errs"
)

const serviceKeyHeader = "X-Service-Key"

type AdminAccess struct {
	authMiddleware *authlib.Middleware
	serviceKey     []byte
}

func NewAdminAccess(authMiddleware *authlib.Middleware, serviceKey string) *AdminAccess {
	return &AdminAccess{authMiddleware: authMiddleware, serviceKey: []byte(serviceKey)}
}

func (a *AdminAccess) Require(next http.Handler) http.Handler {
	superAdmin := a.authMiddleware.RequireAuth(a.authMiddleware.RequireRoles(authlib.RoleSuperAdmin)(next))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get(serviceKeyHeader)
		if key == "" {
			superAdmin.ServeHTTP(w, r)
			return
		}
		if len(a.serviceKey) == 0 || subtle.ConstantTimeCompare([]byte(key), a.serviceKey) != 1 {
			response.HandleError(w, errs.ErrUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
