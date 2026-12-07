package repository

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ActiveOne/internal/domain"
	"ActiveOne/internal/errs"
	"ActiveOne/internal/service/ports"
)

type roleRepo struct {
	db *gorm.DB
}

func NewRoleRepository(db *gorm.DB) ports.RoleRepository {
	return &roleRepo{db: db}
}

func (r *roleRepo) GetByEmployee(ctx context.Context, employeeID int64) ([]domain.EmployeeRole, error) {
	var roles []domain.EmployeeRole
	err := r.db.WithContext(ctx).Where("employee_id = ?", employeeID).Order("service, role").Find(&roles).Error
	return roles, err
}

func (r *roleRepo) GetHistory(ctx context.Context, employeeID int64) ([]domain.RoleHistory, error) {
	var history []domain.RoleHistory
	err := r.db.WithContext(ctx).Where("employee_id = ?", employeeID).Order("id DESC").Find(&history).Error
	return history, err
}

func (r *roleRepo) Add(ctx context.Context, role *domain.EmployeeRole, history *domain.RoleHistory) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(role)
		if result.Error != nil || result.RowsAffected == 0 {
			return result.Error
		}
		return tx.Create(history).Error
	})
}

func (r *roleRepo) Delete(ctx context.Context, role domain.EmployeeRole, history *domain.RoleHistory) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Where("employee_id = ? AND service = ? AND role = ?", role.EmployeeID, role.Service, role.Role).
			Delete(&domain.EmployeeRole{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errs.ErrNotFound
		}
		return tx.Create(history).Error
	})
}
