package service

import (
	"context"
	"strconv"
	"strings"

	"github.com/farhapartex/utube/core/internal/domain"
	"github.com/farhapartex/utube/pkg/events"
)

type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type UserStore interface {
	Create(ctx context.Context, u *domain.User) error
}

type OutboxWriter interface {
	Add(ctx context.Context, topic, key, eventType string, payload any) (events.Envelope, error)
}

type PasswordHasher interface {
	Hash(plain string) (string, error)
}

type SignupInput struct {
	Name     string
	Email    string
	Password string
}

type AuthService struct {
	tx     Transactor
	users  UserStore
	outbox OutboxWriter
	hasher PasswordHasher
}

func NewAuthService(tx Transactor, users UserStore, outbox OutboxWriter, hasher PasswordHasher) *AuthService {
	return &AuthService{tx: tx, users: users, outbox: outbox, hasher: hasher}
}

// Signup creates the user and records the core.user_signup event in one transaction, so the event
// exists only if the user does. The relay publishes it afterwards.
func (s *AuthService) Signup(ctx context.Context, in SignupInput) (*domain.User, error) {
	// hashing is CPU and memory heavy, so it runs before the transaction to keep locks short
	hash, err := s.hasher.Hash(in.Password)
	if err != nil {
		return nil, err
	}

	// a new account starts inactive and is activated in a later step
	user := &domain.User{
		Name:        strings.TrimSpace(in.Name),
		Email:       NormalizeEmail(in.Email),
		Password:    hash,
		IsActive:    false,
		ActivatedAt: nil,
	}

	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.users.Create(ctx, user); err != nil {
			return err
		}
		_, err := s.outbox.Add(ctx, events.TopicNotifications, strconv.FormatInt(user.ID, 10), events.TypeUserSignup, events.UserSignupPayload{
			UserID:     user.ID,
			Name:       user.Name,
			Email:      user.Email,
			SignedUpAt: user.JoinedAt,
		})
		return err
	})
	if err != nil {
		return nil, err
	}

	return user, nil
}

// NormalizeEmail makes addresses comparable, so Jane@Example.com and jane@example.com are one account.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
