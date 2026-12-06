package ports

import (
	"context"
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

// LoginResult — результат входа или обновления токенов.
// RefreshToken пустой, если новый refresh-токен не выдавался (повторный запрос в льготный период).
type LoginResult struct {
	AccessToken         string
	AccessTokenExpires  time.Time
	RefreshToken        string
	RefreshTokenExpires time.Time
	Employee            *domain.Employee
}

type EmployeeService interface {
	GetByID(ctx context.Context, id int64) (*domain.Employee, error)
	// GetPage возвращает страницу сотрудников (нумерация с 1) и общее количество.
	GetPage(ctx context.Context, page int) ([]domain.Employee, int64, error)
}

type DirectoryService interface {
	GetDepartments(ctx context.Context) ([]domain.Department, error)
	GetSubDepartments(ctx context.Context, departmentID *int64) ([]domain.SubDepartment, error)
	GetPositions(ctx context.Context) ([]domain.Position, error)
}

type AuthService interface {
	Login(ctx context.Context, login, password, userAgent, ip string) (LoginResult, error)
	Refresh(ctx context.Context, refreshToken, userAgent, ip string) (LoginResult, error)
	Logout(ctx context.Context, refreshToken string) error
	LogoutAll(ctx context.Context, employeeID int64) error
}
