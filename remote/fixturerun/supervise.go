package fixturerun

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
)

// runLog is the run's combined output: every write goes to the log file, and
// the first line that announces the UI's port is reported to onPort.
type runLog struct {
	file    io.Writer
	pending []byte
	onPort  func(int)
	found   bool
}

func (l *runLog) Write(p []byte) (int, error) {
	n, err := l.file.Write(p)
	if err != nil || l.found {
		return n, err
	}
	l.pending = append(l.pending, p...)
	for {
		i := bytes.IndexByte(l.pending, '\n')
		if i < 0 {
			return n, nil
		}
		line := string(l.pending[:i])
		l.pending = l.pending[i+1:]
		if port, ok := ParseUIPort(line); ok {
			l.found, l.pending = true, nil
			l.onPort(port)
			return n, nil
		}
	}
}

// recordFile is a run record its supervisor updates as the run progresses.
type recordFile struct {
	mu     sync.Mutex
	dir    string
	record Record
	err    error
}

// update changes the record and writes it; the first failure is kept for
// the supervisor to report.
func (f *recordFile) update(change func(*Record)) {
	f.mu.Lock()
	defer f.mu.Unlock()
	change(&f.record)
	if err := WriteRecord(f.dir, f.record); err != nil && f.err == nil {
		f.err = err
	}
}

func (f *recordFile) failure() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.err
}

// LogTail is the last n lines of the log at path, for an error that says why
// a run never served its UI.
func LogTail(path string, n int) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Sprintf("(log %s unreadable: %v)", path, err)
	}
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}
