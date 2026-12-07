package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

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

func (r *employeeRepo) GetByLogin(ctx context.Context, login string) (*domain.Employee, error) {
	return r.first(r.withRelations(ctx).Where("LOWER(split_part(email, '@', 1)) = LOWER(?)", login))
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

func (r *employeeRepo) Create(ctx context.Context, employee *domain.Employee) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Create(employee).Error
}

func (r *employeeRepo) Update(ctx context.Context, employee *domain.Employee) error {
	res := r.db.WithContext(ctx).
		Model(&domain.Employee{ID: employee.ID}).
		Select("first_name", "last_name", "email", "phone", "address",
			"department_id", "sub_department_id", "position_id", "role", "is_active", "updated_at").
		Omit(clause.Associations).
		Updates(employee)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *employeeRepo) LoginExists(ctx context.Context, login string, excludeID int64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&domain.Employee{}).
		Where("LOWER(split_part(email, '@', 1)) = LOWER(?) AND id <> ?", login, excludeID).
		Count(&count).Error
	return count > 0, err
}
