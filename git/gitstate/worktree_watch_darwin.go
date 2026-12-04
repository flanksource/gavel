//go:build darwin && cgo

package gitstate

import (
	"fmt"
	"path/filepath"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/fsnotify/fsevents"
	"golang.org/x/sys/unix"
)

const (
	worktreeEventsAvailable = true
	// worktreeEventLatency is how long FSEvents gathers the changes after the
	// first of a burst. The tracker only needs to know which worktree changed,
	// and scans it no sooner than the next cadence tick anyway.
	worktreeEventLatency = 500 * time.Millisecond
	// maxStreamPaths is the most paths one stream is given: the fsevents
	// binding's README reports "an internal macOS limitation of 4096 watched
	// paths".
	maxStreamPaths = 4096
	// streamBuffer keeps the FSEvents callback from waiting on the tracker's
	// lock: a callback that blocks makes the service drop events.
	streamBuffer = 64
)

// startWorktreeStream watches roots recursively, delivering each batch of
// changes until the returned func is called; that func first has the service
// hand over the changes it is still gathering, and returns once every batch
// has been delivered. Events are per directory: which file changed in it does
// not matter here.
func startWorktreeStream(roots []string, deliver func([]fileEvent)) (func(), error) {
	if len(roots) > maxStreamPaths {
		return nil, fmt.Errorf("%d worktrees exceed the %d paths one file-event stream watches", len(roots), maxStreamPaths)
	}
	stream := &fsevents.EventStream{
		Paths:   roots,
		Latency: worktreeEventLatency,
		// No WatchRoot: it holds a descriptor on every ancestor of every path.
		// A moved worktree is found by movedRoots instead.
		Flags:  fsevents.NoDefer,
		Events: make(chan []fsevents.Event, streamBuffer),
	}
	if err := stream.Start(); err != nil {
		return nil, fmt.Errorf("start the worktree file-event stream: %w", err)
	}
	stopping, delivered := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(delivered)
		for {
			select {
			case batch := <-stream.Events:
				deliver(fileEventsOf(batch))
			case <-stopping:
				// Whatever the stream sent before it stopped is still owed.
				for {
					select {
					case batch := <-stream.Events:
						deliver(fileEventsOf(batch))
					default:
						return
					}
				}
			}
		}
	}()
	return func() {
		// The callback sends on stream.Events, so the goroutine above must keep
		// receiving while the stream flushes and stops.
		stream.Flush(true)
		stream.Stop()
		close(stopping)
		<-delivered
	}, nil
}

func fileEventsOf(batch []fsevents.Event) []fileEvent {
	const lost = fsevents.MustScanSubDirs | fsevents.KernelDropped | fsevents.UserDropped | fsevents.Mount | fsevents.Unmount
	events := make([]fileEvent, 0, len(batch))
	for _, event := range batch {
		if event.Flags&fsevents.HistoryDone != 0 {
			continue
		}
		if event.Flags&lost != 0 {
			// The service reports a loss once for every watched path.
			logger.Debugf("git state: file events lost under %s (flags %#x)", event.Path, uint32(event.Flags))
		}
		events = append(events, fileEvent{
			path:   filepath.Join(string(filepath.Separator), event.Path),
			rescan: event.Flags&lost != 0,
		})
	}
	return events
}

// localVolume reports whether path is on a volume of this machine. FSEvents
// does not report what another machine changes on a network share.
func localVolume(path string) (bool, error) {
	var stat unix.Statfs_t
	if err := unix.Statfs(path, &stat); err != nil {
		return false, fmt.Errorf("stat the volume of %s: %w", path, err)
	}
	return stat.Flags&unix.MNT_LOCAL != 0, nil
}
