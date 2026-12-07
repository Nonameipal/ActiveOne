package repository

import (
	"context"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ActiveOne/internal/domain"
	"ActiveOne/internal/errs"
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

func (r *directoryRepo) DepartmentExists(ctx context.Context, id int64) (bool, error) {
	return r.exists(ctx, &domain.Department{}, id)
}

func (r *directoryRepo) SubDepartmentExists(ctx context.Context, id int64) (bool, error) {
	return r.exists(ctx, &domain.SubDepartment{}, id)
}

func (r *directoryRepo) PositionExists(ctx context.Context, id int64) (bool, error) {
	return r.exists(ctx, &domain.Position{}, id)
}

func (r *directoryRepo) CreateDepartment(ctx context.Context, department *domain.Department) error {
	return r.db.WithContext(ctx).Create(department).Error
}

func (r *directoryRepo) UpdateDepartment(ctx context.Context, department *domain.Department) error {
	return r.update(ctx, &domain.Department{ID: department.ID}, department, "name")
}

func (r *directoryRepo) DeleteDepartment(ctx context.Context, id int64) error {
	return r.delete(ctx, &domain.Department{}, id,
		reference{table: "employees", column: "department_id"},
		reference{table: "sub_departments", column: "department_id"})
}

func (r *directoryRepo) CreateSubDepartment(ctx context.Context, subDepartment *domain.SubDepartment) error {
	return r.db.WithContext(ctx).Omit(clause.Associations).Create(subDepartment).Error
}

func (r *directoryRepo) UpdateSubDepartment(ctx context.Context, subDepartment *domain.SubDepartment) error {
	return r.update(ctx, &domain.SubDepartment{ID: subDepartment.ID}, subDepartment, "name", "department_id")
}

func (r *directoryRepo) DeleteSubDepartment(ctx context.Context, id int64) error {
	return r.delete(ctx, &domain.SubDepartment{}, id,
		reference{table: "employees", column: "sub_department_id"})
}

func (r *directoryRepo) CreatePosition(ctx context.Context, position *domain.Position) error {
	return r.db.WithContext(ctx).Create(position).Error
}

func (r *directoryRepo) UpdatePosition(ctx context.Context, position *domain.Position) error {
	return r.update(ctx, &domain.Position{ID: position.ID}, position, "title")
}

func (r *directoryRepo) DeletePosition(ctx context.Context, id int64) error {
	return r.delete(ctx, &domain.Position{}, id,
		reference{table: "employees", column: "position_id"})
}

type reference struct {
	table  string
	column string
}

func (r *directoryRepo) exists(ctx context.Context, model interface{}, id int64) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(model).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

func (r *directoryRepo) update(ctx context.Context, model, values interface{}, columns ...string) error {
	res := r.db.WithContext(ctx).Model(model).
		Select(append(columns, "updated_at")).
		Omit(clause.Associations).
		Updates(values)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errs.ErrNotFound
	}
	return nil
}

// delete удаляет запись, только если на неё никто не ссылается.
func (r *directoryRepo) delete(ctx context.Context, model interface{}, id int64, refs ...reference) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, ref := range refs {
			var count int64
			if err := tx.Table(ref.table).Where(ref.column+" = ?", id).Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				return fmt.Errorf("%w: %s (%d)", errs.ErrInUse, ref.table, count)
			}
		}
		res := tx.Delete(model, id)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errs.ErrNotFound
		}
		return nil
	})
}
