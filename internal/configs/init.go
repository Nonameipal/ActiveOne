package configs

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

var AppSettings Configs

func Load() error {
	_ = godotenv.Load(".env")

	var errs []error
	required := func(key string) string {
		value, err := envRequired(key)
		if err != nil {
			errs = append(errs, err)
		}
		return value
	}

	AppSettings = Configs{
		AppParams: AppParams{
			PortRun:        envString("SERVER_PORT", "8000"),
			Debug:          envBool("APP_DEBUG", false),
			AllowedOrigins: envCSV("AUTH_ALLOWED_ORIGINS"),
			TrustedProxies: envCSV("TRUSTED_PROXIES"),
			ServiceAPIKey:  envString("SERVICE_API_KEY", ""),
			EnableSwagger:  envBool("ENABLE_SWAGGER", false),
		},
		PostgresParams: PostgresParams{
			Host:        envString("POSTGRES_HOST", "localhost"),
			Port:        envString("POSTGRES_PORT", "5432"),
			User:        required("POSTGRES_USER"),
			Password:    required("POSTGRES_PASSWORD"),
			Database:    required("POSTGRES_DATABASE"),
			SSLMode:     envString("POSTGRES_SSLMODE", "disable"),
			AutoMigrate: envBool("DB_AUTO_MIGRATE", true),
		},
		ADParams: ADParams{
			Server:         required("AD_SERVER"),
			Domain:         required("AD_DOMAIN"),
			TimeoutSeconds: envInt("AD_TIMEOUT_SECONDS", 5),
		},
		AuthParams: AuthParams{
			KeysDir:               required("JWT_KEYS_DIR"),
			ActiveKID:             required("JWT_ACTIVE_KID"),
			Issuer:                envString("JWT_ISSUER", "auth-service"),
			Audience:              envString("JWT_AUDIENCE", "internal"),
			JWKSURL:               envString("JWT_JWKS_URL", "http://auth-service:8000/.well-known/jwks.json"),
			AccessTokenTtlMinutes: envInt("ACCESS_TOKEN_TTL_MINUTES", 10),
			RefreshTokenTtlDays:   envInt("REFRESH_TOKEN_TTL_DAYS", 14),
		},
	}

	return errors.Join(errs...)
}

func envString(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func envRequired(key string) (string, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return "", fmt.Errorf("%s is empty", key)
	}
	return value, nil
}

func envInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	result, err := strconv.Atoi(value)
	if err != nil || result <= 0 {
		return fallback
	}
	return result
}

func envBool(key string, fallback bool) bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch value {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

func envCSV(key string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	res := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			res = append(res, trimmed)
		}
	}
	return res
}
