package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/flanksource/clicky/sse"
	"github.com/flanksource/gavel/builder/workspace"
)

func path(parts ...string) string {
	out := APIPrefix
	for _, part := range parts {
		out += "/" + url.PathEscape(part)
	}
	return out
}

func ofRepo(entity, repo string) string { return path(entity) + "?repo=" + url.QueryEscape(repo) }

func (a *api) Builder(ctx context.Context, repo string) (Builder, error) {
	var found []Builder
	if err := a.call(ctx, request{method: http.MethodGet, path: ofRepo("builder", repo)}, &found); err != nil {
		return Builder{}, err
	}
	if len(found) != 1 {
		return Builder{}, fmt.Errorf("the API described %d builders instead of its own", len(found))
	}
	return found[0], nil
}

var errAnswered = errors.New("answered")

func (a *api) CreateWorkspace(ctx context.Context, req CreateWorkspace, progress io.Writer) (Workspace, error) {
	if progress == nil {
		progress = io.Discard
	}
	answer, err := a.send(ctx, request{method: http.MethodPost, path: path("workspace"), in: req}, a.RoundTrip)
	if err != nil {
		return Workspace{}, err
	}
	defer answer.Close()
	var made Workspace
	err = sse.Read(answer, func(event sse.Event) error {
		switch event.Name {
		case EventProgress:
			_, err := io.WriteString(progress, event.Data+"\n")
			return err
		case EventQueue:
			var queue workspace.Queue
			if err := json.Unmarshal([]byte(event.Data), &queue); err != nil {
				return fmt.Errorf("decode the place in the builder's queue: %w", err)
			}
			if req.OnQueue != nil {
				req.OnQueue(queue)
			}
			return nil
		case EventWorkspace:
			if err := json.Unmarshal([]byte(event.Data), &made); err != nil {
				return fmt.Errorf("decode the new workspace: %w", err)
			}
			return errAnswered
		case EventError:
			var failure Failure
			if err := json.Unmarshal([]byte(event.Data), &failure); err != nil {
				return fmt.Errorf("decode why there is no workspace: %w", err)
			}
			return failure
		}
		return fmt.Errorf("unknown event %.80q while a workspace was prepared", event.Name)
	})
	switch {
	case errors.Is(err, errAnswered):
		return made, nil
	case err == nil:
		return Workspace{}, fmt.Errorf("%w: it stopped while it prepared the workspace", ErrUnreachable)
	}
	return Workspace{}, err
}

func (a *api) RenewWorkspace(ctx context.Context, _, id string) error {
	return a.call(ctx, request{method: http.MethodPost, path: path("workspace", id, "renew")}, nil)
}

func (a *api) ReleaseWorkspace(ctx context.Context, _, id string) error {
	return a.call(ctx, request{method: http.MethodDelete, path: path("workspace", id)}, nil)
}

func (a *api) Jobs(ctx context.Context, repo string) ([]Job, error) {
	var jobs []Job
	return jobs, a.call(ctx, request{method: http.MethodGet, path: ofRepo("job", repo)}, &jobs)
}

func (a *api) StartJob(ctx context.Context, req CreateJob) (Job, error) {
	var job Job
	req, err := req.ready()
	if err != nil {
		return job, err
	}
	return job, a.call(ctx, request{method: http.MethodPost, path: path("job"), in: req}, &job)
}

func (a *api) Shutdown(ctx context.Context, id string, last []byte) error {
	line, err := lastLine(last)
	if err != nil {
		return err
	}
	if len(line) == 0 {
		line = []byte("null")
	}
	return a.call(ctx, request{method: http.MethodPost, path: path("job", id, "shutdown"), in: json.RawMessage(line)}, nil)
}

func (a *api) Cancel(ctx context.Context, id string) error {
	return a.call(ctx, request{method: http.MethodPost, path: path("job", id, "cancel")}, nil)
}

// UI sends requests through the API. An answer of the API itself, for example 410 for a job that has ended, comes
// back like any other.
func (a *api) UI(id string, port int) http.RoundTripper {
	return roundTripper(func(r *http.Request) (*http.Response, error) {
		out := r.Clone(r.Context())
		target := "/" + strings.TrimPrefix(r.URL.EscapedPath(), "/")
		// A proxy would resolve these, and send the user's token to another route than the job's.
		if parts := strings.Split(r.URL.Path, "/"); slices.Contains(parts, "..") || slices.Contains(parts, ".") {
			return nil, errors.Join(invalid(fmt.Sprintf("a job's page cannot have the path %.200q", r.URL.Path)), closeBody(r))
		}
		parsed, err := url.Parse(a.base.String() + path("job", id, "ui", strconv.Itoa(port)) + target)
		if err != nil {
			return nil, errors.Join(err, closeBody(r))
		}
		parsed.RawQuery = r.URL.RawQuery
		out.URL, out.Host = parsed, ""
		out.Header.Del("Origin")
		move(out.Header, "Authorization", JobAuthorizationHeader)
		move(out.Header, "Cookie", JobCookieHeader)
		response, err := a.RoundTrip(out)
		if response != nil {
			response.Request = r
		}
		return response, err
	})
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func move(header http.Header, from, to string) {
	values := header.Values(from)
	header.Del(from)
	header.Del(to)
	for _, value := range values {
		header.Add(to, value)
	}
}
