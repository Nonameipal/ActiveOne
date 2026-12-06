package ldap

import (
	"fmt"
	"net"
	"time"

	"github.com/go-ldap/ldap/v3"

	"ActiveOne/internal/configs"
	"ActiveOne/internal/errs"
	"ActiveOne/internal/logger"
)

type Client interface {
	Authenticate(username, password string) error
}

type ldapClient struct {
	cfg     configs.ADParams
	timeout time.Duration
}

func NewClient(cfg configs.ADParams) Client {
	return &ldapClient{
		cfg:     cfg,
		timeout: time.Duration(cfg.TimeoutSeconds) * time.Second,
	}
}

func (c *ldapClient) Authenticate(username, password string) error {
	if username == "" {
		return fmt.Errorf("%w: имя пользователя не должно быть пустым", errs.ErrInvalidRequestBody)
	}
	if password == "" {
		return fmt.Errorf("%w: пароль не должен быть пустым", errs.ErrInvalidRequestBody)
	}
	log := logger.GetLogger()

	userDN := fmt.Sprintf("%s@%s", username, c.cfg.Domain)
	conn, err := ldap.DialURL(c.cfg.Server, ldap.DialWithDialer(&net.Dialer{Timeout: c.timeout}))
	if err != nil {
		log.Error().Err(err).Msg("connection error to AD")
		return errs.ErrADUnavailable
	}
	defer conn.Close()
	conn.SetTimeout(c.timeout)

	if err := conn.Bind(userDN, password); err != nil {
		// Код 49 — неверный логин или пароль (так же AD отвечает для заблокированных учёток).
		// Любая другая ошибка — проблема с AD, а не с паролем.
		if ldap.IsErrorWithCode(err, ldap.LDAPResultInvalidCredentials) {
			log.Warn().Str("login", username).Msg("invalid credentials")
			return errs.ErrInvalidCredentials
		}
		log.Error().Err(err).Str("login", username).Msg("AD bind error")
		return errs.ErrADUnavailable
	}

	log.Info().Str("login", username).Msg("user authenticated via AD")
	return nil
}
