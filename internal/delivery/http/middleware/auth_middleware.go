package middleware

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"ActiveOne/internal/delivery/http/response"
	"ActiveOne/internal/domain"
	"ActiveOne/internal/errs"
	"ActiveOne/internal/service/ports"
)

type claimsContextKey struct{}

type AuthMiddleware struct {
	tokenSvc ports.TokenService
}

func NewAuthMiddleware(tokenSvc ports.TokenService) *AuthMiddleware {
	return &AuthMiddleware{tokenSvc: tokenSvc}
}

// RequireAuth проверяет access-токен из заголовка Authorization: Bearer <token>
// и кладёт его содержимое в контекст запроса.
func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			response.HandleError(w, errs.ErrUnauthorized)
			return
		}
		claims, err := m.tokenSvc.ParseAccessToken(token)
		if err != nil {
			response.HandleError(w, errs.ErrTokenInvalid)
			return
		}
		ctx := context.WithValue(r.Context(), claimsContextKey{}, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireRoles пропускает только сотрудников с одной из ролей. Ставится после RequireAuth.
func (m *AuthMiddleware) RequireRoles(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok || !slices.Contains(roles, claims.Role) {
				response.HandleError(w, errs.ErrAccessDenied)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ClaimsFromContext достаёт данные пользователя в хендлере, закрытом RequireAuth.
func ClaimsFromContext(ctx context.Context) (*domain.TokenClaims, bool) {
	claims, ok := ctx.Value(claimsContextKey{}).(*domain.TokenClaims)
	return claims, ok
}
