package runner

import (
	"context"

	"github.com/flanksource/gavel/remote/runnerapi"
)

// UIForward serves a port on a runner's loopback, such as a detached fixture
// run's UI, on a local 127.0.0.1 port, one runner Dial per connection.
type UIForward struct{ relay *uiRelay }

// ForwardUI starts forwarding port on r until Close or ctx ends. Closing it
// ends only the forward, never what serves the port on the runner.
func ForwardUI(ctx context.Context, r runnerapi.Runner, port int) (*UIForward, error) {
	relay, err := startUIRelay(ctx, r, port)
	if err != nil {
		return nil, err
	}
	return &UIForward{relay: relay}, nil
}

// URL is the forward's local base URL.
func (f *UIForward) URL() string { return f.relay.URL() }

// Close stops the forward and its relayed connections.
func (f *UIForward) Close() error { return f.relay.Close() }
