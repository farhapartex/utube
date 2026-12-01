package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/farhapartex/utube/core/internal/domain"
	"github.com/farhapartex/utube/pkg/events"
	"github.com/farhapartex/utube/pkg/opaquetoken"
)

var fixedNow = time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)

type fakeTx struct {
	committed bool
}

func (f *fakeTx) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	err := fn(ctx)
	f.committed = err == nil
	return err
}

type fakeUsers struct {
	createErr   error
	created     *domain.User
	activatedID int64
	activatedAt time.Time
}

func (f *fakeUsers) Create(_ context.Context, u *domain.User) error {
	if f.createErr != nil {
		return f.createErr
	}
	u.ID = 42
	u.JoinedAt = fixedNow
	f.created = u
	return nil
}

func (f *fakeUsers) Activate(_ context.Context, id int64, at time.Time) error {
	f.activatedID, f.activatedAt = id, at
	return nil
}

type fakeTokens struct {
	created *domain.EmailVerificationToken
	stored  *domain.EmailVerificationToken
	usedID  int64
}

func (f *fakeTokens) Create(_ context.Context, t *domain.EmailVerificationToken) error {
	f.created = t
	return nil
}

func (f *fakeTokens) FindByHashForUpdate(_ context.Context, hash string) (*domain.EmailVerificationToken, error) {
	if f.stored == nil || f.stored.TokenHash != hash {
		return nil, domain.ErrInvalidActivationToken
	}
	return f.stored, nil
}

func (f *fakeTokens) MarkUsed(_ context.Context, id int64, _ time.Time) error {
	f.usedID = id
	return nil
}

type outboxCall struct {
	topic, key, eventType string
	payload               any
}

type fakeOutbox struct {
	calls []outboxCall
}

func (f *fakeOutbox) Add(_ context.Context, topic, key, eventType string, payload any) (events.Envelope, error) {
	f.calls = append(f.calls, outboxCall{topic, key, eventType, payload})
	return events.Envelope{ID: "evt-1"}, nil
}

type fakeHasher struct{}

func (fakeHasher) Hash(plain string) (string, error) { return "hashed:" + plain, nil }

type deps struct {
	tx     *fakeTx
	users  *fakeUsers
	tokens *fakeTokens
	outbox *fakeOutbox
}

func newTestService() (*AuthService, deps) {
	d := deps{tx: &fakeTx{}, users: &fakeUsers{}, tokens: &fakeTokens{}, outbox: &fakeOutbox{}}
	svc := NewAuthService(d.tx, d.users, d.tokens, d.outbox, fakeHasher{}, AuthConfig{ActivationTokenTTL: 24 * time.Hour})
	svc.now = func() time.Time { return fixedNow }
	return svc, d
}

func TestSignupCreatesInactiveUserTokenAndEvent(t *testing.T) {
	svc, d := newTestService()

	user, err := svc.Signup(context.Background(), SignupInput{
		Name:     "  Jane Doe ",
		Email:    "  Jane.Doe@Example.COM ",
		Password: "s3cret-password",
	})
	if err != nil {
		t.Fatalf("Signup: %v", err)
	}

	if user.Name != "Jane Doe" || user.Email != "jane.doe@example.com" {
		t.Errorf("user not normalized: name=%q email=%q", user.Name, user.Email)
	}
	if user.Password != "hashed:s3cret-password" {
		t.Errorf("password must be stored hashed, got %q", user.Password)
	}
	if user.IsActive || user.ActivatedAt != nil {
		t.Errorf("new user must start inactive, got is_active=%v activated_at=%v", user.IsActive, user.ActivatedAt)
	}
	if !d.tx.committed {
		t.Error("transaction was not committed")
	}

	tok := d.tokens.created
	if tok == nil || tok.UserID != 42 || !tok.ExpiresAt.Equal(fixedNow.Add(24*time.Hour)) {
		t.Fatalf("unexpected token %+v", tok)
	}

	if len(d.outbox.calls) != 1 {
		t.Fatalf("outbox calls = %d, want 1", len(d.outbox.calls))
	}
	call := d.outbox.calls[0]
	if call.topic != events.TopicNotifications || call.eventType != events.TypeUserSignup || call.key != "42" {
		t.Errorf("unexpected outbox call %+v", call)
	}
	payload, ok := call.payload.(events.UserSignupPayload)
	if !ok {
		t.Fatalf("payload type %T, want events.UserSignupPayload", call.payload)
	}
	if payload.ActivationToken == "" || opaquetoken.Hash(payload.ActivationToken) != tok.TokenHash {
		t.Error("event must carry the raw token whose hash is stored")
	}
	if payload.ActivationToken == tok.TokenHash {
		t.Error("the stored value must be the hash, not the raw token")
	}
	if !payload.TokenExpiresAt.Equal(tok.ExpiresAt) || payload.Email != "jane.doe@example.com" {
		t.Errorf("unexpected payload %+v", payload)
	}
}

