package service

import (
	"context"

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
