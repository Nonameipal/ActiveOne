package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"ActiveOne/internal/domain"
	"ActiveOne/internal/errs"
	"ActiveOne/internal/service/ports"
)

type refreshTokenRepo struct {
	db *gorm.DB
}

func NewRefreshTokenRepository(db *gorm.DB) ports.RefreshTokenRepository {
	return &refreshTokenRepo{db: db}
}

func (r *refreshTokenRepo) Transaction(ctx context.Context, fn func(txRepo ports.RefreshTokenRepository) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(&refreshTokenRepo{db: tx})
	})
}

func (r *refreshTokenRepo) Create(ctx context.Context, token *domain.RefreshToken) error {
	return r.db.WithContext(ctx).Omit("Employee").Create(token).Error
}

// GetByHashForUpdate блокирует строку до конца транзакции (SELECT ... FOR UPDATE).
func (r *refreshTokenRepo) GetByHashForUpdate(ctx context.Context, tokenHash string) (*domain.RefreshToken, error) {
	var t domain.RefreshToken
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("token_hash = ?", tokenHash).
		First(&t).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

func (r *refreshTokenRepo) MarkReplaced(ctx context.Context, id, replacedBy uuid.UUID, at time.Time) error {
	return r.db.WithContext(ctx).
		Model(&domain.RefreshToken{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"revoked_at":  at,
			"replaced_by": replacedBy,
		}).Error
}

func (r *refreshTokenRepo) RevokeFamily(ctx context.Context, familyID uuid.UUID, at time.Time) error {
	return r.db.WithContext(ctx).
		Model(&domain.RefreshToken{}).
		Where("family_id = ? AND revoked_at IS NULL", familyID).
		Update("revoked_at", at).Error
}

func (r *refreshTokenRepo) RevokeAllForEmployee(ctx context.Context, employeeID int64, at time.Time) error {
	return r.db.WithContext(ctx).
		Model(&domain.RefreshToken{}).
		Where("employee_id = ? AND revoked_at IS NULL", employeeID).
		Update("revoked_at", at).Error
}

func (r *refreshTokenRepo) DeleteExpired(ctx context.Context, before time.Time) (int64, error) {
	res := r.db.WithContext(ctx).Where("expires_at < ?", before).Delete(&domain.RefreshToken{})
	return res.RowsAffected, res.Error
}
