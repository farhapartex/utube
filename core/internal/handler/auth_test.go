package handler

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/farhapartex/utube/core/internal/domain"
	"github.com/farhapartex/utube/core/internal/service"
)

type fakeSignupper struct {
	err   error
	input service.SignupInput
}

func (f *fakeSignupper) Signup(_ context.Context, in service.SignupInput) (*domain.User, error) {
	f.input = in
	if f.err != nil {
		return nil, f.err
	}
	return &domain.User{BaseModel: domain.BaseModel{ID: 1}, Name: in.Name, Email: in.Email, JoinedAt: time.Now()}, nil
}

func performSignup(t *testing.T, svc Signupper, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)

	r := gin.New()
	NewAuthHandler(svc, slog.New(slog.NewTextHandler(io.Discard, nil))).Register(r)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/auth/signup", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
}

func TestSignupTrimsNameAndEmailButNotPassword(t *testing.T) {
	svc := &fakeSignupper{}
	w := performSignup(t, svc, `{"name":"  Jane  ","email":"  Jane@Example.com ","password":" pass word "}`)

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body)
	}
	if svc.input.Name != "Jane" || svc.input.Email != "Jane@Example.com" {
		t.Errorf("name/email not trimmed: %+v", svc.input)
	}
	if svc.input.Password != " pass word " {
		t.Errorf("password must be passed through unchanged, got %q", svc.input.Password)
	}
}

func TestSignupResponses(t *testing.T) {
	valid := `{"name":"Jane","email":"jane@example.com","password":"s3cret-password"}`

	cases := []struct {
		name string
		body string
		err  error
		want int
	}{
		{"created", valid, nil, http.StatusCreated},
		{"invalid email", `{"name":"Jane","email":"nope","password":"s3cret-password"}`, nil, http.StatusBadRequest},
		{"short password", `{"name":"Jane","email":"jane@example.com","password":"short"}`, nil, http.StatusBadRequest},
		{"malformed json", `{"name":`, nil, http.StatusBadRequest},
		{"duplicate email", valid, domain.ErrEmailAlreadyExists, http.StatusConflict},
		{"unexpected error", valid, errors.New("db down"), http.StatusInternalServerError},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := performSignup(t, &fakeSignupper{err: tc.err}, tc.body)
			if w.Code != tc.want {
				t.Fatalf("status = %d, want %d, body = %s", w.Code, tc.want, w.Body)
			}
			if tc.want == http.StatusInternalServerError && strings.Contains(w.Body.String(), "db down") {
				t.Error("internal error details must not leak to the client")
			}
			if tc.want == http.StatusCreated {
				want := `{"data":{"message":"` + signupSuccessMessage + `"}}`
				if w.Body.String() != want {
					t.Errorf("body = %s, want %s", w.Body, want)
				}
			}
		})
	}
}
