package events

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/flanksource/clicky/sse"
	"golang.org/x/sync/errgroup"
)

const (
	webhooksMount = "/webhooks/"
	apiMount      = "/api/events"
)

// Server is the listeners of a UI's fixture files.
type Server struct {
	listeners []*Listener
	webhooks  map[string]http.Handler
	updated   sse.Notifier
}

// Add opens a listener, which Serve then runs.
func (s *Server) Add(ctx context.Context, options Options) error {
	options.Changed = s.updated.Notify
	listener, err := Open(ctx, options)
	if err != nil {
		return fmt.Errorf("%s: %w", options.File, err)
	}
	s.listeners = append(s.listeners, listener)
	if s.webhooks == nil {
		s.webhooks = map[string]http.Handler{}
	}
	for path, handler := range listener.Webhooks() {
		if _, taken := s.webhooks[path]; taken {
			return fmt.Errorf("%s: another source already receives %s%s", options.File, webhooksMount, path)
		}
		s.webhooks[path] = handler
	}
	return nil
}

// Serve runs every listener until ctx ends, or one fails.
func (s *Server) Serve(ctx context.Context) error {
	group, ctx := errgroup.WithContext(ctx)
	for _, listener := range s.listeners {
		group.Go(func() error {
			if err := listener.Serve(ctx); err != nil {
				return fmt.Errorf("events of %s: %w", listener.options.File, err)
			}
			return nil
		})
	}
	return group.Wait()
}

// Close releases every listener's store. Serve must have returned.
func (s *Server) Close() error {
	var errs []error
	for _, listener := range s.listeners {
		errs = append(errs, listener.Close())
	}
	return errors.Join(errs...)
}

// Webhooks are the paths senders post to.
func (s *Server) Webhooks() []string {
	var paths []string
	for _, listener := range s.listeners {
		for _, source := range listener.Status().Sources {
			if source.Path != "" {
				paths = append(paths, source.Path)
			}
		}
	}
	return paths
}

// Handler serves the webhooks, whose senders their sources authenticate, the
// events API behind protect, and everything else through next.
func (s *Server) Handler(protect func(http.Handler) http.Handler, next http.Handler) http.Handler {
	api := protect(http.HandlerFunc(s.serveAPI))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if path, ok := strings.CutPrefix(r.URL.Path, webhooksMount); ok {
			if hook, ok := s.webhooks[path]; ok {
				hook.ServeHTTP(w, r)
				return
			}
			answer(w, http.StatusNotFound, map[string]string{"error": "no such webhook"})
			return
		}
		if r.URL.Path == apiMount || strings.HasPrefix(r.URL.Path, apiMount+"/") {
			api.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Statuses are the listeners' own, as GET /api/events answers.
type Statuses struct {
	Files []Status `json:"files"`
}

func (s *Server) statuses() Statuses {
	statuses := Statuses{Files: []Status{}}
	for _, listener := range s.listeners {
		statuses.Files = append(statuses.Files, listener.Status())
	}
	return statuses
}

func (s *Server) serveAPI(w http.ResponseWriter, r *http.Request) {
	action := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, apiMount), "/")
	switch {
	case r.Method == http.MethodGet && action == "":
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(s.statuses())
	case r.Method == http.MethodGet && action == "stream":
		wake, stop := s.updated.Subscribe()
		defer stop()
		_ = sse.ServeSnapshot(w, r, sse.SnapshotOptions{Wake: wake, Interval: 15 * time.Second,
			Load: func(context.Context) (any, error) { return s.statuses(), nil }})
	case r.Method == http.MethodPost:
		s.act(w, r, action)
	default:
		answer(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}

type actionRequest struct {
	File string `json:"file"`
	// Batch is the one to replay.
	Batch string `json:"batch,omitempty"`
	// Source and Event are a test event and who receives it.
	Source string          `json:"source,omitempty"`
	Event  json.RawMessage `json:"event,omitempty"`
	// Headers are the test event's, which a webhook source's CEL may read.
	Headers map[string]string `json:"headers,omitempty"`
}

func (s *Server) act(w http.ResponseWriter, r *http.Request, action string) {
	// A page of another site can send a form, but no JSON without being asked for.
	if media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); media != "application/json" {
		answer(w, http.StatusUnsupportedMediaType, map[string]string{"error": "send application/json"})
		return
	}
	var request actionRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&request); err != nil {
		answer(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	outcome, err := s.perform(r.Context(), action, request)
	switch {
	case errors.Is(err, ErrUnknown):
		answer(w, http.StatusNotFound, map[string]string{"error": err.Error()})
	case errors.Is(err, ErrFull):
		answer(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
	case err != nil:
		answer(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
	default:
		answer(w, http.StatusAccepted, map[string]string{"status": outcome})
	}
}

func (s *Server) perform(ctx context.Context, action string, request actionRequest) (string, error) {
	var listener *Listener
	for _, known := range s.listeners {
		if known.options.File == request.File {
			listener = known
		}
	}
	if listener == nil {
		return "", fmt.Errorf("fixture %s: %w", request.File, ErrUnknown)
	}
	switch action {
	case "pause", "resume":
		listener.Pause(action == "pause")
		return action + "d", nil
	case "replay":
		return "queued", listener.Replay(ctx, request.Batch)
	case "send":
		if len(request.Event) == 0 {
			return "", errors.New("event is required")
		}
		headers := map[string]string{}
		for name, value := range request.Headers {
			headers[http.CanonicalHeaderKey(name)] = value
		}
		outcome, err := listener.Send(ctx, request.Source, Message{Headers: headers, Content: string(request.Event)})
		return string(outcome), err
	}
	return "", fmt.Errorf("action %s: %w", action, ErrUnknown)
}