func TestSignupDuplicateEmailWritesNoTokenOrEvent(t *testing.T) {
	svc, d := newTestService()
	d.users.createErr = domain.ErrEmailAlreadyExists

	_, err := svc.Signup(context.Background(), SignupInput{Name: "Jane", Email: "jane@example.com", Password: "s3cret-password"})

	if !errors.Is(err, domain.ErrEmailAlreadyExists) {
		t.Fatalf("err = %v, want ErrEmailAlreadyExists", err)
	}
	if d.tx.committed || d.tokens.created != nil || len(d.outbox.calls) != 0 {
		t.Error("a failed signup must roll back and record neither a token nor an event")
	}
}

func storedToken(raw string, mutate func(*domain.EmailVerificationToken)) *domain.EmailVerificationToken {
	t := &domain.EmailVerificationToken{
		BaseModel: domain.BaseModel{ID: 7},
		UserID:    42,
		TokenHash: opaquetoken.Hash(raw),
		ExpiresAt: fixedNow.Add(time.Hour),
		User:      &domain.User{BaseModel: domain.BaseModel{ID: 42}, Name: "Jane", Email: "jane@example.com"},
	}
	if mutate != nil {
		mutate(t)
	}
	return t
}

func TestActivateActivatesUserAndRecordsEvent(t *testing.T) {
	svc, d := newTestService()
	d.tokens.stored = storedToken("raw-token", nil)

	result, err := svc.Activate(context.Background(), "raw-token")
	if err != nil || result != ActivationSucceeded {
		t.Fatalf("Activate = (%v, %v), want (ActivationSucceeded, nil)", result, err)
	}

	if d.users.activatedID != 42 || !d.users.activatedAt.Equal(fixedNow) {
		t.Errorf("user not activated: id=%d at=%v", d.users.activatedID, d.users.activatedAt)
	}
	if d.tokens.usedID != 7 {
		t.Error("token must be marked used")
	}
	if len(d.outbox.calls) != 1 || d.outbox.calls[0].eventType != events.TypeUserActivated || d.outbox.calls[0].key != "42" {
		t.Fatalf("unexpected outbox calls %+v", d.outbox.calls)
	}
	payload := d.outbox.calls[0].payload.(events.UserActivatedPayload)
	if payload.Email != "jane@example.com" || !payload.ActivatedAt.Equal(fixedNow) {
		t.Errorf("unexpected payload %+v", payload)
	}
}

func TestActivateRepeatedLinkIsHarmless(t *testing.T) {
	used := fixedNow.Add(-time.Minute)
	for name, mutate := range map[string]func(*domain.EmailVerificationToken){
		"token already used":  func(t *domain.EmailVerificationToken) { t.UsedAt = &used },
		"user already active": func(t *domain.EmailVerificationToken) { t.User.IsActive = true },
	} {
		t.Run(name, func(t *testing.T) {
			svc, d := newTestService()
			d.tokens.stored = storedToken("raw-token", mutate)

			result, err := svc.Activate(context.Background(), "raw-token")
			if err != nil || result != ActivationAlreadyDone {
				t.Fatalf("Activate = (%v, %v), want (ActivationAlreadyDone, nil)", result, err)
			}
			if d.users.activatedID != 0 || len(d.outbox.calls) != 0 {
				t.Error("a repeated activation must not update the user or send another email")
			}
		})
	}
}

func TestActivateRejectsExpiredAndUnknownTokens(t *testing.T) {
	cases := map[string]struct {
		stored *domain.EmailVerificationToken
		want   error
	}{
		"expired": {storedToken("raw-token", func(t *domain.EmailVerificationToken) { t.ExpiresAt = fixedNow }), domain.ErrActivationTokenExpired},
		"unknown": {storedToken("other-token", nil), domain.ErrInvalidActivationToken},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			svc, d := newTestService()
			d.tokens.stored = tc.stored

			_, err := svc.Activate(context.Background(), "raw-token")
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
			if d.tx.committed || d.users.activatedID != 0 || d.tokens.usedID != 0 || len(d.outbox.calls) != 0 {
				t.Error("a rejected token must change nothing")
			}
		})
	}
}
