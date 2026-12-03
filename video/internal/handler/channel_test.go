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

	"github.com/farhapartex/utube/pkg/auth"
	"github.com/farhapartex/utube/video/internal/domain"
	"github.com/farhapartex/utube/video/internal/service"
)

type fakeChannels struct {
	err   error
	owner int64
	input service.CreateChannelInput
}

func (f *fakeChannels) Create(_ context.Context, owner int64, in service.CreateChannelInput) (*domain.Channel, error) {
	f.owner, f.input = owner, in
	if f.err != nil {
		return nil, f.err
	}
	c := &domain.Channel{OwnerUserID: owner, Handle: in.Handle, Name: in.Name, Description: in.Description}
	c.ID, c.CreatedAt = 9, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return c, nil
}

// asUser42 stands in for auth.Required.
func asUser42(c *gin.Context) {
	c.Request = c.Request.WithContext(auth.WithPrincipal(c.Request.Context(), auth.Principal{UserID: 42, SessionID: 7}))
}

func postChannel(t *testing.T, fake *fakeChannels, body string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	NewChannelHandler(fake, asUser42, slog.New(slog.NewTextHandler(io.Discard, nil))).Register(r)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/channels", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
}

func TestCreateChannelUsesOwnerFromToken(t *testing.T) {
	fake := &fakeChannels{}
	w := postChannel(t, fake, `{"handle":" janecooks ","name":"  Jane Cooks ","owner_user_id":1}`)

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", w.Code, w.Body)
	}
	if fake.owner != 42 {
		t.Errorf("owner = %d, want 42 from the token, not the body", fake.owner)
	}
	if fake.input.Handle != "janecooks" || fake.input.Name != "Jane Cooks" {
		t.Errorf("fields must be trimmed, got %+v", fake.input)
	}
	want := `{"data":{"id":9,"handle":"janecooks","name":"Jane Cooks","description":"","created_at":"2026-01-01T00:00:00Z"}}`
	if w.Body.String() != want {
		t.Errorf("body = %s", w.Body)
	}
}

func TestCreateChannelErrors(t *testing.T) {
	cases := map[string]struct {
		body string
		err  error
		want int
	}{
		"missing name":   {`{"handle":"janecooks","name":"   "}`, nil, http.StatusBadRequest},
		"invalid handle": {`{"handle":"j!","name":"Jane"}`, domain.ErrInvalidHandle, http.StatusBadRequest},
		"handle taken":   {`{"handle":"janecooks","name":"Jane"}`, domain.ErrHandleTaken, http.StatusConflict},
		"has channel":    {`{"handle":"janecooks","name":"Jane"}`, domain.ErrChannelExists, http.StatusConflict},
		"internal":       {`{"handle":"janecooks","name":"Jane"}`, errors.New("db down"), http.StatusInternalServerError},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if w := postChannel(t, &fakeChannels{err: tc.err}, tc.body); w.Code != tc.want {
				t.Fatalf("status = %d, want %d, body %s", w.Code, tc.want, w.Body)
			}
		})
	}
}
