package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/farhapartex/utube/core/internal/domain"
	"github.com/farhapartex/utube/pkg/accesstoken"
	"github.com/farhapartex/utube/pkg/events"
	"github.com/farhapartex/utube/pkg/opaquetoken"
	"github.com/farhapartex/utube/pkg/password"
)

type fakeUserFinder struct {
	user        *domain.User
	lookedUpFor string
}

func (f *fakeUserFinder) FindByEmail(_ context.Context, email string) (*domain.User, error) {
	f.lookedUpFor = email
	if f.user == nil || f.user.Email != email {
		return nil, domain.ErrUserNotFound
	}
	return f.user, nil
}

type fakeSessions struct {
	created        *domain.AuthSession
	revokedID      int64
	alreadyRevoked bool
}

func (f *fakeSessions) Create(_ context.Context, s *domain.AuthSession) error {
	s.ID = 7
	f.created = s
	return nil
}

func (f *fakeSessions) Revoke(_ context.Context, id int64, _ time.Time) (bool, error) {
	if f.alreadyRevoked {
		return false, nil
	}
	f.revokedID = id
	return true, nil
}

type fakeRefreshTokens struct {
	created []*domain.RefreshToken
	stored  *domain.RefreshToken
	usedID  int64
}

func (f *fakeRefreshTokens) Create(_ context.Context, t *domain.RefreshToken) error {
	f.created = append(f.created, t)
	return nil
}

func (f *fakeRefreshTokens) FindByHashForUpdate(_ context.Context, hash string) (*domain.RefreshToken, error) {
	if f.stored == nil || f.stored.TokenHash != hash {
		return nil, domain.ErrInvalidRefreshToken
	}
	return f.stored, nil
}

func (f *fakeRefreshTokens) MarkUsed(_ context.Context, id int64, _ time.Time) error {
	f.usedID = id
	return nil
}

// fakePasswords stores "hashed:<plain>" and records which hash Verify compared against.
type fakePasswords struct {
	verifiedAgainst string
}

func (f *fakePasswords) Hash(plain string) (string, error) { return "hashed:" + plain, nil }

func (f *fakePasswords) Verify(plain, encoded string) error {
	f.verifiedAgainst = encoded
	if encoded != "hashed:"+plain {
		return password.ErrMismatch
	}
	return nil
}

type fakeIssuer struct {
	userID, sessionID int64
}

func (f *fakeIssuer) Issue(userID, sessionID int64) (accesstoken.Token, error) {
	f.userID, f.sessionID = userID, sessionID
	return accesstoken.Token{Value: "access-jwt", ExpiresAt: fixedNow.Add(15 * time.Minute)}, nil
}

type sessionDeps struct {
	tx        *fakeTx
	users     *fakeUserFinder
	sessions  *fakeSessions
	refresh   *fakeRefreshTokens
	passwords *fakePasswords
	issuer    *fakeIssuer
	outbox    *fakeOutbox
}

