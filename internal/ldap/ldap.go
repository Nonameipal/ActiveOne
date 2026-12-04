package ldap

import (
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/go-ldap/ldap/v3"

	"ActiveOne/internal/configs"
	"ActiveOne/internal/errs"
	"ActiveOne/internal/logger"
)

type UserInfo struct {
	LastName  string
	FirstName string
	Email     string
}

type Client interface {
	Authenticate(username, password string) (*UserInfo, error)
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

func (c *ldapClient) Authenticate(username, password string) (*UserInfo, error) {
	if username == "" {
		return nil, fmt.Errorf("%w: имя пользователя не должно быть пустым", errs.ErrInvalidRequestBody)
	}
	if password == "" {
		return nil, fmt.Errorf("%w: пароль не должен быть пустым", errs.ErrInvalidRequestBody)
	}
	log := logger.GetLogger()

	userDN := fmt.Sprintf("%s@%s", username, c.cfg.Domain)
	conn, err := ldap.DialURL(c.cfg.Server, ldap.DialWithDialer(&net.Dialer{Timeout: c.timeout}))
	if err != nil {
		log.Error().Err(err).Msg("connection error to AD")
		return nil, errs.ErrADUnavailable
	}
	defer conn.Close()
	conn.SetTimeout(c.timeout)

	if err := conn.Bind(userDN, password); err != nil {
		// Код 49 — неверный логин или пароль (так же AD отвечает для заблокированных учёток).
		// Любая другая ошибка — проблема с AD, а не с паролем.
		if ldap.IsErrorWithCode(err, ldap.LDAPResultInvalidCredentials) {
			log.Warn().Str("login", username).Msg("invalid credentials")
			return nil, errs.ErrInvalidCredentials
		}
		log.Error().Err(err).Str("login", username).Msg("AD bind error")
		return nil, errs.ErrADUnavailable
	}

	info, _ := c.searchUser(conn, username)
	if info == nil {
		info = &UserInfo{}
	}
	log.Info().Str("login", username).Msg("user authenticated via AD")
	return info, nil
}

func (c *ldapClient) searchUser(conn *ldap.Conn, username string) (*UserInfo, error) {
	baseDN := c.cfg.SearchBase
	if baseDN == "" {
		baseDN = fmt.Sprintf("DC=%s", strings.ReplaceAll(c.cfg.Domain, ".", ",DC="))
	}
	searchRequest := ldap.NewSearchRequest(
		baseDN,
		ldap.ScopeWholeSubtree,
		ldap.NeverDerefAliases,
		1,
		0,
		false,
		fmt.Sprintf("(sAMAccountName=%s)", ldap.EscapeFilter(username)),
		[]string{"sn", "givenName", "mail", "displayName"},
		nil,
	)
	sr, err := conn.Search(searchRequest)
	if err != nil {
		logger.GetLogger().Error().Err(err).Str("login", username).Msg("LDAP search error")
		return nil, fmt.Errorf("ошибка поиска в Active Directory: %w", err)
	}
	if len(sr.Entries) == 0 {
		return &UserInfo{}, nil
	}
	entry := sr.Entries[0]
	info := &UserInfo{
		LastName:  entry.GetAttributeValue("sn"),
		FirstName: entry.GetAttributeValue("givenName"),
		Email:     entry.GetAttributeValue("mail"),
	}

	if info.LastName == "" && info.FirstName == "" {
		displayName := entry.GetAttributeValue("displayName")
		parts := strings.Fields(displayName)
		switch len(parts) {
		case 1:
			info.LastName = parts[0]
		case 2:
			info.LastName, info.FirstName = parts[0], parts[1]
		default:
			if len(parts) >= 3 {
				info.LastName, info.FirstName = parts[0], parts[1]
			}
		}
	}

	return info, nil
}
