package repository

import (
	"context"
	"errors"
	"fmt"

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
