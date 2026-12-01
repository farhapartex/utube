package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/farhapartex/utube/core/internal/domain"
	"github.com/farhapartex/utube/pkg/postgres"
)

type RefreshTokenRepository struct {
	db *gorm.DB
}

func NewRefreshTokenRepository(db *gorm.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) Create(ctx context.Context, t *domain.RefreshToken) error {
	if err := postgres.Conn(ctx, r.db).Create(t).Error; err != nil {
		return fmt.Errorf("refresh tokens: create: %w", err)
	}
	return nil
}

// FindByHashForUpdate loads the token with its session and user and locks the row, so two
// concurrent refreshes with the same token cannot both succeed.
func (r *RefreshTokenRepository) FindByHashForUpdate(ctx context.Context, hash string) (*domain.RefreshToken, error) {
	var t domain.RefreshToken
	err := postgres.Conn(ctx, r.db).
		Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).
		Preload("Session.User").
		Where("token_hash = ?", hash).
		First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrInvalidRefreshToken
	}
	if err != nil {
		return nil, fmt.Errorf("refresh tokens: find: %w", err)
	}
	return &t, nil
}

func (r *RefreshTokenRepository) MarkUsed(ctx context.Context, id int64, at time.Time) error {
	err := postgres.Conn(ctx, r.db).
		Model(&domain.RefreshToken{}).
		Where("id = ?", id).
		Update("used_at", at).Error
	if err != nil {
		return fmt.Errorf("refresh tokens: mark used: %w", err)
	}
	return nil
}
