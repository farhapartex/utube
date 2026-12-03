package accesstoken

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

const maxJWKSBytes = 1 << 20

type RemoteKeySetConfig struct {
	URL          string
	FetchTimeout time.Duration
	// MaxAge is how long fetched keys are trusted before a background refetch, so removed keys expire.
	MaxAge time.Duration
	// MinRefreshInterval limits refetches after a successful fetch, so tokens with made-up kids
	// cannot flood the issuer.
	MinRefreshInterval time.Duration
	// RetryInterval is the shorter wait after a failed fetch, so a service that started before the
	// issuer gets its keys within seconds instead of waiting the full MinRefreshInterval.
	RetryInterval time.Duration
}

// RemoteKeySet fetches the issuer's JWKS and caches it. An unknown kid triggers a refetch, which picks
// up rotated keys without a restart. If the issuer is down, cached keys keep working.
type RemoteKeySet struct {
	cfg    RemoteKeySetConfig
	client *http.Client
	log    *slog.Logger

	mu        sync.RWMutex
	keys      StaticKeys
	fetchedAt time.Time

	refreshMu   sync.Mutex
	lastAttempt time.Time
	lastFailed  bool
}

func NewRemoteKeySet(cfg RemoteKeySetConfig, log *slog.Logger) *RemoteKeySet {
	return &RemoteKeySet{
		cfg:    cfg,
		client: &http.Client{Timeout: cfg.FetchTimeout},
		log:    log.With("component", "jwks", "url", cfg.URL),
		keys:   StaticKeys{},
	}
}

func (s *RemoteKeySet) PublicKey(kid string) (ed25519.PublicKey, error) {
	s.mu.RLock()
	key, ok := s.keys[kid]
	stale := time.Since(s.fetchedAt) > s.cfg.MaxAge
	s.mu.RUnlock()

	if ok {
		if stale {
			go s.tryRefresh()
		}
		return key, nil
	}

	s.refresh(context.Background())

	s.mu.RLock()
	defer s.mu.RUnlock()
	if key, ok := s.keys[kid]; ok {
		return key, nil
	}
	return nil, ErrUnknownKey
}

// Refresh fetches the keys now; call it at startup so the first requests do not wait for a fetch.
func (s *RemoteKeySet) Refresh(ctx context.Context) error {
	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()
	return s.fetch(ctx)
}

func (s *RemoteKeySet) tryRefresh() {
	if !s.refreshMu.TryLock() {
		return
	}
	defer s.refreshMu.Unlock()
	if s.canFetch() {
		_ = s.fetch(context.Background())
	}
}

func (s *RemoteKeySet) refresh(ctx context.Context) {
	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()
	if s.canFetch() {
		_ = s.fetch(ctx)
	}
}

// canFetch must be called with refreshMu held.
func (s *RemoteKeySet) canFetch() bool {
	wait := s.cfg.MinRefreshInterval
	if s.lastFailed {
		wait = min(wait, s.cfg.RetryInterval)
	}
	return time.Since(s.lastAttempt) >= wait
}

// fetch must be called with refreshMu held.
func (s *RemoteKeySet) fetch(ctx context.Context) error {
	s.lastAttempt = time.Now()

	keys, err := s.download(ctx)
	s.lastFailed = err != nil
	if err != nil {
		s.log.Warn("jwks fetch failed, keeping cached keys", "error", err)
		return err
	}

	s.mu.Lock()
	s.keys, s.fetchedAt = keys, time.Now()
	s.mu.Unlock()
	s.log.Info("jwks loaded", "keys", len(keys))
	return nil
}

func (s *RemoteKeySet) download(ctx context.Context) (StaticKeys, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.cfg.URL, nil)
	if err != nil {
		return nil, fmt.Errorf("accesstoken: jwks request: %w", err)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("accesstoken: jwks fetch: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("accesstoken: jwks fetch: status %d", resp.StatusCode)
	}

	var set JWKS
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxJWKSBytes)).Decode(&set); err != nil {
		return nil, fmt.Errorf("accesstoken: jwks decode: %w", err)
	}
	return set.PublicKeys()
}
