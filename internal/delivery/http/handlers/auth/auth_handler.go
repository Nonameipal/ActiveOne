package auth

import (
	"errors"
	"net/http"
	"strings"
	"time"

	authlib "github.com/Nonameipal/AO"

	"ActiveOne/internal/delivery/dto"
	"ActiveOne/internal/delivery/http/middleware"
	"ActiveOne/internal/delivery/http/response"
	"ActiveOne/internal/errs"
	"ActiveOne/internal/service/ports"
)

const refreshCookieName = "refresh_token"

type AuthHandler struct {
	svc ports.AuthService
}

func NewAuthHandler(svc ports.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// @Summary Вход в систему
// @Description Проверяет логин и пароль через AD. Access-токен в теле ответа, refresh-токен в httpOnly cookie.
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body dto.LoginRequest true "Логин и пароль"
// @Success 200 {object} dto.TokenResponse
// @Failure 400 {object} response.CommonError
// @Failure 401 {object} response.CommonError "Неверный логин или пароль"
// @Failure 403 {object} response.CommonError "Сотрудник не найден или деактивирован"
// @Failure 503 {object} response.CommonError "AD недоступна"
// @Router /auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := response.DecodeJSON(w, r, &req); err != nil {
		response.HandleError(w, errs.ErrInvalidRequestBody)
		return
	}
	login := strings.TrimSpace(req.Login)
	if login == "" || req.Password == "" {
		response.WriteJSON(w, http.StatusBadRequest, response.CommonError{Error: "Поля login и password обязательны"})
		return
	}

	result, err := h.svc.Login(r.Context(), login, req.Password, r.UserAgent(), middleware.GetClientIP(r))
	if err != nil {
		response.HandleError(w, err)
		return
	}
	writeTokens(w, result)
}

// @Summary Обновить access-токен
// @Description Берёт refresh-токен из cookie refresh_token (ставится при входе, отправляется браузером сам), выдаёт новый access-токен и новый refresh-токен в cookie.
// @Tags Auth
// @Produce json
// @Success 200 {object} dto.TokenResponse
// @Failure 401 {object} response.CommonError
// @Failure 403 {object} response.CommonError
// @Router /auth/refresh [post]
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	refreshToken := readRefreshCookie(r)
	if refreshToken == "" {
		response.HandleError(w, errs.ErrUnauthorized)
		return
	}

	result, err := h.svc.Refresh(r.Context(), refreshToken, r.UserAgent(), middleware.GetClientIP(r))
	if err != nil {
		if errors.Is(err, errs.ErrTokenInvalid) || errors.Is(err, errs.ErrTokenReused) {
			clearRefreshCookie(w)
		}
		response.HandleError(w, err)
		return
	}
	writeTokens(w, result)
}

// @Summary Выход
// @Description Закрывает текущую сессию (по cookie refresh_token) и удаляет cookie.
// @Tags Auth
// @Success 204
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if refreshToken := readRefreshCookie(r); refreshToken != "" {
		if err := h.svc.Logout(r.Context(), refreshToken); err != nil {
			response.HandleError(w, err)
			return
		}
	}
	clearRefreshCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

// @Summary Выход со всех устройств
// @Description Закрывает все сессии текущего сотрудника. Требует access-токен.
// @Tags Auth
// @Security BearerAuth
// @Success 204
// @Failure 401 {object} response.CommonError
// @Router /auth/logout-all [post]
func (h *AuthHandler) LogoutAll(w http.ResponseWriter, r *http.Request) {
	claims, ok := authlib.ClaimsFromContext(r.Context())
	if !ok {
		response.HandleError(w, errs.ErrUnauthorized)
		return
	}
	if err := h.svc.LogoutAll(r.Context(), claims.EmployeeID); err != nil {
		response.HandleError(w, err)
		return
	}
	clearRefreshCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func writeTokens(w http.ResponseWriter, result ports.LoginResult) {
	// Пустой RefreshToken — повторный запрос в льготный период: cookie уже обновлена первым запросом.
	if result.RefreshToken != "" {
		setRefreshCookie(w, result.RefreshToken, result.RefreshTokenExpires)
	}
	employee := dto.NewEmployeeResponse(result.Employee)
	response.WriteJSON(w, http.StatusOK, dto.TokenResponse{
		AccessToken: result.AccessToken,
		TokenType:   "Bearer",
		ExpiresIn:   int(time.Until(result.AccessTokenExpires).Seconds()),
		ExpiresAt:   result.AccessTokenExpires,
		Employee:    &employee,
	})
}

func readRefreshCookie(r *http.Request) string {
	cookie, err := r.Cookie(refreshCookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

func setRefreshCookie(w http.ResponseWriter, token string, expiresAt time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    token,
		Path:     "/auth",
		Expires:  expiresAt,
		MaxAge:   int(time.Until(expiresAt).Seconds()),
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
}

func clearRefreshCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     "/auth",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
}
