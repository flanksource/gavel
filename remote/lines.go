package remote

import (
	"bytes"
	"sync"
)

// LineWriter emits lines delimited by LF, CRLF, or a progress update's CR.
// Flush emits a final unterminated line. Writes are serialized.
type LineWriter struct {
	mu      sync.Mutex
	buf     []byte
	afterCR bool
	Emit    func(line string)
}

func (w *LineWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.buf = append(w.buf, p...)
	for {
		if w.afterCR && len(w.buf) > 0 {
			if w.buf[0] == '\n' {
				w.buf = w.buf[1:]
			}
			w.afterCR = false
		}
		i := bytes.IndexAny(w.buf, "\r\n")
		if i < 0 {
			return len(p), nil
		}
		w.Emit(string(w.buf[:i]))
		w.afterCR = w.buf[i] == '\r'
		w.buf = w.buf[i+1:]
	}
}

// Flush emits the buffered unterminated line, if any.
func (w *LineWriter) Flush() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.afterCR = false
	if len(w.buf) > 0 {
		w.Emit(string(w.buf))
		w.buf = nil
	}
}
