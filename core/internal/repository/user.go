package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/farhapartex/utube/core/internal/domain"
	"github.com/farhapartex/utube/pkg/postgres"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create inserts the user, joining the caller's transaction when there is one. The unique index on
// email is the source of truth for duplicates, which is race safe unlike checking before inserting.
func (r *UserRepository) Create(ctx context.Context, u *domain.User) error {
	err := postgres.Conn(ctx, r.db).Create(u).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return domain.ErrEmailAlreadyExists
	}
	if err != nil {
		return fmt.Errorf("users: create: %w", err)
	}
	return nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var u domain.User
	err := postgres.Conn(ctx, r.db).Where("email = ?", email).First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("users: find by email: %w", err)
	}
	return &u, nil
}

func (r *UserRepository) Activate(ctx context.Context, id int64, at time.Time) error {
	res := postgres.Conn(ctx, r.db).
		Model(&domain.User{}).
		Where("id = ?", id).
		Updates(map[string]any{"is_active": true, "activated_at": at})
	if res.Error != nil {
		return fmt.Errorf("users: activate: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}
