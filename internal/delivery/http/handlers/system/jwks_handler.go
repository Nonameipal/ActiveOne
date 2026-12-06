package system

import (
	"encoding/json"
	"net/http"

	"ActiveOne/internal/configs"
	"ActiveOne/internal/keys"
)

type JWKSHandler struct {
	jwksBody   []byte
	openIDBody []byte
}

type openIDConfiguration struct {
	Issuer                           string   `json:"issuer"`
	JWKSURI                          string   `json:"jwks_uri"`
	IDTokenSigningAlgValuesSupported []string `json:"id_token_signing_alg_values_supported"`
}

// Ключи меняются только при перезапуске, поэтому JSON собирается один раз.
func NewJWKSHandler(keySet *keys.KeySet) (*JWKSHandler, error) {
	jwksBody, err := json.Marshal(keySet.JWKS())
	if err != nil {
		return nil, err
	}
	params := configs.AppSettings.AuthParams
	openIDBody, err := json.Marshal(openIDConfiguration{
		Issuer:                           params.Issuer,
		JWKSURI:                          params.JWKSURL,
		IDTokenSigningAlgValuesSupported: []string{"RS256"},
	})
	if err != nil {
		return nil, err
	}
	return &JWKSHandler{jwksBody: jwksBody, openIDBody: openIDBody}, nil
}

// @Summary Публичные ключи для проверки токенов
// @Description Сервисы скачивают ключи отсюда и проверяют подпись access-токена сами.
// @Tags System
// @Produce json
// @Success 200 {object} keys.JWKS
// @Router /.well-known/jwks.json [get]
func (h *JWKSHandler) GetJWKS(w http.ResponseWriter, _ *http.Request) {
	writeCachedJSON(w, h.jwksBody)
}

// @Summary Метаданные для .NET-сервисов
// @Description Нужен стандартной проверке JWT в ASP.NET Core: по нему она находит адрес JWKS.
// @Tags System
// @Produce json
// @Router /.well-known/openid-configuration [get]
func (h *JWKSHandler) GetOpenIDConfiguration(w http.ResponseWriter, _ *http.Request) {
	writeCachedJSON(w, h.openIDBody)
}

func writeCachedJSON(w http.ResponseWriter, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}
