package authn

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

var ErrNoKeys = errors.New("authn: can't fetch the gateway's keys")

const fetchEvery = 10 * time.Second

type Remote struct {
	url    string
	log    *slog.Logger
	client *http.Client
	now    func() time.Time

	mu      sync.Mutex
	keys    Keys
	fetched time.Time
}

func NewRemote(url string, log *slog.Logger) *Remote {
	return &Remote{url: url, log: log, client: &http.Client{Timeout: 2 * time.Second}, now: time.Now}
}

func (r *Remote) Key(ctx context.Context, kid string) (ed25519.PublicKey, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if key, ok := r.keys[kid]; ok {
		return key, nil
	}
	if r.now().Sub(r.fetched) < fetchEvery {
		return nil, ErrUnknownKey
	}
	r.fetched = r.now()
	keys, err := r.fetch(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNoKeys, err)
	}
	r.keys = keys
	r.log.InfoContext(ctx, "jwks fetched", "url", r.url, "keys", len(keys))
	return keys.Key(ctx, kid)
}

func (r *Remote) fetch(ctx context.Context) (Keys, error) {
	req, err := http.NewRequestWithContext(context.WithoutCancel(ctx), http.MethodGet, r.url, nil)
	if err != nil {
		return nil, err
	}
	res, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s answered %s", r.url, res.Status)
	}
	return readKeys(res.Body)
}
