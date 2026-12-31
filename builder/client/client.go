package client

import (
	"context"
	"io"
	"net/http"
)

// Client is a connection to one builder. Both transports implement it over the same broker operations.
//
// A full builder fails with workspace.ErrBusy, an expired or released workspace with workspace.ErrGone, and a
// key without the permission with workspace.ErrDenied. Losing the builder itself fails with ErrUnreachable, and a
// builder older than this package with workspace.ErrOutdated.
type Client interface {
	Builder(ctx context.Context, repo string) (Builder, error)
	// Push sends commit from the git repository in dir to ref, an unused refs/gavel/offload/ ref.
	Push(ctx context.Context, req Push) error

	CreateWorkspace(ctx context.Context, req CreateWorkspace, progress io.Writer) (Workspace, error)
	// RenewWorkspace must be called every workspace.SessionRenewal to keep the workspace and its jobs.
	RenewWorkspace(ctx context.Context, repo, id string) error
	ReleaseWorkspace(ctx context.Context, repo, id string) error

	// Jobs lists the user's jobs in a repository, over SSH only those of this connection.
	Jobs(ctx context.Context, repo string) ([]Job, error)
	StartJob(ctx context.Context, req CreateJob) (Job, error)
	// Follow calls emit with every event after a sequence number, 0 for all, until the job has ended. Over
	// HTTPS it reconnects after a lost connection for as long as ctx allows. Over SSH the job ends with the
	// connection, and Follow with ErrUnreachable.
	Follow(ctx context.Context, id string, after int64, emit func(Event) error) (Job, error)
	// Shutdown ends the command's input after a last line, a JSON object or nothing, for a command that waits to be
	// told its result was received.
	Shutdown(ctx context.Context, id string, last []byte) error
	Cancel(ctx context.Context, id string) error
	// UI reaches the web server that the job listens with on port of the builder's loopback interface.
	UI(id string, port int) http.RoundTripper

	Close() error
}

type Push struct {
	Dir, Repo, Commit, Ref string
	// Progress receives git's output.
	Progress io.Writer
}
