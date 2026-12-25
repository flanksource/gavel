package serve

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"sync"
	"time"

	"github.com/flanksource/gavel/remote/job"
)

const ProxySocketEnv = "GAVEL_PROXY_SOCKET"

type runnerProxy struct {
	socket string
	jobs   sync.Map
}

type proxyRequest struct {
	// Version is gavel-proxy's workspace protocol: 0 for requests every
	// broker reads, proxyLinksVersion for one carrying Links.
	Version     int `json:",omitempty"`
	Op          string
	Fingerprint string
	Repo        string            `json:",omitempty"`
	Name        string            `json:",omitempty"`
	Ref         string            `json:",omitempty"`
	SHA         string            `json:",omitempty"`
	ID          string            `json:",omitempty"`
	Dir         string            `json:",omitempty"`
	Argv        []string          `json:",omitempty"`
	Env         map[string]string `json:",omitempty"`
	Base        *job.SourceBase   `json:",omitempty"`
	// Links are a job or sync request's linked checkouts, which gavel-proxy
	// checks out beside the source as `__workspace --link` does.
	Links []job.Link `json:",omitempty"`
	// Select names what a job request runs. gavel-proxy prepares only that; one that does not read it
	// prepares everything.
	Select  *job.Selection `json:",omitempty"`
	Success bool           `json:",omitempty"`
	Apply   bool           `json:",omitempty"`
	Force   bool           `json:",omitempty"`
}

type proxyFrame struct {
	Stdout, Stderr []byte
	Done           bool
	Code           int
	Error          string
}

type proxyStreams struct {
	stdin          io.Reader
	stdout, stderr io.Writer
}

func (p *runnerProxy) call(ctx context.Context, req proxyRequest, streams proxyStreams) (int, error) {
	dialer := net.Dialer{Timeout: 5 * time.Second}
	connection, err := dialer.DialContext(ctx, "unix", p.socket)
	if err != nil {
		return 1, fmt.Errorf("connect to runner proxy: %w", err)
	}
	conn := connection.(*net.UnixConn)
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return 1, fmt.Errorf("send proxy %s request: %w", req.Op, err)
	}
	input := make(chan error, 1)
	if streams.stdin == nil {
		input <- conn.CloseWrite()
	} else {
		go func() {
			_, err := io.Copy(conn, streams.stdin)
			input <- errors.Join(err, conn.CloseWrite())
		}()
	}
	code, err := readProxyFrames(conn, streams)
	select {
	case inputErr := <-input:
		if code == 0 && err == nil && inputErr != nil {
			return 1, fmt.Errorf("send proxy %s input: %w", req.Op, inputErr)
		}
	default:
		// Commands may finish with their input still open.
	}
	if ctx.Err() != nil {
		return 1, ctx.Err()
	}
	return code, err
}

func readProxyFrames(input io.Reader, streams proxyStreams) (int, error) {
	frames := json.NewDecoder(input)
	for {
		var frame proxyFrame
		if err := frames.Decode(&frame); err != nil {
			return 1, fmt.Errorf("read runner proxy response: %w", err)
		}
		if len(frame.Stdout) != 0 {
			if _, err := streams.stdout.Write(frame.Stdout); err != nil {
				return 1, fmt.Errorf("deliver proxy stdout: %w", err)
			}
		}
		if len(frame.Stderr) != 0 {
			if _, err := streams.stderr.Write(frame.Stderr); err != nil {
				return 1, fmt.Errorf("deliver proxy stderr: %w", err)
			}
		}
		if frame.Error != "" {
			return max(1, frame.Code), errors.New(frame.Error)
		}
		if frame.Done {
			if frame.Code < 0 || frame.Code > 255 {
				return 1, fmt.Errorf("invalid runner proxy exit code %d", frame.Code)
			}
			return frame.Code, nil
		}
	}
}
