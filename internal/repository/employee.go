package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"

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
		Preload("Position").
		Preload("Roles")
}

func (r *employeeRepo) GetByID(ctx context.Context, id int64) (*domain.Employee, error) {
	return r.first(r.withRelations(ctx).Where("id = ?", id))
}

func (r *employeeRepo) GetByLogin(ctx context.Context, login string) (*domain.Employee, error) {
	return r.first(r.withRelations(ctx).Where("LOWER(split_part(email, '@', 1)) = LOWER(?)", login))
}

func (r *employeeRepo) GetPage(ctx context.Context, filter ports.EmployeeFilter, offset, limit int) ([]domain.Employee, int64, error) {
	where := employeeFilter(filter)
	var total int64
	if err := r.db.WithContext(ctx).Model(&domain.Employee{}).Scopes(where).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var employees []domain.Employee
	err := r.withRelations(ctx).Scopes(where).Order("id ASC").Offset(offset).Limit(limit).Find(&employees).Error
	if err != nil {
		return nil, 0, err
	}
	return employees, total, nil
}

func employeeFilter(f ports.EmployeeFilter) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if len(f.Logins) > 0 {
			logins := make([]string, len(f.Logins))
			for i, login := range f.Logins {
				logins[i] = strings.ToLower(login)
			}
			db = db.Where("LOWER(split_part(email, '@', 1)) IN ?", logins)
		}
		if f.Service != "" {
			roles := db.Session(&gorm.Session{NewDB: true}).Table("employee_roles").Select("1").
				Where("employee_roles.employee_id = employees.id AND employee_roles.service = ?", f.Service)
			if len(f.Roles) > 0 {
				roles = roles.Where("employee_roles.role IN ?", f.Roles)
			}
			db = db.Where("EXISTS (?)", roles)
		}
		if f.Search != "" {
			pattern := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(f.Search) + "%"
			db = db.Where(
				"last_name || ' ' || first_name ILIKE @p OR first_name || ' ' || last_name ILIKE @p OR split_part(email, '@', 1) ILIKE @p",
				sql.Named("p", pattern),
			)
		}
		if f.OnlyActive {
			db = db.Where("is_active")
		}
		return db
	}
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
