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
	loginEmail  string
	client      service.ClientInfo
	refreshArg  string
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

func (f *fakeAuth) Login(_ context.Context, email, _ string, client service.ClientInfo) (service.TokenPair, error) {
	f.loginEmail, f.client = email, client
	if f.err != nil {
		return service.TokenPair{}, f.err
	}
	return testPair, nil
}

func (f *fakeAuth) Refresh(_ context.Context, raw string) (service.TokenPair, error) {
	f.refreshArg = raw
	if f.err != nil {
		return service.TokenPair{}, f.err
	}
	return testPair, nil
}

var handlerNow = time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC)

var testPair = service.TokenPair{
	AccessToken:      "access-jwt",
	AccessExpiresAt:  handlerNow.Add(15 * time.Minute),
	RefreshToken:     "refresh-opaque",
	RefreshExpiresAt: handlerNow.Add(30 * 24 * time.Hour),
}

func perform(t *testing.T, auth *fakeAuth, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)

	r := gin.New()
	h := NewAuthHandler(auth, auth, AuthLimits{}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	h.now = func() time.Time { return handlerNow }
	h.Register(r)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "test-agent")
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

const tokenBody = `{"data":{"access_token":"access-jwt","token_type":"Bearer","expires_in":900,"refresh_token":"refresh-opaque","refresh_expires_in":2592000}}`

func TestLoginResponses(t *testing.T) {
	valid := `{"email":"  jane@example.com ","password":"s3cret-password"}`

	cases := []struct {
		name     string
		body     string
		err      error
		wantCode int
	}{
		{"success", valid, nil, http.StatusOK},
		{"invalid credentials", valid, domain.ErrInvalidCredentials, http.StatusUnauthorized},
		{"not activated", valid, domain.ErrAccountNotActivated, http.StatusForbidden},
		{"missing password", `{"email":"jane@example.com"}`, nil, http.StatusBadRequest},
		{"unexpected error", valid, errors.New("db down"), http.StatusInternalServerError},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			auth := &fakeAuth{err: tc.err}
			w := perform(t, auth, "/auth/login", tc.body)

			if w.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d, body = %s", w.Code, tc.wantCode, w.Body)
			}
			if tc.wantCode == http.StatusOK {
				if w.Body.String() != tokenBody {
					t.Errorf("body = %s, want %s", w.Body, tokenBody)
				}
				if auth.loginEmail != "jane@example.com" || auth.client.UserAgent != "test-agent" || auth.client.IPAddress == "" {
					t.Errorf("email not trimmed or client info missing: %q %+v", auth.loginEmail, auth.client)
				}
			}
			if strings.Contains(w.Body.String(), "db down") {
				t.Error("internal error details must not leak to the client")
			}
		})
	}
}

func TestRefreshResponses(t *testing.T) {
	valid := `{"refresh_token":" refresh-opaque "}`

	cases := []struct {
		name     string
		body     string
		err      error
		wantCode int
	}{
		{"success", valid, nil, http.StatusOK},
		{"invalid", valid, domain.ErrInvalidRefreshToken, http.StatusUnauthorized},
		{"reused", valid, domain.ErrRefreshTokenReused, http.StatusUnauthorized},
		{"missing token", `{}`, nil, http.StatusBadRequest},
		{"unexpected error", valid, errors.New("db down"), http.StatusInternalServerError},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			auth := &fakeAuth{err: tc.err}
			w := perform(t, auth, "/auth/refresh", tc.body)

			if w.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d, body = %s", w.Code, tc.wantCode, w.Body)
			}
			if tc.wantCode == http.StatusOK && (w.Body.String() != tokenBody || auth.refreshArg != "refresh-opaque") {
				t.Errorf("body = %s, token arg = %q", w.Body, auth.refreshArg)
			}
			if tc.name == "reused" && strings.Contains(w.Body.String(), "already used") {
				t.Error("reuse detection must not be revealed to the caller")
			}
		})
	}
}
