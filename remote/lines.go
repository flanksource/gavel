package remote

import (
	"bytes"
	"sync"
)

// LineWriter hands each complete line written to it to Emit, without its
// line ending; Flush emits a final unterminated line. Writes are serialized,
// but it holds one stream's partial line: give each stream its own writer.
type LineWriter struct {
	mu   sync.Mutex
	buf  []byte
	Emit func(line string)
}

func (w *LineWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.buf = append(w.buf, p...)
	for {
		i := bytes.IndexByte(w.buf, '\n')
		if i < 0 {
			return len(p), nil
		}
		w.Emit(string(bytes.TrimRight(w.buf[:i], "\r")))
		w.buf = w.buf[i+1:]
	}
}

// Flush emits the buffered unterminated line, if any.
func (w *LineWriter) Flush() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if len(w.buf) > 0 {
		w.Emit(string(w.buf))
		w.buf = nil
	}
}