func newSessionService(t *testing.T) (*SessionService, sessionDeps) {
	t.Helper()
	d := sessionDeps{
		tx:       &fakeTx{},
		sessions: &fakeSessions{},
		refresh:  &fakeRefreshTokens{},
		issuer:   &fakeIssuer{},
		outbox:   &fakeOutbox{},
		users: &fakeUserFinder{user: &domain.User{
			BaseModel: domain.BaseModel{ID: 42},
			Email:     "jane@example.com",
			Password:  "hashed:s3cret-password",
			IsActive:  true,
		}},
		passwords: &fakePasswords{},
	}
	svc, err := NewSessionService(d.tx, d.users, d.sessions, d.refresh, d.passwords, d.issuer, d.outbox,
		SessionConfig{RefreshTokenTTL: 30 * 24 * time.Hour, AccessTokenTTL: 15 * time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	svc.now = func() time.Time { return fixedNow }
	return svc, d
}

func TestLoginIssuesTokenPairForNewSession(t *testing.T) {
	svc, d := newSessionService(t)

	pair, err := svc.Login(context.Background(), "  Jane@Example.com ", "s3cret-password", ClientInfo{UserAgent: "curl/8", IPAddress: "10.0.0.1"})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}

	if d.users.lookedUpFor != "jane@example.com" {
		t.Errorf("email must be normalized before lookup, got %q", d.users.lookedUpFor)
	}
	if s := d.sessions.created; s == nil || s.UserID != 42 || s.UserAgent != "curl/8" || s.IPAddress != "10.0.0.1" {
		t.Fatalf("unexpected session %+v", d.sessions.created)
	}
	if d.issuer.userID != 42 || d.issuer.sessionID != 7 {
		t.Errorf("access token issued for user %d session %d", d.issuer.userID, d.issuer.sessionID)
	}
	if len(d.refresh.created) != 1 {
		t.Fatalf("refresh tokens created = %d, want 1", len(d.refresh.created))
	}
	stored := d.refresh.created[0]
	if stored.SessionID != 7 || stored.TokenHash != opaquetoken.Hash(pair.RefreshToken) || stored.TokenHash == pair.RefreshToken {
		t.Errorf("refresh token must be stored hashed for the session: %+v", stored)
	}
	if pair.AccessToken != "access-jwt" || !pair.RefreshExpiresAt.Equal(fixedNow.Add(30*24*time.Hour)) {
		t.Errorf("unexpected pair %+v", pair)
	}
	if !d.tx.committed {
		t.Error("transaction was not committed")
	}
}

func TestLoginFailures(t *testing.T) {
	cases := map[string]struct {
		email, password string
		mutate          func(*domain.User)
		want            error
	}{
		"unknown email":  {"nobody@example.com", "s3cret-password", nil, domain.ErrInvalidCredentials},
		"wrong password": {"jane@example.com", "wrong-password", nil, domain.ErrInvalidCredentials},
		"not activated":  {"jane@example.com", "s3cret-password", func(u *domain.User) { u.IsActive = false }, domain.ErrAccountNotActivated},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			svc, d := newSessionService(t)
			if tc.mutate != nil {
				tc.mutate(d.users.user)
			}

			_, err := svc.Login(context.Background(), tc.email, tc.password, ClientInfo{})
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if d.sessions.created != nil || len(d.refresh.created) != 0 {
				t.Error("a failed login must not create a session or tokens")
			}
		})
	}
}

func TestLoginUnknownEmailStillVerifiesAPassword(t *testing.T) {
	svc, d := newSessionService(t)

	_, _ = svc.Login(context.Background(), "nobody@example.com", "whatever", ClientInfo{})

	if d.passwords.verifiedAgainst != svc.dummyHash || svc.dummyHash == "" {
		t.Error("unknown emails must run a password check against the dummy hash to equalize timing")
	}
}

func storedRefreshToken(raw string, mutate func(*domain.RefreshToken)) *domain.RefreshToken {
	t := &domain.RefreshToken{
		BaseModel: domain.BaseModel{ID: 3},
		SessionID: 7,
		TokenHash: opaquetoken.Hash(raw),
		ExpiresAt: fixedNow.Add(time.Hour),
		Session: &domain.AuthSession{
			BaseModel: domain.BaseModel{ID: 7},
			UserID:    42,
			User:      &domain.User{BaseModel: domain.BaseModel{ID: 42}, IsActive: true},
		},
	}
	if mutate != nil {
		mutate(t)
	}
	return t
}

func TestRefreshRotatesToken(t *testing.T) {
	svc, d := newSessionService(t)
	d.refresh.stored = storedRefreshToken("old-token", nil)

	pair, err := svc.Refresh(context.Background(), "old-token")
	if err != nil {
		t.Fatalf("Refresh: %v", err)
	}

	if d.refresh.usedID != 3 {
		t.Error("the presented token must be marked used")
	}
	if len(d.refresh.created) != 1 || d.refresh.created[0].SessionID != 7 {
		t.Fatal("a new refresh token must be created in the same session")
	}
	if pair.RefreshToken == "old-token" || d.refresh.created[0].TokenHash != opaquetoken.Hash(pair.RefreshToken) {
		t.Error("refresh must return the new token, not the old one")
	}
	if d.issuer.userID != 42 || d.issuer.sessionID != 7 {
		t.Errorf("access token issued for user %d session %d", d.issuer.userID, d.issuer.sessionID)
	}
}

