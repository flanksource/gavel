package fixtures

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/flanksource/clicky/task"
)

// MaxExecutionOutput bounds the live log shown for a running fixture.
const MaxExecutionOutput = 64 << 10

const outputPublishInterval = 250 * time.Millisecond

// The subprocess writers only take liveMu. Snapshot construction and observers
// must run after releasing it so they cannot delay draining the pipes.
type outputStream struct {
	tracker       *executionTracker
	ctx           context.Context
	fixture       *FixtureNode
	initialDetail atomic.Bool
	tail          string
	cut           bool
	streams       *LiveStreams
	closed        bool
	pending       liveUpdate
}

type liveUpdate struct {
	output      bool
	metadata    map[string]any
	done        int
	total       int
	hasProgress bool
	pids        []int
	task        *task.Task
	description *string
	remote      *remoteUpdate
}

func (t *executionTracker) OutputWriter(ctx context.Context, fixture *FixtureNode) io.Writer {
	if t == nil || t.sink == nil {
		return io.Discard
	}
	return t.liveStream(ctx, fixture)
}

func (t *executionTracker) liveStream(ctx context.Context, fixture *FixtureNode) *outputStream {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.liveMu.Lock()
	defer t.liveMu.Unlock()
	if stream := t.liveStreams[fixture]; stream != nil {
		return stream
	}
	node := t.fixture[fixture]
	stream := &outputStream{tracker: t, ctx: context.WithoutCancel(ctx), fixture: fixture, closed: t.liveClosed || node == nil || node.FinishedAt != nil}
	if !stream.closed {
		t.liveStreams[fixture] = stream
	}
	return stream
}

func (s *outputStream) Write(p []byte) (int, error) {
	s.writeStream(false, p)
	return len(p), nil
}

func (s *outputStream) writeStream(stderr bool, p []byte) {
	if len(p) != 0 && s.tracker.sink != nil {
		s.record(func(update *liveUpdate) {
			if stderr {
				if s.streams == nil {
					s.streams = &LiveStreams{Stdout: s.tail, StdoutTruncated: s.cut}
				}
				s.streams.Stderr, s.streams.StderrTruncated = appendOutputTail(s.streams.Stderr, s.streams.StderrTruncated, p)
			} else if s.streams != nil {
				s.streams.Stdout, s.streams.StdoutTruncated = appendOutputTail(s.streams.Stdout, s.streams.StdoutTruncated, p)
			}
			s.tail, s.cut = appendOutputTail(s.tail, s.cut, p)
			update.output = true
		})
	}
}

func appendOutputTail(tail string, truncated bool, chunk []byte) (string, bool) {
	if len(chunk) >= MaxExecutionOutput {
		truncated = truncated || len(tail)+len(chunk) > MaxExecutionOutput
		tail = ""
		chunk = chunk[len(chunk)-MaxExecutionOutput:]
	}
	output := tail + string(chunk)
	cut := max(0, len(output)-MaxExecutionOutput)
	if cut > 0 || truncated {
		for cut < len(output) && !utf8.RuneStart(output[cut]) {
			cut++
		}
	}
	if cut > 0 {
		return strings.Clone(output[cut:]), true
	}
	return output, truncated
}

func (s *outputStream) setMetadata(key string, value any) {
	if s.tracker.sink != nil {
		s.record(func(update *liveUpdate) {
			if update.metadata == nil {
				update.metadata = make(map[string]any)
			}
			update.metadata[key] = value
		})
	}
}

// A kind can describe its work before it starts. Only explicit SetDetail calls
// use this, never workflow commands parsed from the process's output.
func (s *outputStream) publishInitialDetail() {
	t := s.tracker
	if t.sink != nil && !s.initialDetail.Swap(true) {
		t.publishMu.Lock()
		defer t.publishMu.Unlock()
		t.publishLiveLocked(s.ctx)
	}
}

