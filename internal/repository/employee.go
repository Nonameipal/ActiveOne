package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"ActiveOne/internal/domain"
	"ActiveOne/internal/errs"
	"ActiveOne/internal/service/ports"
)

type employeeRepo struct {
	db *gorm.DB
}

func NewEmployeeRepository(db *gorm.DB) ports.EmployeeRepository {
	return &employeeRepo{db: db}
}

func (r *employeeRepo) withRelations(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).
		Preload("Department").
		Preload("SubDepartment").
		Preload("Position")
}

func (r *employeeRepo) GetByID(ctx context.Context, id int64) (*domain.Employee, error) {
	return r.first(r.withRelations(ctx).Where("id = ?", id))
}

// Логин хранится как есть, сравнение без учёта регистра: AD регистр тоже не различает.
func (r *employeeRepo) GetByLogin(ctx context.Context, login string) (*domain.Employee, error) {
	return r.first(r.withRelations(ctx).Where("LOWER(login) = LOWER(?)", login))
}

func (r *employeeRepo) GetPage(ctx context.Context, offset, limit int) ([]domain.Employee, int64, error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&domain.Employee{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var employees []domain.Employee
	err := r.withRelations(ctx).Order("id ASC").Offset(offset).Limit(limit).Find(&employees).Error
	if err != nil {
		return nil, 0, err
	}
	return employees, total, nil
}

func (r *employeeRepo) first(query *gorm.DB) (*domain.Employee, error) {
	var e domain.Employee
	if err := query.First(&e).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &e, nil
}
