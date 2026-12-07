package service

import (
	"context"
	"fmt"
	"slices"
	"strings"

	authlib "github.com/Nonameipal/AO"

	"ActiveOne/internal/domain"
	"ActiveOne/internal/errs"
	"ActiveOne/internal/service/ports"
)

type roleService struct {
	repo         ports.RoleRepository
	employeeRepo ports.EmployeeRepository
}

func NewRoleService(repo ports.RoleRepository, employeeRepo ports.EmployeeRepository) ports.RoleService {
	return &roleService{repo: repo, employeeRepo: employeeRepo}
}

func (s *roleService) GetByEmployee(ctx context.Context, actor *authlib.Claims, employeeID int64) ([]domain.EmployeeRole, error) {
	canManage, err := managedBy(ctx, s.repo, actor)
	if err != nil {
		return nil, err
	}
	roles, err := s.repo.GetByEmployee(ctx, employeeID)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(roles, func(r domain.EmployeeRole) bool { return !canManage(r.Service) }), nil
}

func (s *roleService) GetHistory(ctx context.Context, actor *authlib.Claims, employeeID int64) ([]domain.RoleHistory, error) {
	canManage, err := managedBy(ctx, s.repo, actor)
	if err != nil {
		return nil, err
	}
	history, err := s.repo.GetHistory(ctx, employeeID)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(history, func(h domain.RoleHistory) bool { return !canManage(h.Service) }), nil
}

func (s *roleService) Add(ctx context.Context, actor *authlib.Claims, employeeID int64, serviceName, role string) (*domain.EmployeeRole, error) {
	service, err := findService(serviceName)
	if err != nil {
		return nil, err
	}
	role = strings.TrimSpace(role)
	if !service.HasRole(role) {
		return nil, invalid(fmt.Sprintf("в сервисе %s нет роли %q", service.Name, role))
	}
	if _, err := s.employeeRepo.GetByID(ctx, employeeID); err != nil {
		return nil, err
	}
	if err := s.checkChange(ctx, actor, employeeID, service, role); err != nil {
		return nil, err
	}

	employeeRole := domain.EmployeeRole{EmployeeID: employeeID, Service: service.Name, Role: role}
	if err := s.repo.Add(ctx, &employeeRole, historyEntry(actor, employeeRole, domain.RoleAdded)); err != nil {
		return nil, err
	}
	roles, err := s.repo.GetByEmployee(ctx, employeeID)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(roles, func(r domain.EmployeeRole) bool { return r.Service == service.Name && r.Role == role })
	if i < 0 {
		return nil, errs.ErrNotFound
	}
	return &roles[i], nil
}

func (s *roleService) Delete(ctx context.Context, actor *authlib.Claims, employeeID int64, serviceName, role string) error {
	service, err := findService(serviceName)
	if err != nil {
		return err
	}
	if err := s.checkChange(ctx, actor, employeeID, service, role); err != nil {
		return err
	}
	employeeRole := domain.EmployeeRole{EmployeeID: employeeID, Service: service.Name, Role: role}
	return s.repo.Delete(ctx, employeeRole, historyEntry(actor, employeeRole, domain.RoleRemoved))
}

// managedBy возвращает проверку: может ли actor управлять ролями сервиса.
// super_admin и внутренний сервис управляют всеми, админ сервиса — только своим.
func managedBy(ctx context.Context, repo ports.RoleRepository, actor *authlib.Claims) (func(service string) bool, error) {
	if hasFullAccess(actor) {
		return func(string) bool { return true }, nil
	}
	roles, err := repo.GetByEmployee(ctx, actor.EmployeeID)
	if err != nil {
		return nil, err
	}
	managed := make(map[string]bool)
	for _, r := range roles {
		if service, ok := domain.FindService(r.Service); ok && r.Role == service.AdminRole {
			managed[r.Service] = true
		}
	}
	if len(managed) == 0 {
		return nil, errs.ErrAccessDenied
	}
	return func(service string) bool { return managed[service] }, nil
}

// checkChange: админ сервиса не выдаёт и не снимает роль администратора сервиса
// и не меняет роли сотрудника, который сам администратор этого сервиса.
func (s *roleService) checkChange(ctx context.Context, actor *authlib.Claims, employeeID int64, service domain.Service, role string) error {
	if hasFullAccess(actor) {
		return nil
	}
	canManage, err := managedBy(ctx, s.repo, actor)
	if err != nil {
		return err
	}
	if !canManage(service.Name) {
		return errs.ErrAccessDenied
	}
	if role == service.AdminRole {
		return fmt.Errorf("%w: роль %s выдаёт и снимает только super_admin", errs.ErrAccessDenied, service.AdminRole)
	}
	roles, err := s.repo.GetByEmployee(ctx, employeeID)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(roles, func(r domain.EmployeeRole) bool { return r.Service == service.Name && r.Role == service.AdminRole }) {
		return fmt.Errorf("%w: роли администратора сервиса меняет только super_admin", errs.ErrAccessDenied)
	}
	return nil
}

func hasFullAccess(actor *authlib.Claims) bool {
	return actor == nil || actor.HasRole(authlib.RoleSuperAdmin)
}

func findService(name string) (domain.Service, error) {
	service, ok := domain.FindService(name)
	if !ok {
		return domain.Service{}, invalid(fmt.Sprintf("неизвестный сервис %q", name))
	}
	return service, nil
}

func historyEntry(actor *authlib.Claims, role domain.EmployeeRole, action string) *domain.RoleHistory {
	entry := &domain.RoleHistory{EmployeeID: role.EmployeeID, Service: role.Service, Role: role.Role, Action: action}
	if actor != nil {
		entry.ChangedBy = &actor.EmployeeID
	}
	return entry
}
