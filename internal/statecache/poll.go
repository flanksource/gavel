package statecache

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"time"

	"github.com/flanksource/clicky/cache"
	"github.com/flanksource/clicky/cache/swr"
	"github.com/flanksource/commons/logger"
)

type ScopePoll struct {
	Domain    Domain
	Group     string
	Interval  time.Duration
	Overlap   time.Duration
	FullEvery time.Duration
	Poll      func(context.Context, time.Time) error
}

type checkpoint struct {
	Last     time.Time `json:"last"`
	LastFull time.Time `json:"lastFull"`
}

// PollScope runs a configured source scope until its server context closes.
func PollScope(ctx context.Context, options ScopePoll) {
	ticker := time.NewTicker(options.Interval)
	defer ticker.Stop()
	for {
		if err := pollSource(ctx, options); err != nil && ctx.Err() == nil {
			logger.Warnf("%s state cache scope refresh: %v", options.Domain, err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func pollSource(ctx context.Context, options ScopePoll) error {
	svc, err := current()
	if err != nil || svc == nil {
		return err
	}
	scope, err := svc.scope(ctx, options.Domain, options.Group)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 50*time.Second)
	defer cancel()
	lease, token := scope.ControlKey("lease"), []byte(rand.Text())
	guard := cache.Guard{Key: lease, Value: token}
	acquired, err := svc.shared.Apply(ctx, cache.ConditionalBatch{Guards: []cache.Guard{{Key: lease}},
		Writes: []cache.Write{{Key: lease, Value: token, TTL: time.Minute}}})
	if err != nil || !acquired {
		return err
	}
	defer releaseLease(ctx, svc.shared, guard)
	return applyScopePoll(ctx, svc, scope, options, guard)
}

func applyScopePoll(ctx context.Context, svc *service, scope swr.Scope, options ScopePoll, lease cache.Guard) error {
	key := scope.ControlKey("checkpoint")
	raw, err := svc.shared.Get(ctx, key)
	if err != nil && !errors.Is(err, cache.ErrKeyNotFound) {
		return err
	}
	var prior checkpoint
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &prior); err != nil {
			return err
		}
	}
	now := time.Now().UTC()
	if !prior.Last.IsZero() && now.Sub(prior.Last) < options.Interval {
		return nil
	}
	since := time.Time{}
	if !prior.Last.IsZero() && now.Sub(prior.LastFull) < options.FullEvery {
		since = prior.Last.Add(-options.Overlap)
	}
	if err := options.Poll(ctx, since); err != nil {
		return err
	}
	prior.Last = now
	if since.IsZero() {
		prior.LastFull = now
	}
	encoded, err := json.Marshal(prior)
	if err != nil {
		return err
	}
	applied, err := svc.shared.Apply(ctx, cache.ConditionalBatch{Guards: []cache.Guard{lease, {Key: key, Value: raw}},
		Writes: []cache.Write{{Key: key, Value: encoded, TTL: 72 * time.Hour}}})
	if err == nil && !applied {
		return swr.ErrSuperseded
	}
	return err
}

func releaseLease(ctx context.Context, store cache.ConditionalStore, guard cache.Guard) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), readBudget)
	defer cancel()
	_, _ = store.Apply(ctx, cache.ConditionalBatch{Guards: []cache.Guard{guard}, Writes: []cache.Write{{Key: guard.Key, Delete: true}}})
}
