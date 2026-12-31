package serve

import (
	"context"
	"fmt"
	"sync"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/builder/client"
	"github.com/flanksource/gavel/builder/workspace"
	"github.com/gliderlabs/ssh"
)

const ProxySocketEnv = "GAVEL_PROXY_SOCKET"

type runnerProxy struct {
	socket string
	jobs   sync.Map
}

// call runs req on the broker. An error never comes with the exit code 0.
func (p *runnerProxy) call(ctx context.Context, req workspace.Request, streams workspace.Streams) (int, error) {
	code, err := workspace.Client{Socket: p.socket}.Do(ctx, req, streams)
	if err != nil {
		return max(1, code), err
	}
	if code < 0 || code > 255 {
		return 1, fmt.Errorf("invalid runner proxy exit code %d", code)
	}
	return code, nil
}

// handleFrames serves one request of the builder's own client
// (client.SSHCommand).
func (p *runnerProxy) handleFrames(sess ssh.Session, fingerprint string) int {
	ctx, cancel := context.WithCancel(sess.Context())
	defer cancel()
	// The server drops a signal that nothing receives, and the client sends its only one at any time.
	signals := make(chan ssh.Signal, 1)
	sess.Signals(signals)
	go func() {
		select {
		case <-signals:
			cancel()
		case <-ctx.Done():
		}
	}()
	if err := (client.SSHSession{Socket: p.socket, Fingerprint: fingerprint, Stdin: sess, Stdout: sess}).Serve(ctx); err != nil {
		logger.Infof("builder request from %s: %v", sess.RemoteAddr(), err)
		fmt.Fprintln(sess.Stderr(), err)
		return 1
	}
	return 0
}
