package dto

import "time"

type LoginRequest struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

// TokenResponse — ответ на вход и обновление токена. Refresh-токен в тело не попадает,
// он приходит в httpOnly cookie.
type TokenResponse struct {
	AccessToken string            `json:"accessToken"`
	TokenType   string            `json:"tokenType"`
	ExpiresIn   int               `json:"expiresIn"`
	ExpiresAt   time.Time         `json:"expiresAt"`
	Employee    *EmployeeResponse `json:"employee"`
}
