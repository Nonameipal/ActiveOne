package middleware

import (
	"net"
	"net/http"
	"runtime/debug"
	"slices"
	"strings"

	"ActiveOne/internal/configs"
	"ActiveOne/internal/delivery/http/response"
	"ActiveOne/internal/logger"
)

func RecoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			if rec == http.ErrAbortHandler {
				panic(rec)
			}
			logger.GetLogger().Error().
				Interface("panic", rec).
				Str("path", r.URL.Path).
				Bytes("stack", debug.Stack()).
				Msg("panic recovered")
			response.WriteJSON(w, http.StatusInternalServerError, response.CommonError{Error: "внутренняя ошибка сервера"})
		}()
		next.ServeHTTP(w, r)
	})
}

func OriginCheckMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		allowed := configs.AppSettings.AppParams.AllowedOrigins
		if origin == "" || len(allowed) == 0 || slices.Contains(allowed, origin) {
			next.ServeHTTP(w, r)
			return
		}
		logger.GetLogger().Warn().Str("origin", origin).Str("path", r.URL.Path).Msg("request from disallowed origin")
		response.WriteJSON(w, http.StatusForbidden, response.CommonError{Error: "запрос с недопустимого источника"})
	})
}

func GetClientIP(r *http.Request) string {
	remoteIP, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		remoteIP = r.RemoteAddr
	}
	if !isTrustedProxy(remoteIP) {
		return remoteIP
	}
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded == "" {
		return remoteIP
	}
	parts := strings.Split(forwarded, ",")
	clientIP := strings.TrimSpace(parts[len(parts)-1])
	if net.ParseIP(clientIP) == nil {
		return remoteIP
	}
	return clientIP
}

func isTrustedProxy(ip string) bool {
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return false
	}
	for _, trusted := range configs.AppSettings.AppParams.TrustedProxies {
		if strings.Contains(trusted, "/") {
			if _, network, err := net.ParseCIDR(trusted); err == nil && network.Contains(parsed) {
				return true
			}
			continue
		}
		if trustedIP := net.ParseIP(trusted); trustedIP != nil && trustedIP.Equal(parsed) {
			return true
		}
	}
	return false
}
