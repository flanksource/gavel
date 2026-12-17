package remote

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	testui "github.com/flanksource/gavel/testrunner/ui"
)

// TestsStreamPath is the test UI's server-sent event stream of snapshots.
const TestsStreamPath = "/api/tests/stream"

// sseEvent is one dispatched server-sent event: its name ("" for the default
// message event) and its data lines joined by "\n".
type sseEvent struct {
	Name string
	Data string
}

// Watch follows the remote test UI at baseURL through client, authenticating
// with token, and sends every snapshot it streams. client reaches the UI: an
// exec runner's dials through runnerapi.Runner.Dial. The snapshot
// channel closes when the stream ends; the error channel then yields one value, nil when the UI
// reported the run done, and closes.
func Watch(ctx context.Context, client *http.Client, baseURL, token string) (<-chan testui.Snapshot, <-chan error) {
	snapshots := make(chan testui.Snapshot)
	errs := make(chan error, 1)
	go func() {
		defer close(errs)
		err := watch(ctx, client, baseURL, token, snapshots)
		close(snapshots)
		errs <- err
	}()
	return snapshots, errs
}

func watch(ctx context.Context, client *http.Client, baseURL, token string, snapshots chan<- testui.Snapshot) error {
	streamURL := strings.TrimSuffix(baseURL, "/") + TestsStreamPath
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, streamURL, nil)
	if err != nil {
		return fmt.Errorf("watch %s: %w", streamURL, err)
	}
	req.Header.Set("Accept", "text/event-stream")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if client == nil {
		return fmt.Errorf("watch %s: no HTTP client", streamURL)
	}
	noRedirects := *client
	noRedirects.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := noRedirects.Do(req)
	if err != nil {
		return fmt.Errorf("watch %s: %w", streamURL, err)
	}
	defer resp.Body.Close() //nolint:errcheck
	if resp.StatusCode != http.StatusOK {
		excerpt, readErr := io.ReadAll(io.LimitReader(resp.Body, 512))
		return errors.Join(fmt.Errorf("watch %s: HTTP %d: %s", streamURL, resp.StatusCode, strings.TrimSpace(string(excerpt))), readErr)
	}
	return readSSE(resp.Body, func(event sseEvent) (bool, error) {
		return dispatchSnapshot(ctx, event, snapshots)
	})
}

// dispatchSnapshot handles one test UI stream event, reporting whether the
// stream is finished.
func dispatchSnapshot(ctx context.Context, event sseEvent, snapshots chan<- testui.Snapshot) (bool, error) {
	switch event.Name {
	case "done":
		return true, nil
	case "error":
		return true, fmt.Errorf("remote test UI stream failed: %s", event.Data)
	case "", "message":
	default:
		return true, fmt.Errorf("remote test UI stream sent unexpected event %q", event.Name)
	}
	var snapshot testui.Snapshot
	if err := json.Unmarshal([]byte(event.Data), &snapshot); err != nil {
		return true, fmt.Errorf("decode remote test UI snapshot: %w", err)
	}
	select {
	case snapshots <- snapshot:
		return false, nil
	case <-ctx.Done():
		return true, ctx.Err()
	}
}

// readSSE parses a server-sent event stream, passing each dispatched event
// to handle until handle reports the stream finished. A stream that ends
// before then is an error.
func readSSE(r io.Reader, handle func(sseEvent) (bool, error)) error {
	reader := bufio.NewReader(r)
	var event sseEvent
	var data []string
	for {
		line, err := reader.ReadString('\n')
		if err != nil && (err != io.EOF || line == "") {
			if err == io.EOF {
				return errors.New("remote test UI stream ended before the run was done")
			}
			return fmt.Errorf("read remote test UI stream: %w", err)
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			if len(data) == 0 && event.Name == "" {
				continue
			}
			event.Data = strings.Join(data, "\n")
			if finished, handleErr := handle(event); finished || handleErr != nil {
				return handleErr
			}
			event, data = sseEvent{}, nil
			continue
		}
		field, value, _ := strings.Cut(line, ":")
		value = strings.TrimPrefix(value, " ")
		switch field {
		case "event":
			event.Name = value
		case "data":
			data = append(data, value)
		}
	}
}
