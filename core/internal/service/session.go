package service

import (
	"context"
	"errors"
	"time"
	"unicode/utf8"

	"github.com/farhapartex/utube/core/internal/domain"
	"github.com/farhapartex/utube/pkg/accesstoken"
	"github.com/farhapartex/utube/pkg/events"
	"github.com/farhapartex/utube/pkg/opaquetoken"
	"github.com/farhapartex/utube/pkg/password"
)

const maxUserAgentLength = 512

type UserFinder interface {
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
}

type SessionStore interface {
	Create(ctx context.Context, s *domain.AuthSession) error
	Revoke(ctx context.Context, id int64, at time.Time) (bool, error)
}

type RefreshTokenStore interface {
	Create(ctx context.Context, t *domain.RefreshToken) error
	FindByHashForUpdate(ctx context.Context, hash string) (*domain.RefreshToken, error)
	MarkUsed(ctx context.Context, id int64, at time.Time) error
}

type PasswordVerifier interface {
	Hash(plain string) (string, error)
	Verify(plain, encoded string) error
}

type AccessTokenIssuer interface {
	Issue(userID, sessionID int64) (accesstoken.Token, error)
}

type ClientInfo struct {
	UserAgent string
	IPAddress string
}

type TokenPair struct {
	AccessToken      string
	AccessExpiresAt  time.Time
	RefreshToken     string
	RefreshExpiresAt time.Time
}

type SessionConfig struct {
	RefreshTokenTTL time.Duration
	// AccessTokenTTL bounds how long a revoked session's access tokens can still be presented.
	AccessTokenTTL time.Duration
}

// SessionService logs users in and rotates their tokens.
type SessionService struct {
	tx        Transactor
	users     UserFinder
	sessions  SessionStore
	refresh   RefreshTokenStore
	passwords PasswordVerifier
	access    AccessTokenIssuer
	outbox    OutboxWriter
	cfg       SessionConfig
	now       func() time.Time
	// dummyHash is verified when the email is unknown, so both paths take the same time and response
	// timing cannot reveal which emails are registered.
	dummyHash string
}

func NewSessionService(tx Transactor, users UserFinder, sessions SessionStore, refresh RefreshTokenStore,
	passwords PasswordVerifier, access AccessTokenIssuer, outbox OutboxWriter, cfg SessionConfig) (*SessionService, error) {
	dummy, err := opaquetoken.New()
	if err != nil {
		return nil, err
	}
	dummyHash, err := passwords.Hash(dummy.Raw)
	if err != nil {
		return nil, err
	}

	return &SessionService{
		tx:        tx,
		users:     users,
		sessions:  sessions,
		refresh:   refresh,
		passwords: passwords,
		access:    access,
		outbox:    outbox,
		cfg:       cfg,
		now:       func() time.Time { return time.Now().UTC() },
		dummyHash: dummyHash,
	}, nil
}

func (s *SessionService) Login(ctx context.Context, email, plainPassword string, client ClientInfo) (TokenPair, error) {
	user, err := s.users.FindByEmail(ctx, NormalizeEmail(email))
	if errors.Is(err, domain.ErrUserNotFound) {
		_ = s.passwords.Verify(plainPassword, s.dummyHash)
		return TokenPair{}, domain.ErrInvalidCredentials
	}
	if err != nil {
		return TokenPair{}, err
	}

	if err := s.passwords.Verify(plainPassword, user.Password); err != nil {
		if errors.Is(err, password.ErrMismatch) {
			return TokenPair{}, domain.ErrInvalidCredentials
		}
		return TokenPair{}, err
	}

	// checked after the password so an unactivated account is only revealed to its owner
	if !user.IsActive {
		return TokenPair{}, domain.ErrAccountNotActivated
	}

	var pair TokenPair
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		session := &domain.AuthSession{
			UserID:    user.ID,
			UserAgent: truncate(client.UserAgent, maxUserAgentLength),
			IPAddress: client.IPAddress,
		}
		if err := s.sessions.Create(ctx, session); err != nil {
			return err
		}
		pair, err = s.issuePair(ctx, user.ID, session.ID)
		return err
	})
	return pair, err
}

// Refresh exchanges a refresh token for a new pair. Each token works once; a reused token means it
// leaked, so the session is revoked and both the attacker and the user must log in again.
func (s *SessionService) Refresh(ctx context.Context, rawRefreshToken string) (TokenPair, error) {
	var (
		pair   TokenPair
		reused bool
	)

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		token, err := s.refresh.FindByHashForUpdate(ctx, opaquetoken.Hash(rawRefreshToken))
		if err != nil {
			return err
		}

		now := s.now()
		if token.UsedAt != nil {
			// commit the revocation; returning an error here would roll it back
			reused = true
			return s.revoke(ctx, token.Session.UserID, token.SessionID, events.RevokeReasonRefreshTokenReused, now)
		}

		session := token.Session
		if session.IsRevoked() || token.IsExpired(now) || !session.User.IsActive {
			return domain.ErrInvalidRefreshToken
		}

		if err := s.refresh.MarkUsed(ctx, token.ID, now); err != nil {
			return err
		}
		pair, err = s.issuePair(ctx, session.UserID, session.ID)
		return err
	})
	if err != nil {
		return TokenPair{}, err
	}
	if reused {
		return TokenPair{}, domain.ErrRefreshTokenReused
	}
	return pair, nil
}

// Logout revokes the session, which invalidates its refresh tokens here and, through the
// core.session_revoked event, its access tokens in every service. Repeating it is harmless.
func (s *SessionService) Logout(ctx context.Context, userID, sessionID int64) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		return s.revoke(ctx, userID, sessionID, events.RevokeReasonLogout, s.now())
	})
}

// revoke must run inside a transaction so the revocation and its event commit together.
func (s *SessionService) revoke(ctx context.Context, userID, sessionID int64, reason string, now time.Time) error {
	revoked, err := s.sessions.Revoke(ctx, sessionID, now)
	if err != nil || !revoked {
		return err
	}
	_, err = s.outbox.Add(ctx, events.TopicAuthEvents, userKey(userID), events.TypeSessionRevoked, events.SessionRevokedPayload{
		SessionID:        sessionID,
		UserID:           userID,
		Reason:           reason,
		RevokedAt:        now,
		TokensValidUntil: now.Add(s.cfg.AccessTokenTTL),
	})
	return err
}

func (s *SessionService) issuePair(ctx context.Context, userID, sessionID int64) (TokenPair, error) {
	refreshToken, err := opaquetoken.New()
	if err != nil {
		return TokenPair{}, err
	}
	refreshExpiresAt := s.now().Add(s.cfg.RefreshTokenTTL)

	if err := s.refresh.Create(ctx, &domain.RefreshToken{
		SessionID: sessionID,
		TokenHash: refreshToken.Hash,
		ExpiresAt: refreshExpiresAt,
	}); err != nil {
		return TokenPair{}, err
	}

	access, err := s.access.Issue(userID, sessionID)
	if err != nil {
		return TokenPair{}, err
	}

	return TokenPair{
		AccessToken:      access.Value,
		AccessExpiresAt:  access.ExpiresAt,
		RefreshToken:     refreshToken.Raw,
		RefreshExpiresAt: refreshExpiresAt,
	}, nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	// cut on a rune boundary so the stored value stays valid UTF-8
	for max > 0 && !utf8.RuneStart(s[max]) {
		max--
	}
	return s[:max]
}
