package service

import (
	"context"
	"fmt"
	"strings"

	"ActiveOne/internal/delivery/dto"
	"ActiveOne/internal/domain"
	"ActiveOne/internal/service/ports"
)

type directoryService struct {
	repo ports.DirectoryRepository
}

func NewDirectoryService(repo ports.DirectoryRepository) ports.DirectoryService {
	return &directoryService{repo: repo}
}

func (s *directoryService) GetDepartments(ctx context.Context) ([]domain.Department, error) {
	return s.repo.GetDepartments(ctx)
}

func (s *directoryService) GetSubDepartments(ctx context.Context, departmentID *int64) ([]domain.SubDepartment, error) {
	return s.repo.GetSubDepartments(ctx, departmentID)
}

func (s *directoryService) GetPositions(ctx context.Context) ([]domain.Position, error) {
	return s.repo.GetPositions(ctx)
}

func (s *directoryService) CreateDepartment(ctx context.Context, req dto.DepartmentRequest) (*domain.Department, error) {
	department := &domain.Department{Name: strings.TrimSpace(req.Name)}
	if department.Name == "" {
		return nil, invalid("поле name обязательно")
	}
	return department, s.repo.CreateDepartment(ctx, department)
}

func (s *directoryService) UpdateDepartment(ctx context.Context, id int64, req dto.DepartmentRequest) (*domain.Department, error) {
	department := &domain.Department{ID: id, Name: strings.TrimSpace(req.Name)}
	if department.Name == "" {
		return nil, invalid("поле name обязательно")
	}
	return department, s.repo.UpdateDepartment(ctx, department)
}

func (s *directoryService) DeleteDepartment(ctx context.Context, id int64) error {
	return s.repo.DeleteDepartment(ctx, id)
}

func (s *directoryService) CreateSubDepartment(ctx context.Context, req dto.SubDepartmentRequest) (*domain.SubDepartment, error) {
	subDepartment, err := s.validSubDepartment(ctx, 0, req)
	if err != nil {
		return nil, err
	}
	return subDepartment, s.repo.CreateSubDepartment(ctx, subDepartment)
}

func (s *directoryService) UpdateSubDepartment(ctx context.Context, id int64, req dto.SubDepartmentRequest) (*domain.SubDepartment, error) {
	subDepartment, err := s.validSubDepartment(ctx, id, req)
	if err != nil {
		return nil, err
	}
	return subDepartment, s.repo.UpdateSubDepartment(ctx, subDepartment)
}

func (s *directoryService) DeleteSubDepartment(ctx context.Context, id int64) error {
	return s.repo.DeleteSubDepartment(ctx, id)
}

func (s *directoryService) CreatePosition(ctx context.Context, req dto.PositionRequest) (*domain.Position, error) {
	position := &domain.Position{Title: strings.TrimSpace(req.Title)}
	if position.Title == "" {
		return nil, invalid("поле title обязательно")
	}
	return position, s.repo.CreatePosition(ctx, position)
}

func (s *directoryService) UpdatePosition(ctx context.Context, id int64, req dto.PositionRequest) (*domain.Position, error) {
	position := &domain.Position{ID: id, Title: strings.TrimSpace(req.Title)}
	if position.Title == "" {
		return nil, invalid("поле title обязательно")
	}
	return position, s.repo.UpdatePosition(ctx, position)
}

func (s *directoryService) DeletePosition(ctx context.Context, id int64) error {
	return s.repo.DeletePosition(ctx, id)
}

func (s *directoryService) validSubDepartment(ctx context.Context, id int64, req dto.SubDepartmentRequest) (*domain.SubDepartment, error) {
	subDepartment := &domain.SubDepartment{ID: id, Name: strings.TrimSpace(req.Name), DepartmentID: req.DepartmentID}
	if subDepartment.Name == "" {
		return nil, invalid("поле name обязательно")
	}
	if subDepartment.DepartmentID <= 0 {
		return nil, invalid("поле departmentId обязательно")
	}
	exists, err := s.repo.DepartmentExists(ctx, subDepartment.DepartmentID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, invalid(fmt.Sprintf("departmentId=%d: такой записи нет", subDepartment.DepartmentID))
	}
	return subDepartment, nil
}
