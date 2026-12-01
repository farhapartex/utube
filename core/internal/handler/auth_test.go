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

type fakeAuth struct {
	err         error
	input       service.SignupInput
	activation  service.ActivationResult
	activateArg string
}

func (f *fakeAuth) Signup(_ context.Context, in service.SignupInput) (*domain.User, error) {
	f.input = in
	if f.err != nil {
		return nil, f.err
	}
	return &domain.User{BaseModel: domain.BaseModel{ID: 1}, Name: in.Name, Email: in.Email, JoinedAt: time.Now()}, nil
}

func (f *fakeAuth) Activate(_ context.Context, rawToken string) (service.ActivationResult, error) {
	f.activateArg = rawToken
	return f.activation, f.err
}

func perform(t *testing.T, auth AuthUseCases, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)

	r := gin.New()
	NewAuthHandler(auth, slog.New(slog.NewTextHandler(io.Discard, nil))).Register(r)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
}

func messageBody(msg string) string {
	return `{"data":{"message":"` + msg + `"}}`
}

func TestSignupTrimsNameAndEmailButNotPassword(t *testing.T) {
	auth := &fakeAuth{}
	w := perform(t, auth, "/auth/signup", `{"name":"  Jane  ","email":"  Jane@Example.com ","password":" pass word "}`)

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body)
	}
	if auth.input.Name != "Jane" || auth.input.Email != "Jane@Example.com" {
		t.Errorf("name/email not trimmed: %+v", auth.input)
	}
	if auth.input.Password != " pass word " {
		t.Errorf("password must be passed through unchanged, got %q", auth.input.Password)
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
			w := perform(t, &fakeAuth{err: tc.err}, "/auth/signup", tc.body)
			if w.Code != tc.want {
				t.Fatalf("status = %d, want %d, body = %s", w.Code, tc.want, w.Body)
			}
			if tc.want == http.StatusInternalServerError && strings.Contains(w.Body.String(), "db down") {
				t.Error("internal error details must not leak to the client")
			}
			if tc.want == http.StatusCreated && w.Body.String() != messageBody(signupSuccessMessage) {
				t.Errorf("body = %s", w.Body)
			}
		})
	}
}

func TestActivateResponses(t *testing.T) {
	valid := `{"token":"  raw-token  "}`

	cases := []struct {
		name     string
		body     string
		result   service.ActivationResult
		err      error
		wantCode int
		wantBody string
	}{
		{"activated", valid, service.ActivationSucceeded, nil, http.StatusOK, messageBody(activatedMessage)},
		{"already activated", valid, service.ActivationAlreadyDone, nil, http.StatusOK, messageBody(alreadyActivatedMessage)},
		{"invalid token", valid, 0, domain.ErrInvalidActivationToken, http.StatusBadRequest, ""},
		{"expired token", valid, 0, domain.ErrActivationTokenExpired, http.StatusBadRequest, ""},
		{"missing token", `{}`, 0, nil, http.StatusBadRequest, ""},
		{"unexpected error", valid, 0, errors.New("db down"), http.StatusInternalServerError, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			auth := &fakeAuth{activation: tc.result, err: tc.err}
			w := perform(t, auth, "/auth/activate", tc.body)

			if w.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d, body = %s", w.Code, tc.wantCode, w.Body)
			}
			if tc.wantBody != "" && w.Body.String() != tc.wantBody {
				t.Errorf("body = %s, want %s", w.Body, tc.wantBody)
			}
			if tc.wantCode == http.StatusOK && auth.activateArg != "raw-token" {
				t.Errorf("token must be trimmed, got %q", auth.activateArg)
			}
			if strings.Contains(w.Body.String(), "db down") {
				t.Error("internal error details must not leak to the client")
			}
		})
	}
}
