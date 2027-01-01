package ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/commons/logger"
)

const (
	agentStreamKeepAlive = 15 * time.Second
	// agentStreamWriteTimeout ends a turn whose client stopped reading but keeps its connection.
	agentStreamWriteTimeout = 30 * time.Second
)

// agentEvent is one event of a turn, as the API streams it.
type agentEvent struct {
	Kind             api.EventKind  `json:"kind"`
	Text             string         `json:"text,omitempty"`
	Tool             string         `json:"tool,omitempty"`
	Input            map[string]any `json:"input,omitempty"`
	ToolCallID       string         `json:"toolCallId,omitempty"`
	ParentToolCallID string         `json:"parentToolCallId,omitempty"`
	Success          bool           `json:"success,omitempty"`
	Error            string         `json:"error,omitempty"`
	Reason           string         `json:"reason,omitempty"`
	SessionID        string         `json:"sessionId,omitempty"`
	Model            string         `json:"model,omitempty"`
	Usage            *api.Usage     `json:"usage,omitempty"`
	CostUSD          float64        `json:"costUsd,omitempty"`
}

// agentStream sends a turn's events as server-sent events. The agent's terminal event waits for
// finish, once the run's transcripts are kept, so a client that resumes the session at once can.
type agentStream struct {
	w        http.ResponseWriter
	toolName func(string) string

	mu       sync.Mutex
	session  string
	terminal *agentEvent
	finished bool
	failed   chan struct{}
}

// open answers the request with the stream.
func (s *agentStream) open() {
	s.mu.Lock()
	defer s.mu.Unlock()
	header := s.w.Header()
	header.Set("Content-Type", "text/event-stream")
	header.Set("Cache-Control", "no-cache, no-store")
	header.Set("X-Accel-Buffering", "no")
	s.w.WriteHeader(http.StatusOK)
	s.write(agentEvent{Kind: api.EventSystem, Text: "Starting a sandbox"})
}

func (s *agentStream) progress(text string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.write(agentEvent{Kind: api.EventSystem, Text: text})
}

// observe relays one event of the run.
func (s *agentStream) observe(event api.Event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fresh := event.SessionID != "" && event.SessionID != s.session
	if fresh {
		s.session = event.SessionID
	}
	if event.Kind == api.EventSystem {
		if fresh || event.Text != "" {
			s.write(agentEvent{Kind: api.EventSystem, Text: event.Text, SessionID: event.SessionID, Model: event.Model})
		}
		return
	}
	out := agentEvent{Kind: event.Kind, Text: event.Text, Input: event.Input, ToolCallID: event.ToolCallID, ParentToolCallID: event.ParentToolCallID,
		Success: event.Success, Error: event.Error, Reason: event.Reason, SessionID: event.SessionID, Model: event.Model, Usage: event.Usage, CostUSD: event.CostUSD}
	switch event.Kind {
	case api.EventResult, api.EventError, api.EventInterrupted:
		// Its tool and input only say again what the event does.
		out.Input = nil
		s.terminal = &out
	case api.EventText, api.EventThinking, api.EventToolUse, api.EventToolResult:
		if event.Tool != "" {
			out.Tool = s.toolName(event.Tool)
		}
	default:
		return
	}
	if fresh {
		s.write(agentEvent{Kind: api.EventSystem, SessionID: s.session, Model: event.Model})
	}
	if s.terminal != &out {
		s.write(out)
	}
}

// A result is provisional until the runner finishes settlement and cleanup.
func (s *agentStream) finish(failure string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.finished {
		return
	}
	last := s.terminal
	if last == nil {
		if failure == "" {
			failure = "The agent finished without an answer. Try again."
		}
		last = &agentEvent{Kind: api.EventError, Error: failure}
	} else if failure != "" && last.Kind == api.EventResult && last.Success {
		last.Kind, last.Success, last.Error = api.EventError, false, failure
	}
	last.SessionID = s.session
	s.write(*last)
	s.finished = true
}

func (s *agentStream) keepAlive() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.finished {
		s.send([]byte(": keep-alive\n\n"))
	}
}

func (s *agentStream) write(event agentEvent) {
	if s.finished {
		return
	}
	data, err := json.Marshal(event)
	if err != nil {
		// Only the numbers of a terminal event can fail to encode, so the stream still ends.
		logger.Errorf("encode a %s event of an agent session: %v", event.Kind, err)
		data = []byte(`{"kind":"error","error":"The agent's answer could not be read."}`)
	}
	s.send([]byte("data: " + string(data) + "\n\n"))
}

// The handler stops the run outside the stream lock, even if the request stays live.
func (s *agentStream) send(data []byte) {
	select {
	case <-s.failed:
		return
	default:
	}
	if err := s.writeAndFlush(data); err != nil {
		close(s.failed)
		logger.Debugf("agent session stream: %v", err)
	}
}

func (s *agentStream) writeAndFlush(data []byte) error {
	controller := http.NewResponseController(s.w)
	if err := controller.SetWriteDeadline(time.Now().Add(agentStreamWriteTimeout)); err != nil && !errors.Is(err, http.ErrNotSupported) {
		return err
	}
	if _, err := s.w.Write(data); err != nil {
		return err
	}
	// TimingMiddleware implements Flush without forwarding FlushError.
	writer := s.w
	for {
		if _, ok := writer.(interface{ FlushError() error }); ok {
			break
		}
		wrapped, ok := writer.(interface{ Unwrap() http.ResponseWriter })
		if !ok {
			break
		}
		writer = wrapped.Unwrap()
	}
	if err := http.NewResponseController(writer).Flush(); err != nil {
		return fmt.Errorf("flush: %w", err)
	}
	return nil
}
