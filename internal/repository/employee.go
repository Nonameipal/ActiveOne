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

func (r *employeeRepo) GetByIDs(ctx context.Context, ids []int64) ([]domain.Employee, error) {
	if len(ids) == 0 {
		return []domain.Employee{}, nil
	}
	var employees []domain.Employee
	if err := r.withRelations(ctx).Where("id IN ?", ids).Find(&employees).Error; err != nil {
		return nil, err
	}
	return employees, nil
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
