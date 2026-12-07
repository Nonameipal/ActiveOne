package ports

import (
	"context"
	"time"

	authlib "github.com/Nonameipal/AO"

	"ActiveOne/internal/delivery/dto"
	"ActiveOne/internal/domain"
)

type TokenService interface {
	IssueAccessToken(claims authlib.Claims) (token string, expiresAt time.Time, err error)
	NewRefreshToken() (token, tokenHash string, err error)
	HashRefreshToken(token string) string
}

type LoginResult struct {
	AccessToken         string
	AccessTokenExpires  time.Time
	RefreshToken        string
	RefreshTokenExpires time.Time
	Employee            *domain.Employee
}

type EmployeeService interface {
	GetByID(ctx context.Context, id int64) (*domain.Employee, error)
	GetPage(ctx context.Context, actor *authlib.Claims, filter EmployeeFilter, page int) ([]domain.Employee, int64, error)
	Create(ctx context.Context, req dto.CreateEmployeeRequest) (*domain.Employee, error)
	Update(ctx context.Context, id int64, req dto.UpdateEmployeeRequest) (*domain.Employee, error)
}

type DirectoryService interface {
	GetDepartments(ctx context.Context) ([]domain.Department, error)
	GetSubDepartments(ctx context.Context, departmentID *int64) ([]domain.SubDepartment, error)
	GetPositions(ctx context.Context) ([]domain.Position, error)

	CreateDepartment(ctx context.Context, req dto.DepartmentRequest) (*domain.Department, error)
	UpdateDepartment(ctx context.Context, id int64, req dto.DepartmentRequest) (*domain.Department, error)
	DeleteDepartment(ctx context.Context, id int64) error

	CreateSubDepartment(ctx context.Context, req dto.SubDepartmentRequest) (*domain.SubDepartment, error)
	UpdateSubDepartment(ctx context.Context, id int64, req dto.SubDepartmentRequest) (*domain.SubDepartment, error)
	DeleteSubDepartment(ctx context.Context, id int64) error

	CreatePosition(ctx context.Context, req dto.PositionRequest) (*domain.Position, error)
	UpdatePosition(ctx context.Context, id int64, req dto.PositionRequest) (*domain.Position, error)
	DeletePosition(ctx context.Context, id int64) error
}

// RoleService: actor — сотрудник из токена; nil — внутренний сервис по X-Service-Key.
type RoleService interface {
	GetByEmployee(ctx context.Context, actor *authlib.Claims, employeeID int64) ([]domain.EmployeeRole, error)
	GetHistory(ctx context.Context, actor *authlib.Claims, employeeID int64) ([]domain.RoleHistory, error)
	Add(ctx context.Context, actor *authlib.Claims, employeeID int64, service, role string) (*domain.EmployeeRole, error)
	Delete(ctx context.Context, actor *authlib.Claims, employeeID int64, service, role string) error
}

type AuthService interface {
	Login(ctx context.Context, login, password, userAgent, ip string) (LoginResult, error)
	Refresh(ctx context.Context, refreshToken, userAgent, ip string) (LoginResult, error)
	Logout(ctx context.Context, refreshToken string) error
	LogoutAll(ctx context.Context, employeeID int64) error
}
