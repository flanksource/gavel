package testui

import (
	"encoding/json"
	"sync"

	"github.com/flanksource/gavel/testrunner/parsers"
)

type snapshotEncodingCache struct {
	mu       sync.Mutex
	payloads map[detailsMode]encodedPayload
	// details are the splits of the last snapshot that deferred its details.
	details map[*byte]deferredDetail
}

type encodedPayload struct {
	revision uint64
	tasks    string
	payload  string
	running  bool
}

// pageSnapshot is what the page of a run gets, and nobody else.
type pageSnapshot struct {
	Snapshot
	// RemoteTraces is where a runner's dashboard shows what a RemoteWork, by its ID, does.
	RemoteTraces map[string]string `json:"remote_traces,omitempty"`
}

func (s *Server) encodedSnapshot(mode detailsMode) (string, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tasks, tasksRunning := s.liveTaskTestsLocked()
	key, err := json.Marshal(struct {
		Tests   []parsers.Test
		Running bool
	}{tasks, tasksRunning})
	if err != nil {
		return "", false, err
	}
	s.encoding.mu.Lock()
	defer s.encoding.mu.Unlock()
	revision := s.revision.Load()
	if held := s.encoding.payloads[mode]; held.payload != "" && held.revision == revision && held.tasks == string(key) {
		return held.payload, held.running, nil
	}
	snapshot := s.snapshotWithTasks(tasks, tasksRunning)
	details := s.encoding.details
	if mode == detailsDeferred {
		splitter := detailSplitter{previous: details, splits: map[*byte]deferredDetail{}}
		if snapshot.Tests, err = splitter.tests(snapshot.Tests); err != nil {
			return "", false, err
		}
		details = splitter.splits
	}
	page := pageSnapshot{Snapshot: snapshot}
	if !s.readOnly {
		page.RemoteTraces = s.remoteTraces
	}
	payload, err := json.Marshal(page)
	if err != nil {
		return "", false, err
	}
	if s.encoding.payloads == nil {
		s.encoding.payloads = map[detailsMode]encodedPayload{}
	}
	s.encoding.payloads[mode] = encodedPayload{revision: revision, tasks: string(key), payload: string(payload), running: snapshot.Status.Running}
	s.encoding.details = details
	return string(payload), snapshot.Status.Running, nil
}
