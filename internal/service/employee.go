package service

import (
	"context"
	"fmt"

	"ActiveOne/internal/domain"
	"ActiveOne/internal/errs"
	"ActiveOne/internal/service/ports"
)

const EmployeesPageSize = 20

type employeeService struct {
	repo ports.EmployeeRepository
}

func NewEmployeeService(repo ports.EmployeeRepository) ports.EmployeeService {
	return &employeeService{repo: repo}
}

func (s *employeeService) GetByID(ctx context.Context, id int64) (*domain.Employee, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: некорректный ID сотрудника", errs.ErrInvalidRequestBody)
	}
	return s.repo.GetByID(ctx, id)
}

func (s *employeeService) GetPage(ctx context.Context, page int) ([]domain.Employee, int64, error) {
	if page < 1 {
		page = 1
	}
	return s.repo.GetPage(ctx, (page-1)*EmployeesPageSize, EmployeesPageSize)
}
