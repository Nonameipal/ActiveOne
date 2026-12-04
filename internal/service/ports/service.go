package ports

import (
	"time"

	"ActiveOne/internal/domain"
)

type TokenService interface {
	// IssueAccessToken заполняет iss, aud, iat, exp, jti и подписывает токен активным ключом.
	IssueAccessToken(claims domain.TokenClaims) (token string, expiresAt time.Time, err error)
	ParseAccessToken(token string) (*domain.TokenClaims, error)
	// NewRefreshToken возвращает токен для клиента и его sha256-хеш для БД.
	NewRefreshToken() (token, tokenHash string, err error)
	HashRefreshToken(token string) string
}
