package runner

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"sync"

	"github.com/flanksource/commons/logger"

	"github.com/flanksource/gavel/remote/runnerapi"
)

// uiRelay serves a port on a runner's loopback, such as a job's live UI, on
// a local loopback port: each connection it accepts is relayed to the port
// through runnerapi.Runner.Dial, until Close.
type uiRelay struct {
	listener net.Listener
	cancel   context.CancelFunc
	conns    sync.WaitGroup
}

// startUIRelay listens on 127.0.0.1:0 and relays to port on r.
func startUIRelay(ctx context.Context, r runnerapi.Runner, port int) (*uiRelay, error) {
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	relay := &uiRelay{listener: listener, cancel: cancel}
	go relay.serve(ctx, r, port)
	return relay, nil
}

// Client reaches the UI at URL.
func (u *uiRelay) Client() *http.Client { return &http.Client{} }

// URL is the relay's local base URL.
func (u *uiRelay) URL() string { return "http://" + u.listener.Addr().String() }

// Close stops accepting, ends every relayed connection and waits for them.
func (u *uiRelay) Close() error {
	u.cancel()
	err := u.listener.Close()
	u.conns.Wait()
	return err
}

func (u *uiRelay) serve(ctx context.Context, r runnerapi.Runner, port int) {
	for {
		local, err := u.listener.Accept()
		if err != nil {
			if !errors.Is(err, net.ErrClosed) {
				logger.Warnf("remote runner %s: UI relay stopped accepting: %v", r.Name(), err)
			}
			return
		}
		u.conns.Add(1)
		go func() {
			defer u.conns.Done()
			relayConn(ctx, local, r, port)
		}()
	}
}

// relayConn copies between local and port on r until either side closes or
// ctx ends, then closes both.
func relayConn(ctx context.Context, local net.Conn, r runnerapi.Runner, port int) {
	defer local.Close()
	upstream, err := r.Dial(ctx, port)
	if err != nil {
		logger.Warnf("remote runner %s: relay a UI connection: %v", r.Name(), err)
		return
	}
	defer upstream.Close()
	done := make(chan struct{}, 2)
	go func() { _, _ = io.Copy(upstream, local); done <- struct{}{} }()
	go func() { _, _ = io.Copy(local, upstream); done <- struct{}{} }()
	select {
	case <-done:
	case <-ctx.Done():
	}
}
