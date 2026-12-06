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

// RecoverMiddleware перехватывает панику в хендлере, чтобы сервер не падал.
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

// OriginCheckMiddleware защищает эндпоинты, которые работают по cookie (refresh, logout),
// от запросов с чужих сайтов (CSRF). Пропускает запросы без Origin (не из браузера)
// и запросы с доменов из AUTH_ALLOWED_ORIGINS. Если список пуст, проверка выключена.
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

// GetClientIP берёт IP из X-Forwarded-For только если запрос пришёл от доверенного прокси
// (gateway из TRUSTED_PROXIES). Иначе заголовок мог подставить сам клиент, и rate limit
// по IP обходился бы подменой заголовка.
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
	// Берём последний адрес: его добавил наш gateway, остальные мог прислать клиент.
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