func (s *outputStream) setProgress(done, total int, owner *task.Task) {
	s.record(func(update *liveUpdate) {
		update.done, update.total, update.hasProgress = done, total, true
		if owner != nil {
			update.task = owner
		}
	})
}

func (s *outputStream) record(change func(*liveUpdate)) {
	t := s.tracker
	t.liveMu.Lock()
	defer t.liveMu.Unlock()
	if s.closed || t.liveClosed {
		return
	}
	change(&s.pending)
	t.livePending[s] = struct{}{}
	if t.liveTimer == nil && (t.sink != nil || s.pending.task != nil) {
		t.liveTimer = time.AfterFunc(outputPublishInterval, func() { t.flushLive(s.ctx) })
	}
}

func (t *executionTracker) mergeLiveLocked(consume bool) []liveUpdate {
	t.liveMu.Lock()
	defer t.liveMu.Unlock()
	var tasks []liveUpdate
	for stream := range t.livePending {
		update := stream.pending
		if node := t.fixture[stream.fixture]; node != nil && node.FinishedAt == nil {
			if update.output {
				node.Output, node.OutputTruncated = stream.tail, stream.cut
				if stream.streams != nil {
					streams := *stream.streams
					node.Streams = &streams
				}
			}
			if len(update.metadata) > 0 {
				if node.Metadata == nil {
					node.Metadata = make(map[string]any)
				}
				maps.Copy(node.Metadata, update.metadata)
			}
			if update.hasProgress {
				node.Done, node.Total = update.done, update.total
			}
			if update.remote != nil {
				update.remote.apply(node)
			}
			for _, pid := range update.pids {
				if !slices.Contains(node.PIDs, pid) {
					node.PIDs = append(node.PIDs, pid)
				}
			}
			if consume && update.task != nil {
				tasks = append(tasks, update)
			}
		}
		if consume {
			stream.pending = liveUpdate{}
		}
	}
	if consume {
		clear(t.livePending)
	}
	return tasks
}

func (t *executionTracker) closeFinishedOutput() {
	t.liveMu.Lock()
	defer t.liveMu.Unlock()
	for key, stream := range t.liveStreams {
		if t.fixture[key].FinishedAt != nil {
			stream.closed = true
			stream.tail, stream.pending = "", liveUpdate{}
			stream.streams = nil
			delete(t.livePending, stream)
			delete(t.liveStreams, key)
		}
	}
}

func (t *executionTracker) flushLive(ctx context.Context) {
	t.publishMu.Lock()
	defer t.publishMu.Unlock()
	t.liveMu.Lock()
	t.liveTimer = nil
	t.liveMu.Unlock()
	t.publishLiveLocked(ctx)
}

func (t *executionTracker) publishLiveLocked(ctx context.Context) {
	t.liveMu.Lock()
	pending := !t.liveClosed && len(t.livePending) > 0
	t.liveMu.Unlock()
	if pending {
		if err := t.publishLocked(ctx, nil); err != nil && t.liveErr == nil {
			t.liveErr = fmt.Errorf("publish live fixture progress: %w", err)
		}
	}
}

func (t *executionTracker) closeLive(ctx context.Context) error {
	t.publishMu.Lock()
	defer t.publishMu.Unlock()
	t.liveMu.Lock()
	t.liveClosed = true
	if t.liveTimer != nil {
		t.liveTimer.Stop()
		t.liveTimer = nil
	}
	pending := len(t.livePending) > 0
	t.liveMu.Unlock()
	if pending {
		if err := t.publishLocked(context.WithoutCancel(ctx), nil); err != nil {
			t.liveErr = errors.Join(t.liveErr, err)
		}
	}
	t.liveMu.Lock()
	for _, stream := range t.liveStreams {
		stream.tail, stream.pending = "", liveUpdate{}
		stream.streams = nil
	}
	clear(t.liveStreams)
	t.liveMu.Unlock()
	return t.liveErr
}
