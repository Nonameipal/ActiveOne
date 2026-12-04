package system

import (
	"encoding/json"
	"net/http"

	"ActiveOne/internal/keys"
)

type JWKSHandler struct {
	body []byte
}

// Ключи меняются только при перезапуске, поэтому JSON собирается один раз.
func NewJWKSHandler(keySet *keys.KeySet) (*JWKSHandler, error) {
	body, err := json.Marshal(keySet.JWKS())
	if err != nil {
		return nil, err
	}
	return &JWKSHandler{body: body}, nil
}

// @Summary Публичные ключи для проверки токенов
// @Description Сервисы скачивают ключи отсюда и проверяют подпись access-токена сами.
// @Tags System
// @Produce json
// @Success 200 {object} keys.JWKS
// @Router /.well-known/jwks.json [get]
func (h *JWKSHandler) GetJWKS(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(h.body)
}
