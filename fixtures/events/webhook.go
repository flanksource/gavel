package events

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/flanksource/commons-db/webhookauth"
	"github.com/flanksource/commons/logger"

	"github.com/flanksource/gavel/fixtures"
)

type webhookConfig struct {
	// Path is where senders post to, below /webhooks/; the source's id without it.
	Path           string            `json:"path,omitempty"`
	Authentication *webhookauth.Auth `json:"authentication,omitempty"`
}

type webhook struct {
	path     string
	verifier *webhookauth.Verifier
}

var (
	webhookPath = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9._-]*(/[A-Za-z0-9_-][A-Za-z0-9._-]*)*$`)
	// credentialName matches the headers and query parameters that prove who a
	// sender is, which are not kept.
	credentialName = regexp.MustCompile(`(?i)authorization|cookie|signature|token|secret|password|api-?_?key`)
)

func openWebhook(ctx context.Context, source fixtures.EventSource, host Host) (Source, error) {
	config := webhookConfig{Path: source.ID}
	if err := decodeConfig(source, &config); err != nil {
		return nil, err
	}
	if !webhookPath.MatchString(config.Path) {
		return nil, fmt.Errorf("path %q must be segments of letters, digits, . _ and -", config.Path)
	}
	hook := &webhook{path: config.Path}
	if config.Authentication == nil {
		if !host.Loopback {
			return nil, errors.New("it has no authentication, and other machines can reach this server: add authentication, or listen on this machine only with --addr localhost")
		}
		return hook, nil
	}
	verifier, err := webhookauth.New(*config.Authentication, webhookauth.Options{Resolve: host.secret(context.WithoutCancel(ctx))})
	if err != nil {
		return nil, err
	}
	hook.verifier = verifier
	return hook, nil
}

// Subscribe has nothing to do: the server calls the handler.
func (*webhook) Subscribe(ctx context.Context, _ string, _ Emit) error {
	<-ctx.Done()
	return ctx.Err()
}

// handler answers a sender once its event is stored.
func (h *webhook) handler(receive func(context.Context, Message) (Outcome, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			answer(w, http.StatusMethodNotAllowed, map[string]string{"error": "send a POST"})
			return
		}
		body, status, err := h.read(w, r)
		if err != nil {
			logger.Warnf("webhook %s: %v", h.path, err)
			answer(w, status, map[string]string{"error": http.StatusText(status)})
			return
		}
		message := Message{Time: time.Now(), Headers: map[string]string{}, Params: map[string]string{}, Content: string(body)}
		keep(message.Headers, r.Header)
		keep(message.Params, r.URL.Query())
		outcome, err := receive(r.Context(), message)
		switch {
		case errors.Is(err, ErrFull):
			w.Header().Set("Retry-After", "10")
			answer(w, http.StatusServiceUnavailable, map[string]string{"error": err.Error()})
		case errors.Is(err, errRejected):
			logger.Warnf("webhook %s: %v", h.path, err)
			answer(w, http.StatusUnprocessableEntity, map[string]string{"error": "the fixture's key, if or groupBy cannot read this event"})
		case err != nil:
			logger.Errorf("webhook %s: %v", h.path, err)
			answer(w, http.StatusInternalServerError, map[string]string{"error": "the event was not stored"})
		default:
			answer(w, http.StatusAccepted, map[string]string{"status": string(outcome)})
		}
	})
}

func (h *webhook) read(w http.ResponseWriter, r *http.Request) ([]byte, int, error) {
	var body []byte
	var err error
	if h.verifier != nil {
		body, err = h.verifier.Verify(w, r)
	} else if origin := r.Header.Get("Origin"); origin != "" {
		// Any page open in a browser on this machine could send one.
		return nil, http.StatusForbidden, fmt.Errorf("refused a page of %s: a webhook without authentication takes no requests from browsers", origin)
	} else {
		body, err = io.ReadAll(http.MaxBytesReader(w, r.Body, webhookauth.DefaultMaxBytes))
	}
	if err != nil {
		return nil, webhookauth.StatusOf(err), err
	}
	if !utf8.Valid(body) {
		return nil, http.StatusUnsupportedMediaType, errors.New("its body is not UTF-8 text")
	}
	return body, http.StatusOK, nil
}

func keep(into map[string]string, given map[string][]string) {
	for name, values := range given {
		if !credentialName.MatchString(name) {
			into[name] = strings.Join(values, ", ")
		}
	}
}

func answer(w http.ResponseWriter, status int, body map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
