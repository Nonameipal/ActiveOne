package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"ActiveOne/internal/configs"
	"ActiveOne/internal/domain"
	"ActiveOne/internal/errs"
	"ActiveOne/internal/keys"
	"ActiveOne/internal/service/ports"
)

type tokenService struct {
	keySet *keys.KeySet
}

func NewTokenService(keySet *keys.KeySet) ports.TokenService {
	return &tokenService{keySet: keySet}
}

func (s *tokenService) IssueAccessToken(claims domain.TokenClaims) (string, time.Time, error) {
	params := configs.AppSettings.AuthParams
	now := time.Now()
	expiresAt := now.Add(time.Duration(params.AccessTokenTtlMinutes) * time.Minute)

	claims.Issuer = params.Issuer
	claims.Audience = jwt.ClaimStrings{params.Audience}
	claims.IssuedAt = jwt.NewNumericDate(now)
	claims.ExpiresAt = jwt.NewNumericDate(expiresAt)
	claims.ID = uuid.NewString()

	activeKey := s.keySet.ActiveKey()
	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
	token.Header["kid"] = activeKey.KID

	signed, err := token.SignedString(activeKey.Private)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("sign access token: %w", err)
	}
	return signed, expiresAt, nil
}

func (s *tokenService) ParseAccessToken(tokenString string) (*domain.TokenClaims, error) {
	params := configs.AppSettings.AuthParams
	var claims domain.TokenClaims

	_, err := jwt.ParseWithClaims(tokenString, &claims, s.publicKeyByKID,
		jwt.WithValidMethods([]string{jwt.SigningMethodEdDSA.Alg()}),
		jwt.WithIssuer(params.Issuer),
		jwt.WithAudience(params.Audience),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errs.ErrTokenInvalid, err)
	}
	return &claims, nil
}

func (s *tokenService) publicKeyByKID(token *jwt.Token) (interface{}, error) {
	kid, _ := token.Header["kid"].(string)
	publicKey, ok := s.keySet.PublicKey(kid)
	if !ok {
		return nil, fmt.Errorf("unknown kid %q", kid)
	}
	return publicKey, nil
}

func (s *tokenService) NewRefreshToken() (string, string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", "", fmt.Errorf("generate refresh token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	return token, s.HashRefreshToken(token), nil
}

func (s *tokenService) HashRefreshToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
