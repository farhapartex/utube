package accesstoken

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

type jwksServer struct {
	*httptest.Server
	keys  atomic.Value
	calls atomic.Int32
}

func newJWKSServer(t *testing.T, keys ...ed25519.PublicKey) *jwksServer {
	t.Helper()
	s := &jwksServer{}
	s.keys.Store(keys)
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		s.calls.Add(1)
		_ = json.NewEncoder(w).Encode(NewJWKS(s.keys.Load().([]ed25519.PublicKey)...))
	}))
	t.Cleanup(s.Close)
	return s
}

func newRemote(url string, minRefresh time.Duration) *RemoteKeySet {
	return NewRemoteKeySet(RemoteKeySetConfig{
		URL:                url,
		FetchTimeout:       time.Second,
		MaxAge:             time.Hour,
		MinRefreshInterval: minRefresh,
		RetryInterval:      0,
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
}

func TestRemoteKeySetVerifiesTokensFromJWKS(t *testing.T) {
	key := newKey(t)
	srv := newJWKSServer(t, key.Public().(ed25519.PublicKey))
	token, _ := NewIssuer(key, testCfg).Issue(42, 7)

	verifier := NewKeySetVerifier(newRemote(srv.URL, 0), testCfg)

	claims, err := verifier.Verify(token.Value)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if uid, _ := claims.UserID(); uid != 42 || claims.SessionID != 7 {
		t.Errorf("unexpected claims %+v", claims)
	}
	if _, err := verifier.Verify(token.Value); err != nil || srv.calls.Load() != 1 {
		t.Errorf("keys must be cached, fetched %d times, err %v", srv.calls.Load(), err)
	}
}

func TestRemoteKeySetPicksUpRotatedKey(t *testing.T) {
	oldKey, newKeyPriv := newKey(t), newKey(t)
	srv := newJWKSServer(t, oldKey.Public().(ed25519.PublicKey))
	keys := newRemote(srv.URL, 0)
	if _, err := keys.PublicKey(KeyID(oldKey.Public().(ed25519.PublicKey))); err != nil {
		t.Fatal(err)
	}

	srv.keys.Store([]ed25519.PublicKey{oldKey.Public().(ed25519.PublicKey), newKeyPriv.Public().(ed25519.PublicKey)})
	token, _ := NewIssuer(newKeyPriv, testCfg).Issue(1, 1)

	if _, err := NewKeySetVerifier(keys, testCfg).Verify(token.Value); err != nil {
		t.Fatalf("a token signed with a rotated key must verify after refetch: %v", err)
	}
}

func TestRemoteKeySetLimitsRefetchForUnknownKids(t *testing.T) {
	srv := newJWKSServer(t, newKey(t).Public().(ed25519.PublicKey))
	keys := newRemote(srv.URL, time.Minute)

	for range 50 {
		if _, err := keys.PublicKey("made-up"); !errors.Is(err, ErrUnknownKey) {
			t.Fatalf("err = %v, want ErrUnknownKey", err)
		}
	}
	if n := srv.calls.Load(); n != 1 {
		t.Errorf("unknown kids caused %d fetches, want 1", n)
	}
}

func TestRemoteKeySetKeepsCachedKeysWhenIssuerIsDown(t *testing.T) {
	key := newKey(t)
	srv := newJWKSServer(t, key.Public().(ed25519.PublicKey))
	keys := newRemote(srv.URL, 0)
	kid := KeyID(key.Public().(ed25519.PublicKey))
	if _, err := keys.PublicKey(kid); err != nil {
		t.Fatal(err)
	}

	srv.Close()
	keys.mu.Lock()
	keys.fetchedAt = time.Time{}
	keys.mu.Unlock()

	if _, err := keys.PublicKey(kid); err != nil {
		t.Errorf("a stale cached key must still be used while the issuer is down: %v", err)
	}
}

func TestRemoteKeySetRetriesSoonAfterFailedFetch(t *testing.T) {
	key := newKey(t)
	kid := KeyID(key.Public().(ed25519.PublicKey))
	srv := newJWKSServer(t, key.Public().(ed25519.PublicKey))
	url := srv.URL
	srv.Close()

	// started before the issuer: the first fetch fails
	keys := newRemote(url, time.Hour)
	if err := keys.Refresh(context.Background()); err == nil {
		t.Fatal("fetch from a stopped server must fail")
	}

	// the issuer comes up on the same address
	up := newJWKSServer(t, key.Public().(ed25519.PublicKey))
	keys.cfg.URL = up.URL

	if _, err := keys.PublicKey(kid); err != nil {
		t.Fatalf("after a failed fetch the next lookup must retry instead of waiting MinRefreshInterval: %v", err)
	}
}