func TestRefreshReuseRevokesSession(t *testing.T) {
	svc, d := newSessionService(t)
	used := fixedNow.Add(-time.Minute)
	d.refresh.stored = storedRefreshToken("old-token", func(t *domain.RefreshToken) { t.UsedAt = &used })

	_, err := svc.Refresh(context.Background(), "old-token")

	if !errors.Is(err, domain.ErrRefreshTokenReused) {
		t.Fatalf("err = %v, want ErrRefreshTokenReused", err)
	}
	if d.sessions.revokedID != 7 || !d.tx.committed {
		t.Error("the session must be revoked and the revocation committed")
	}
	if len(d.refresh.created) != 0 {
		t.Error("no new token may be issued for a reused token")
	}
	assertSessionRevokedEvent(t, d.outbox, events.RevokeReasonRefreshTokenReused)
}

func assertSessionRevokedEvent(t *testing.T, outbox *fakeOutbox, reason string) {
	t.Helper()
	if len(outbox.calls) != 1 {
		t.Fatalf("outbox events = %d, want 1", len(outbox.calls))
	}
	call := outbox.calls[0]
	if call.topic != events.TopicAuthEvents || call.eventType != events.TypeSessionRevoked || call.key != "42" {
		t.Errorf("unexpected event %s on %s with key %s", call.eventType, call.topic, call.key)
	}
	want := events.SessionRevokedPayload{
		SessionID:        7,
		UserID:           42,
		Reason:           reason,
		RevokedAt:        fixedNow,
		TokensValidUntil: fixedNow.Add(15 * time.Minute),
	}
	if call.payload != want {
		t.Errorf("payload = %+v, want %+v", call.payload, want)
	}
}

func TestLogoutRevokesSessionAndPublishesEvent(t *testing.T) {
	svc, d := newSessionService(t)

	if err := svc.Logout(context.Background(), 42, 7); err != nil {
		t.Fatalf("Logout: %v", err)
	}

	if d.sessions.revokedID != 7 || !d.tx.committed {
		t.Error("the session must be revoked and the revocation committed")
	}
	assertSessionRevokedEvent(t, d.outbox, events.RevokeReasonLogout)
}

func TestLogoutOfRevokedSessionIsANoop(t *testing.T) {
	svc, d := newSessionService(t)
	d.sessions.alreadyRevoked = true

	if err := svc.Logout(context.Background(), 42, 7); err != nil {
		t.Fatalf("Logout: %v", err)
	}
	if len(d.outbox.calls) != 0 {
		t.Error("a repeated logout must not publish another event")
	}
}

func TestRefreshRejectsInvalidTokens(t *testing.T) {
	revoked := fixedNow.Add(-time.Minute)
	cases := map[string]*domain.RefreshToken{
		"unknown":         storedRefreshToken("other-token", nil),
		"expired":         storedRefreshToken("old-token", func(t *domain.RefreshToken) { t.ExpiresAt = fixedNow }),
		"session revoked": storedRefreshToken("old-token", func(t *domain.RefreshToken) { t.Session.RevokedAt = &revoked }),
		"user inactive":   storedRefreshToken("old-token", func(t *domain.RefreshToken) { t.Session.User.IsActive = false }),
	}

	for name, stored := range cases {
		t.Run(name, func(t *testing.T) {
			svc, d := newSessionService(t)
			d.refresh.stored = stored

			_, err := svc.Refresh(context.Background(), "old-token")
			if !errors.Is(err, domain.ErrInvalidRefreshToken) {
				t.Fatalf("err = %v, want ErrInvalidRefreshToken", err)
			}
			if d.refresh.usedID != 0 || len(d.refresh.created) != 0 || d.tx.committed {
				t.Error("an invalid token must change nothing")
			}
		})
	}
}

func TestTruncateKeepsValidUTF8(t *testing.T) {
	got := truncate(strings.Repeat("é", 300), 511)
	if len(got) > 511 || !strings.HasSuffix(got, "é") {
		t.Errorf("truncate cut a multi-byte rune: len=%d", len(got))
	}
}
