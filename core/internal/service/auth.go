package service

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/farhapartex/utube/core/internal/domain"
	"github.com/farhapartex/utube/pkg/events"
	"github.com/farhapartex/utube/pkg/opaquetoken"
)

type Transactor interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type UserStore interface {
	Create(ctx context.Context, u *domain.User) error
	Activate(ctx context.Context, id int64, at time.Time) error
}

type VerificationTokenStore interface {
	Create(ctx context.Context, t *domain.EmailVerificationToken) error
	FindByHashForUpdate(ctx context.Context, hash string) (*domain.EmailVerificationToken, error)
	MarkUsed(ctx context.Context, id int64, at time.Time) error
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

type ActivationResult int

const (
	ActivationSucceeded ActivationResult = iota
	// ActivationAlreadyDone means the link was used before; repeating it is harmless, not an error.
	ActivationAlreadyDone
)

type AuthConfig struct {
	ActivationTokenTTL time.Duration
}

type AuthService struct {
	tx     Transactor
	users  UserStore
	tokens VerificationTokenStore
	outbox OutboxWriter
	hasher PasswordHasher
	cfg    AuthConfig
	now    func() time.Time
}

func NewAuthService(tx Transactor, users UserStore, tokens VerificationTokenStore, outbox OutboxWriter, hasher PasswordHasher, cfg AuthConfig) *AuthService {
	return &AuthService{
		tx:     tx,
		users:  users,
		tokens: tokens,
		outbox: outbox,
		hasher: hasher,
		cfg:    cfg,
		now:    func() time.Time { return time.Now().UTC() },
	}
}

// Signup creates an inactive user, its activation token and the core.user_signup event in one
// transaction, so the event exists only if the user does. The relay publishes it afterwards.
func (s *AuthService) Signup(ctx context.Context, in SignupInput) (*domain.User, error) {
	// hashing is CPU and memory heavy, so it runs before the transaction to keep locks short
	hash, err := s.hasher.Hash(in.Password)
	if err != nil {
		return nil, err
	}
	token, err := opaquetoken.New()
	if err != nil {
		return nil, err
	}

	// a new account starts inactive and is activated through the emailed link
	user := &domain.User{
		Name:        strings.TrimSpace(in.Name),
		Email:       NormalizeEmail(in.Email),
		Password:    hash,
		IsActive:    false,
		ActivatedAt: nil,
	}
	expiresAt := s.now().Add(s.cfg.ActivationTokenTTL)

	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.users.Create(ctx, user); err != nil {
			return err
		}
		if err := s.tokens.Create(ctx, &domain.EmailVerificationToken{
			UserID:    user.ID,
			TokenHash: token.Hash,
			ExpiresAt: expiresAt,
		}); err != nil {
			return err
		}
		_, err := s.outbox.Add(ctx, events.TopicNotifications, userKey(user.ID), events.TypeUserSignup, events.UserSignupPayload{
			UserID:          user.ID,
			Name:            user.Name,
			Email:           user.Email,
			SignedUpAt:      user.JoinedAt,
			ActivationToken: token.Raw,
			TokenExpiresAt:  expiresAt,
		})
		return err
	})
	if err != nil {
		return nil, err
	}

	return user, nil
}

// Activate consumes an activation token. The user update, the token and the core.user_activated
// event commit together; repeating an already used link succeeds without sending a second email.
func (s *AuthService) Activate(ctx context.Context, rawToken string) (ActivationResult, error) {
	result := ActivationSucceeded

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		token, err := s.tokens.FindByHashForUpdate(ctx, opaquetoken.Hash(rawToken))
		if err != nil {
			return err
		}

		if token.UsedAt != nil || token.User.IsActive {
			result = ActivationAlreadyDone
			return nil
		}

		now := s.now()
		if token.IsExpired(now) {
			return domain.ErrActivationTokenExpired
		}

		if err := s.users.Activate(ctx, token.UserID, now); err != nil {
			return err
		}
		if err := s.tokens.MarkUsed(ctx, token.ID, now); err != nil {
			return err
		}
		_, err = s.outbox.Add(ctx, events.TopicNotifications, userKey(token.UserID), events.TypeUserActivated, events.UserActivatedPayload{
			UserID:      token.UserID,
			Name:        token.User.Name,
			Email:       token.User.Email,
			ActivatedAt: now,
		})
		return err
	})
	if err != nil {
		return 0, err
	}

	return result, nil
}

// NormalizeEmail makes addresses comparable, so Jane@Example.com and jane@example.com are one account.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// userKey partitions a user's events together so consumers see them in order.
func userKey(id int64) string {
	return strconv.FormatInt(id, 10)
}
