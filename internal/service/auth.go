package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"ActiveOne/internal/configs"
	"ActiveOne/internal/domain"
	"ActiveOne/internal/errs"
	"ActiveOne/internal/ldap"
	"ActiveOne/internal/service/ports"
)

// Если старый refresh-токен заменён меньше refreshGracePeriod назад, это, скорее всего,
// одновременный запрос из второй вкладки, а не кража: выдаём только новый access-токен.
const refreshGracePeriod = 20 * time.Second

type authService struct {
	employeeRepo ports.EmployeeRepository
	refreshRepo  ports.RefreshTokenRepository
	tokenSvc     ports.TokenService
	ldap         ldap.Client
}

func NewAuthService(
	employeeRepo ports.EmployeeRepository,
	refreshRepo ports.RefreshTokenRepository,
	tokenSvc ports.TokenService,
	ldap ldap.Client,
) ports.AuthService {
	return &authService{
		employeeRepo: employeeRepo,
		refreshRepo:  refreshRepo,
		tokenSvc:     tokenSvc,
		ldap:         ldap,
	}
}

func (s *authService) Login(ctx context.Context, login, password, userAgent, ip string) (ports.LoginResult, error) {
	if err := s.ldap.Authenticate(login, password); err != nil {
		return ports.LoginResult{}, err
	}

	employee, err := s.getActiveEmployee(ctx, func() (*domain.Employee, error) {
		return s.employeeRepo.GetByLogin(ctx, login)
	})
	if err != nil {
		return ports.LoginResult{}, err
	}

	result, err := s.createSession(ctx, s.refreshRepo, employee, uuid.New(), userAgent, ip)
	if err != nil {
		return ports.LoginResult{}, err
	}
	return result.LoginResult, nil
}

func (s *authService) Refresh(ctx context.Context, refreshToken, userAgent, ip string) (ports.LoginResult, error) {
	tokenHash := s.tokenSvc.HashRefreshToken(refreshToken)
	var result sessionResult
	var reused bool

	err := s.refreshRepo.Transaction(ctx, func(txRepo ports.RefreshTokenRepository) error {
		old, err := txRepo.GetByHashForUpdate(ctx, tokenHash)
		if errors.Is(err, errs.ErrNotFound) {
			return errs.ErrTokenInvalid
		}
		if err != nil {
			return err
		}

		now := time.Now()
		if old.IsRevoked() {
			if old.ReplacedBy != nil && now.Sub(*old.RevokedAt) < refreshGracePeriod {
				result, err = s.accessOnly(ctx, old.EmployeeID)
				return err
			}
			reused = true
			return txRepo.RevokeFamily(ctx, old.FamilyID, now)
		}
		if old.IsExpired(now) {
			return errs.ErrTokenInvalid
		}

		employee, err := s.getActiveEmployee(ctx, func() (*domain.Employee, error) {
			return s.employeeRepo.GetByID(ctx, old.EmployeeID)
		})
		if err != nil {
			return err
		}

		result, err = s.createSession(ctx, txRepo, employee, old.FamilyID, userAgent, ip)
		if err != nil {
			return err
		}
		return txRepo.MarkReplaced(ctx, old.ID, result.refreshTokenID, now)
	})
	if err != nil {
		return ports.LoginResult{}, err
	}
	if reused {
		return ports.LoginResult{}, errs.ErrTokenReused
	}
	return result.LoginResult, nil
}

func (s *authService) Logout(ctx context.Context, refreshToken string) error {
	tokenHash := s.tokenSvc.HashRefreshToken(refreshToken)
	return s.refreshRepo.Transaction(ctx, func(txRepo ports.RefreshTokenRepository) error {
		token, err := txRepo.GetByHashForUpdate(ctx, tokenHash)
		if errors.Is(err, errs.ErrNotFound) {
			return nil // сессии уже нет — выход всё равно успешен
		}
		if err != nil {
			return err
		}
		return txRepo.RevokeFamily(ctx, token.FamilyID, time.Now())
	})
}

func (s *authService) LogoutAll(ctx context.Context, employeeID int64) error {
	return s.refreshRepo.RevokeAllForEmployee(ctx, employeeID, time.Now())
}

// getActiveEmployee загружает сотрудника и проверяет, что он может войти.
func (s *authService) getActiveEmployee(ctx context.Context, load func() (*domain.Employee, error)) (*domain.Employee, error) {
	employee, err := load()
	if errors.Is(err, errs.ErrNotFound) {
		return nil, errs.ErrEmployeeNotFound
	}
	if err != nil {
		return nil, err
	}
	if employee.UserID == nil || employee.Login == nil {
		return nil, errs.ErrEmployeeNotFound
	}
	if !employee.IsActive {
		return nil, errs.ErrEmployeeInactive
	}
	return employee, nil
}

// sessionResult — LoginResult плюс ID новой записи refresh-токена (нужен для MarkReplaced).
type sessionResult struct {
	ports.LoginResult
	refreshTokenID uuid.UUID
}

func (s *authService) createSession(
	ctx context.Context,
	repo ports.RefreshTokenRepository,
	employee *domain.Employee,
	familyID uuid.UUID,
	userAgent, ip string,
) (sessionResult, error) {
	accessToken, accessExpires, err := s.tokenSvc.IssueAccessToken(claimsFor(employee))
	if err != nil {
		return sessionResult{}, err
	}
	refreshToken, refreshHash, err := s.tokenSvc.NewRefreshToken()
	if err != nil {
		return sessionResult{}, err
	}

	refreshTTL := time.Duration(configs.AppSettings.AuthParams.RefreshTokenTtlDays) * 24 * time.Hour
	record := &domain.RefreshToken{
		EmployeeID: employee.ID,
		FamilyID:   familyID,
		TokenHash:  refreshHash,
		ExpiresAt:  time.Now().Add(refreshTTL),
		UserAgent:  truncate(userAgent, 512),
		IP:         truncate(ip, 64),
	}
	if err := repo.Create(ctx, record); err != nil {
		return sessionResult{}, err
	}

	return sessionResult{
		LoginResult: ports.LoginResult{
			AccessToken:         accessToken,
			AccessTokenExpires:  accessExpires,
			RefreshToken:        refreshToken,
			RefreshTokenExpires: record.ExpiresAt,
			Employee:            employee,
		},
		refreshTokenID: record.ID,
	}, nil
}

func (s *authService) accessOnly(ctx context.Context, employeeID int64) (sessionResult, error) {
	employee, err := s.getActiveEmployee(ctx, func() (*domain.Employee, error) {
		return s.employeeRepo.GetByID(ctx, employeeID)
	})
	if err != nil {
		return sessionResult{}, err
	}
	accessToken, accessExpires, err := s.tokenSvc.IssueAccessToken(claimsFor(employee))
	if err != nil {
		return sessionResult{}, err
	}
	return sessionResult{LoginResult: ports.LoginResult{
		AccessToken:        accessToken,
		AccessTokenExpires: accessExpires,
		Employee:           employee,
	}}, nil
}

func claimsFor(e *domain.Employee) domain.TokenClaims {
	claims := domain.TokenClaims{
		EmployeeID:      e.ID,
		Login:           *e.Login,
		FirstName:       e.FirstName,
		LastName:        e.LastName,
		Email:           e.Email,
		DepartmentID:    e.DepartmentID,
		SubDepartmentID: e.SubDepartmentID,
		PositionID:      e.PositionID,
		Role:            e.Role,
	}
	claims.Subject = *e.UserID
	return claims
}

func truncate(s string, max int) string {
	if len(s) > max {
		return s[:max]
	}
	return s
}
