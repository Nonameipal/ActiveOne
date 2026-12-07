package service

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	authlib "github.com/Nonameipal/AO"
	"github.com/google/uuid"

	"ActiveOne/internal/delivery/dto"
	"ActiveOne/internal/domain"
	"ActiveOne/internal/errs"
	"ActiveOne/internal/service/ports"
)

const (
	EmployeesPageSize = 20
	MaxLoginsPerQuery = 100
)

type employeeService struct {
	repo          ports.EmployeeRepository
	directoryRepo ports.DirectoryRepository
	refreshRepo   ports.RefreshTokenRepository
	roleRepo      ports.RoleRepository
}

func NewEmployeeService(
	repo ports.EmployeeRepository,
	directoryRepo ports.DirectoryRepository,
	refreshRepo ports.RefreshTokenRepository,
	roleRepo ports.RoleRepository,
) ports.EmployeeService {
	return &employeeService{repo: repo, directoryRepo: directoryRepo, refreshRepo: refreshRepo, roleRepo: roleRepo}
}

func (s *employeeService) GetByID(ctx context.Context, id int64) (*domain.Employee, error) {
	if id <= 0 {
		return nil, invalid("некорректный ID сотрудника")
	}
	return s.repo.GetByID(ctx, id)
}

// GetPage: super_admin и X-Service-Key видят всех, админ сервиса — всех, но только роли своего сервиса.
// По logins возвращаются все найденные, включая деактивированных; поиск и фильтр по ролям — только активные.
func (s *employeeService) GetPage(ctx context.Context, actor *authlib.Claims, filter ports.EmployeeFilter, page int) ([]domain.Employee, int64, error) {
	canManage, err := managedBy(ctx, s.roleRepo, actor)
	if err != nil {
		return nil, 0, err
	}
	if len(filter.Roles) > 0 && filter.Service == "" {
		return nil, 0, invalid("параметр roles указывается вместе с service")
	}
	if filter.Service != "" {
		service, err := findService(filter.Service)
		if err != nil {
			return nil, 0, err
		}
		for _, role := range filter.Roles {
			if !service.HasRole(role) {
				return nil, 0, invalid(fmt.Sprintf("в сервисе %s нет роли %q", service.Name, role))
			}
		}
	}
	filter.OnlyActive = filter.Search != "" || filter.Service != ""

	offset, limit := (page-1)*EmployeesPageSize, EmployeesPageSize
	if len(filter.Logins) > 0 {
		if len(filter.Logins) > MaxLoginsPerQuery {
			return nil, 0, invalid(fmt.Sprintf("в logins не больше %d логинов", MaxLoginsPerQuery))
		}
		offset, limit = 0, MaxLoginsPerQuery
	}

	employees, total, err := s.repo.GetPage(ctx, filter, offset, limit)
	if err != nil {
		return nil, 0, err
	}
	for i := range employees {
		employees[i].Roles = slices.DeleteFunc(employees[i].Roles, func(r domain.EmployeeRole) bool { return !canManage(r.Service) })
	}
	return employees, total, nil
}

func (s *employeeService) Create(ctx context.Context, req dto.CreateEmployeeRequest) (*domain.Employee, error) {
	role := strings.TrimSpace(req.Role)
	if role == "" {
		role = authlib.RoleBasic
	}
	userID := uuid.NewString()
	employee := &domain.Employee{
		UserID:          &userID,
		FirstName:       strings.TrimSpace(req.FirstName),
		LastName:        strings.TrimSpace(req.LastName),
		Email:           strings.TrimSpace(req.Email),
		Phone:           trimOrNil(req.Phone),
		Address:         trimOrNil(req.Address),
		DepartmentID:    req.DepartmentID,
		SubDepartmentID: req.SubDepartmentID,
		PositionID:      req.PositionID,
		Role:            role,
		IsActive:        true,
	}
	if err := s.validate(ctx, employee); err != nil {
		return nil, err
	}
	if err := s.repo.Create(ctx, employee); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, employee.ID)
}

func (s *employeeService) Update(ctx context.Context, id int64, req dto.UpdateEmployeeRequest) (*domain.Employee, error) {
	employee, err := s.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	wasActive := employee.IsActive

	if req.FirstName != nil {
		employee.FirstName = strings.TrimSpace(*req.FirstName)
	}
	if req.LastName != nil {
		employee.LastName = strings.TrimSpace(*req.LastName)
	}
	if req.Email != nil {
		employee.Email = strings.TrimSpace(*req.Email)
	}
	if req.Phone.Set {
		employee.Phone = trimOrNil(req.Phone.Value)
	}
	if req.Address.Set {
		employee.Address = trimOrNil(req.Address.Value)
	}
	if req.DepartmentID != nil {
		employee.DepartmentID = *req.DepartmentID
	}
	if req.SubDepartmentID.Set {
		employee.SubDepartmentID = req.SubDepartmentID.Value
	}
	if req.PositionID != nil {
		employee.PositionID = *req.PositionID
	}
	if req.Role != nil {
		employee.Role = strings.TrimSpace(*req.Role)
	}
	if req.IsActive != nil {
		employee.IsActive = *req.IsActive
	}

	if err := s.validate(ctx, employee); err != nil {
		return nil, err
	}
	if err := s.repo.Update(ctx, employee); err != nil {
		return nil, err
	}
	// Деактивированный сотрудник выходит отовсюду сразу; access-токен доживает до 10 минут.
	if wasActive && !employee.IsActive {
		if err := s.refreshRepo.RevokeAllForEmployee(ctx, employee.ID, time.Now()); err != nil {
			return nil, err
		}
	}
	return s.repo.GetByID(ctx, employee.ID)
}

func (s *employeeService) validate(ctx context.Context, e *domain.Employee) error {
	switch {
	case e.FirstName == "":
		return invalid("поле firstName обязательно")
	case e.LastName == "":
		return invalid("поле lastName обязательно")
	case !strings.Contains(e.Email, "@") || e.Login() == "":
		return invalid("поле email обязательно и должно содержать @")
	case e.Role != authlib.RoleBasic && e.Role != authlib.RoleSuperAdmin:
		return invalid("role должна быть basic или super_admin")
	}

	if err := s.mustExist(ctx, "departmentId", e.DepartmentID, s.directoryRepo.DepartmentExists); err != nil {
		return err
	}
	if e.SubDepartmentID != nil {
		if err := s.mustExist(ctx, "subDepartmentId", *e.SubDepartmentID, s.directoryRepo.SubDepartmentExists); err != nil {
			return err
		}
	}
	if err := s.mustExist(ctx, "positionId", e.PositionID, s.directoryRepo.PositionExists); err != nil {
		return err
	}

	taken, err := s.repo.LoginExists(ctx, e.Login(), e.ID)
	if err != nil {
		return err
	}
	if taken {
		return fmt.Errorf("%w: сотрудник с логином %s уже есть", errs.ErrAlreadyExists, e.Login())
	}
	return nil
}

func (s *employeeService) mustExist(ctx context.Context, field string, id int64, exists func(context.Context, int64) (bool, error)) error {
	if id <= 0 {
		return invalid(fmt.Sprintf("поле %s обязательно", field))
	}
	ok, err := exists(ctx, id)
	if err != nil {
		return err
	}
	if !ok {
		return invalid(fmt.Sprintf("%s=%d: такой записи нет", field, id))
	}
	return nil
}

func trimOrNil(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func invalid(message string) error {
	return fmt.Errorf("%w: %s", errs.ErrInvalidRequestBody, message)
}
