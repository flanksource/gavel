package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
	"strconv"
	"strings"

	"github.com/flanksource/gavel/remote/runnerapi"
)

// DialCommand is the hidden gavel command that relays its stdio to a TCP
// address on the runner: `gavel __dial <host:port>`. It lets a client reach a
// port a remote job listens on through the runner's exec alone.
const DialCommand = "__dial"

// dialReady is the one byte DialCommand writes once it has connected, so the
// client tells a relay from a failed dial before it sends anything.
const dialReady = 0x06

// RunDialCommand is DialCommand: it connects to addr, writes dialReady, then
// copies stdin to the connection and the connection to stdout until either
// side closes. addr must be on the runner's loopback: the relay reaches a
// job's own ports, never the runner's network.
func RunDialCommand(ctx context.Context, addr string, stdin io.Reader, stdout io.Writer) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil || !slices.Contains([]string{"127.0.0.1", "::1", "localhost"}, host) {
		return fmt.Errorf("%s %s: loopback only: want 127.0.0.1, ::1 or localhost and a port", DialCommand, addr)
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("%s %s: %w", DialCommand, addr, err)
	}
	defer conn.Close()
	if _, err := stdout.Write([]byte{dialReady}); err != nil {
		return fmt.Errorf("%s %s: %w", DialCommand, addr, err)
	}
	// The relay ends with the connection: a failed upstream copy closes it too.
	go func() {
		if _, err := io.Copy(conn, stdin); err != nil {
			conn.Close() //nolint:errcheck // ends the downstream copy, which reports the end
			return
		}
		if tcp, ok := conn.(*net.TCPConn); ok {
			tcp.CloseWrite() //nolint:errcheck // the downstream copy reports a broken connection
		}
	}()
	if _, err := io.Copy(stdout, conn); err != nil {
		return fmt.Errorf("%s %s: %w", DialCommand, addr, err)
	}
	return nil
}

// DialOverExec reaches port on the runner behind e by running
// `<gavel> __dial 127.0.0.1:<port>` there, returning the relay's stdio as a
// connection. Closing the connection ends the relay.
func DialOverExec(ctx context.Context, e Execer, gavel string, port int) (net.Conn, error) {
	local, relay := net.Pipe()
	relayCtx, stop := context.WithCancel(context.WithoutCancel(ctx))
	var stderr bytes.Buffer
	exited := make(chan error, 1)
	go func() {
		code, err := e.Exec(relayCtx, runnerapi.ExecRequest{Argv: []string{gavel, DialCommand, net.JoinHostPort("127.0.0.1", strconv.Itoa(port))},
			Stdin: relay, Stdout: relay, Stderr: &stderr})
		if err == nil && code != 0 {
			err = fmt.Errorf("exited %d: %s", code, strings.TrimSpace(stderr.String()))
		}
		relay.Close() //nolint:errcheck // a net.Pipe end's Close never fails
		stop()
		exited <- err
	}()
	cancelDial := context.AfterFunc(ctx, stop)
	defer cancelDial()
	ready := make([]byte, 1)
	if _, err := io.ReadFull(local, ready); err != nil || ready[0] != dialReady {
		local.Close() //nolint:errcheck // a net.Pipe end's Close never fails
		stop()
		if err == nil {
			err = fmt.Errorf("the relay sent %#x before it was ready", ready[0])
		}
		return nil, fmt.Errorf("dial runner port %d: %w", port, errors.Join(err, <-exited))
	}
	return &execConn{Conn: local, stop: stop}, nil
}

// execConn is a DialOverExec relay: closing it also ends the remote exec.
type execConn struct {
	net.Conn
	stop context.CancelFunc
}

func (c *execConn) Close() error {
	err := c.Conn.Close()
	c.stop()
	return err
}

// Dial reaches port on the runner's loopback through `gavel __dial` over the
// runner's exec, whatever its kind: a job's UI binds 127.0.0.1 there.
func (t *Remote) Dial(ctx context.Context, port int) (net.Conn, error) {
	if t.gavel == "" {
		return nil, fmt.Errorf("remote runner %s: dial port %d: gavel is not provisioned", t.Name(), port)
	}
	return DialOverExec(ctx, t, t.gavel, port)
}
