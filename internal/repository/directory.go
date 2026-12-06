package repository

import (
	"context"

	"gorm.io/gorm"

	"ActiveOne/internal/domain"
	"ActiveOne/internal/service/ports"
)

type directoryRepo struct {
	db *gorm.DB
}

func NewDirectoryRepository(db *gorm.DB) ports.DirectoryRepository {
	return &directoryRepo{db: db}
}

func (r *directoryRepo) GetDepartments(ctx context.Context) ([]domain.Department, error) {
	var departments []domain.Department
	err := r.db.WithContext(ctx).Order("name ASC").Find(&departments).Error
	return departments, err
}

func (r *directoryRepo) GetSubDepartments(ctx context.Context, departmentID *int64) ([]domain.SubDepartment, error) {
	query := r.db.WithContext(ctx).Order("name ASC")
	if departmentID != nil {
		query = query.Where("department_id = ?", *departmentID)
	}
	var subDepartments []domain.SubDepartment
	err := query.Find(&subDepartments).Error
	return subDepartments, err
}

func (r *directoryRepo) GetPositions(ctx context.Context) ([]domain.Position, error) {
	var positions []domain.Position
	err := r.db.WithContext(ctx).Order("title ASC").Find(&positions).Error
	return positions, err
}
