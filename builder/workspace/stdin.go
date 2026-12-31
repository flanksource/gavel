package workspace

import (
	"io"
	"sync"
)

// Input is a command's input for Streams.Stdin: one line now, and maybe a last one later. Unlike with a pipe, writing
// to it never waits for the command to read.
type Input struct {
	mu   sync.Mutex
	more *sync.Cond
	// parts are what is still to be read.
	parts    [][]byte
	released func()
	closed   bool
}

// NewInput starts with a line, given without its end, or with nothing if that is empty. It keeps no copy, and calls
// released once it no longer holds any of it.
func NewInput(first []byte, released func()) *Input {
	in := &Input{parts: line(first), released: released}
	in.more = sync.NewCond(&in.mu)
	in.release()
	return in
}

func line(text []byte) [][]byte {
	if len(text) == 0 {
		return nil
	}
	return [][]byte{text, {'\n'}}
}

// release needs mu.
func (in *Input) release() {
	if len(in.parts) == 0 && in.released != nil {
		in.released()
		in.released = nil
	}
}

func (in *Input) Read(p []byte) (int, error) {
	in.mu.Lock()
	defer in.mu.Unlock()
	for len(in.parts) == 0 {
		if in.closed {
			return 0, io.EOF
		}
		in.more.Wait()
	}
	n := copy(p, in.parts[0])
	if in.parts[0] = in.parts[0][n:]; len(in.parts[0]) == 0 {
		in.parts[0] = nil
		in.parts = in.parts[1:]
	}
	in.release()
	return n, nil
}

// Finish adds the last line, if it is not empty, and ends the input. It reports false if the input had already ended.
func (in *Input) Finish(last []byte) bool {
	in.mu.Lock()
	defer in.mu.Unlock()
	if in.closed {
		return false
	}
	in.parts = append(in.parts, line(last)...)
	in.closed = true
	in.more.Broadcast()
	return true
}

// Discard ends the input of a command that has ended, and lets go of what it did not read.
func (in *Input) Discard() {
	in.mu.Lock()
	defer in.mu.Unlock()
	in.parts, in.closed = nil, true
	in.release()
	in.more.Broadcast()
}
