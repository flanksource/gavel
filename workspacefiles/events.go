package workspacefiles

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	git "github.com/flanksource/commons-db/git"
)

// FileEvent is a change to a visible file: created, changed, removed, or
// rescan, at ".", when changes were lost and any file may differ.
type FileEvent struct {
	Path string `json:"path"`
	Op   string `json:"op"`
}

const eventsKeepalive = 10 * time.Second

// events streams the changes to a repository's visible files. It says nothing
// but a comment until there is one.
func (s *Service) events(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		respond(w, nil, errors.New("streaming unsupported"))
		return
	}
	repo, err := s.Repository(r.Context(), r.URL.Query().Get("root"))
	if err != nil {
		respond(w, nil, err)
		return
	}
	entry, release, err := s.filesystems.acquire(r.Context(), repo.Root, s.options.WatchAccess)
	if err != nil {
		respond(w, nil, err)
		return
	}
	defer release()
	batches, err := entry.visible.Subscribe(r.Context())
	if err != nil {
		respond(w, nil, err)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	send := func(message string) error {
		_, err := io.WriteString(w, message)
		flusher.Flush()
		return err
	}
	// A failed write means the client is gone, and there is nobody to tell.
	if send(": connected\n\n") != nil {
		return
	}
	if err := followFiles(r.Context(), entry.ctx, batches, send); err != nil {
		_ = send(fileMessage("workspace-files-error", map[string]string{"error": err.Error()}))
	}
}

// followFiles sends each batch until the client leaves, which is no error, or
// the filesystem stops, returning why.
func followFiles(client, filesystem context.Context, batches <-chan []git.VisibleEvent, send func(string) error) error {
	keepalive := time.NewTicker(eventsKeepalive)
	defer keepalive.Stop()
	for {
		message := ": keepalive\n\n"
		select {
		case <-client.Done():
			return nil
		case <-filesystem.Done():
			return context.Cause(filesystem)
		case batch, open := <-batches:
			if client.Err() != nil {
				return nil
			}
			if !open {
				<-filesystem.Done()
				return context.Cause(filesystem)
			}
			events := make([]FileEvent, 0, len(batch))
			for _, event := range batch {
				if event.Err != nil {
					return event.Err
				}
				events = append(events, FileEvent{Path: event.Path, Op: string(event.Op)})
			}
			message = fileMessage("workspace-files", map[string]any{"events": events})
		case <-keepalive.C:
		}
		if send(message) != nil {
			return nil
		}
	}
}

func fileMessage(event string, value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		panic(fmt.Sprintf("marshal %s event: %v", event, err)) // only strings are ever sent
	}
	return fmt.Sprintf("event: %s\ndata: %s\n\n", event, data)
}
