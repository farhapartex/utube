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

type EmailVerificationTokenRepository struct {
	db *gorm.DB
}

func NewEmailVerificationTokenRepository(db *gorm.DB) *EmailVerificationTokenRepository {
	return &EmailVerificationTokenRepository{db: db}
}

func (r *EmailVerificationTokenRepository) Create(ctx context.Context, t *domain.EmailVerificationToken) error {
	if err := postgres.Conn(ctx, r.db).Create(t).Error; err != nil {
		return fmt.Errorf("verification tokens: create: %w", err)
	}
	return nil
}

// FindByHashForUpdate loads the token with its user and locks the row until the transaction ends,
// so two concurrent clicks on the same link cannot both activate the account.
func (r *EmailVerificationTokenRepository) FindByHashForUpdate(ctx context.Context, hash string) (*domain.EmailVerificationToken, error) {
	var t domain.EmailVerificationToken
	err := postgres.Conn(ctx, r.db).
		Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).
		Preload("User").
		Where("token_hash = ?", hash).
		First(&t).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrInvalidActivationToken
	}
	if err != nil {
		return nil, fmt.Errorf("verification tokens: find: %w", err)
	}
	return &t, nil
}

func (r *EmailVerificationTokenRepository) MarkUsed(ctx context.Context, id int64, at time.Time) error {
	err := postgres.Conn(ctx, r.db).
		Model(&domain.EmailVerificationToken{}).
		Where("id = ?", id).
		Update("used_at", at).Error
	if err != nil {
		return fmt.Errorf("verification tokens: mark used: %w", err)
	}
	return nil
}
