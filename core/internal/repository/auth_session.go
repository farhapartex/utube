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

func (r *AuthSessionRepository) Revoke(ctx context.Context, id int64, at time.Time) error {
	err := postgres.Conn(ctx, r.db).
		Model(&domain.AuthSession{}).
		Where("id = ? AND revoked_at IS NULL", id).
		Update("revoked_at", at).Error
	if err != nil {
		return fmt.Errorf("auth sessions: revoke: %w", err)
	}
	return nil
}
