package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/farhapartex/utube/core/internal/domain"
	"github.com/farhapartex/utube/pkg/events"
)

type fakeTx struct {
	committed bool
}

func (f *fakeTx) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	err := fn(ctx)
	f.committed = err == nil
	return err
}

type fakeUsers struct {
	err     error
	created *domain.User
}

func (f *fakeUsers) Create(_ context.Context, u *domain.User) error {
	if f.err != nil {
		return f.err
	}
	u.ID = 42
	u.JoinedAt = time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)
	f.created = u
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

func TestSignupCreatesUserAndOutboxEvent(t *testing.T) {
	tx, users, outbox := &fakeTx{}, &fakeUsers{}, &fakeOutbox{}
	svc := NewAuthService(tx, users, outbox, fakeHasher{})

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
	if !tx.committed {
		t.Error("transaction was not committed")
	}
	if user.IsActive || user.ActivatedAt != nil {
		t.Errorf("new user must start inactive, got is_active=%v activated_at=%v", user.IsActive, user.ActivatedAt)
	}

	if len(outbox.calls) != 1 {
		t.Fatalf("outbox calls = %d, want 1", len(outbox.calls))
	}
	call := outbox.calls[0]
	if call.topic != events.TopicNotifications || call.eventType != events.TypeUserSignup || call.key != "42" {
		t.Errorf("unexpected outbox call %+v", call)
	}
	payload, ok := call.payload.(events.UserSignupPayload)
	if !ok {
		t.Fatalf("payload type %T, want events.UserSignupPayload", call.payload)
	}
	if payload.UserID != 42 || payload.Email != "jane.doe@example.com" || !payload.SignedUpAt.Equal(user.JoinedAt) {
		t.Errorf("unexpected payload %+v", payload)
	}
}

func TestSignupDuplicateEmailWritesNoEvent(t *testing.T) {
	tx, users, outbox := &fakeTx{}, &fakeUsers{err: domain.ErrEmailAlreadyExists}, &fakeOutbox{}
	svc := NewAuthService(tx, users, outbox, fakeHasher{})

	_, err := svc.Signup(context.Background(), SignupInput{Name: "Jane", Email: "jane@example.com", Password: "s3cret-password"})

	if !errors.Is(err, domain.ErrEmailAlreadyExists) {
		t.Fatalf("err = %v, want ErrEmailAlreadyExists", err)
	}
	if tx.committed {
		t.Error("transaction must roll back on duplicate email")
	}
	if len(outbox.calls) != 0 {
		t.Error("no event may be recorded for a failed signup")
	}
}
