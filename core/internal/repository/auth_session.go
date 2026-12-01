package repository

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/farhapartex/utube/core/internal/domain"
	"github.com/farhapartex/utube/pkg/postgres"
)

type AuthSessionRepository struct {
	db *gorm.DB
}

func NewAuthSessionRepository(db *gorm.DB) *AuthSessionRepository {
	return &AuthSessionRepository{db: db}
}

func (r *AuthSessionRepository) Create(ctx context.Context, s *domain.AuthSession) error {
	if err := postgres.Conn(ctx, r.db).Create(s).Error; err != nil {
		return fmt.Errorf("auth sessions: create: %w", err)
	}
	return nil
}

// Revoke reports whether this call revoked the session; false means it was already revoked or
// does not exist, so callers can skip side effects such as events.
func (r *AuthSessionRepository) Revoke(ctx context.Context, id int64, at time.Time) (bool, error) {
	res := postgres.Conn(ctx, r.db).
		Model(&domain.AuthSession{}).
		Where("id = ? AND revoked_at IS NULL", id).
		Update("revoked_at", at)
	if res.Error != nil {
		return false, fmt.Errorf("auth sessions: revoke: %w", res.Error)
	}
	return res.RowsAffected == 1, nil
}
