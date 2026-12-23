// Keeps how many of an agent run's messages serve has handled, which the serve that takes the run
// over replays its calls up to.
package sandbox

import (
	"context"
	"sync"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// relayedFlushInterval is how often a run's count is written while it runs. A serve that stops
// without detaching loses at most this much of the count, which only widens what the next serve
// replays.
const relayedFlushInterval = 2 * time.Second

// relayedMessages is one run's count of handled messages, written at most every interval and
// whenever flushed.
type relayedMessages struct {
	db      *gorm.DB
	run     uuid.UUID
	every   time.Duration
	mu      sync.Mutex
	n       int
	written int
	at      time.Time
}

// handled records message n as handled, writing the count when it was last written over an
// interval ago.
func (r *relayedMessages) handled(n int) {
	r.mu.Lock()
	if n > r.n {
		r.n = n
	}
	due := time.Since(r.at) >= r.every
	r.mu.Unlock()
	if due {
		r.flush(context.Background())
	}
}

// flush writes the count, unless it is what was last written.
func (r *relayedMessages) flush(ctx context.Context) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.n == r.written {
		return
	}
	r.at = time.Now()
	if err := r.db.WithContext(ctx).Exec(`UPDATE sandbox_runs SET relayed_messages = GREATEST(relayed_messages, ?) WHERE id = ?`, r.n, r.run).Error; err != nil {
		logger.Warnf("record how many messages of sandbox run %s serve handled: %v", r.run, err)
		return
	}
	r.written = r.n
}
