package ports

import (
	"context"
	"time"

	"github.com/google/uuid"

	"ActiveOne/internal/domain"
)

type EmployeeRepository interface {
	GetByID(ctx context.Context, id int64) (*domain.Employee, error)
	GetByLogin(ctx context.Context, login string) (*domain.Employee, error)
	GetPage(ctx context.Context, filter EmployeeFilter, offset, limit int) ([]domain.Employee, int64, error)
	Create(ctx context.Context, employee *domain.Employee) error
	Update(ctx context.Context, employee *domain.Employee) error
	LoginExists(ctx context.Context, login string, excludeID int64) (bool, error)
}

// EmployeeFilter — фильтры списка сотрудников; пустые поля не учитываются.
type EmployeeFilter struct {
	Logins     []string
	Service    string
	Roles      []string
	Search     string
	OnlyActive bool
}

type DirectoryRepository interface {
	GetDepartments(ctx context.Context) ([]domain.Department, error)
	// GetSubDepartments возвращает все подотделы или только подотделы отдела departmentID.
	GetSubDepartments(ctx context.Context, departmentID *int64) ([]domain.SubDepartment, error)
	GetPositions(ctx context.Context) ([]domain.Position, error)

	DepartmentExists(ctx context.Context, id int64) (bool, error)
	SubDepartmentExists(ctx context.Context, id int64) (bool, error)
	PositionExists(ctx context.Context, id int64) (bool, error)

	CreateDepartment(ctx context.Context, department *domain.Department) error
	UpdateDepartment(ctx context.Context, department *domain.Department) error
	DeleteDepartment(ctx context.Context, id int64) error

	CreateSubDepartment(ctx context.Context, subDepartment *domain.SubDepartment) error
	UpdateSubDepartment(ctx context.Context, subDepartment *domain.SubDepartment) error
	DeleteSubDepartment(ctx context.Context, id int64) error

	CreatePosition(ctx context.Context, position *domain.Position) error
	UpdatePosition(ctx context.Context, position *domain.Position) error
	DeletePosition(ctx context.Context, id int64) error
}

type RoleRepository interface {
	GetByEmployee(ctx context.Context, employeeID int64) ([]domain.EmployeeRole, error)
	GetHistory(ctx context.Context, employeeID int64) ([]domain.RoleHistory, error)
	// Add и Delete меняют роль и пишут историю в одной транзакции. Add уже выданной роли ничего не делает.
	Add(ctx context.Context, role *domain.EmployeeRole, history *domain.RoleHistory) error
	Delete(ctx context.Context, role domain.EmployeeRole, history *domain.RoleHistory) error
}

type RefreshTokenRepository interface {
	Create(ctx context.Context, token *domain.RefreshToken) error
	GetByHashForUpdate(ctx context.Context, tokenHash string) (*domain.RefreshToken, error)
	MarkReplaced(ctx context.Context, id, replacedBy uuid.UUID, at time.Time) error
	RevokeFamily(ctx context.Context, familyID uuid.UUID, at time.Time) error
	RevokeAllForEmployee(ctx context.Context, employeeID int64, at time.Time) error
	DeleteExpired(ctx context.Context, before time.Time) (int64, error)
	// Transaction выполняет fn в одной транзакции; txRepo внутри fn работает в ней же.
	Transaction(ctx context.Context, fn func(txRepo RefreshTokenRepository) error) error
}
