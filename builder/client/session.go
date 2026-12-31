package client

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"slices"
	"time"

	"github.com/flanksource/gavel/builder/workspace"
)

// SSHCommand is the session command that serves this package over SSH. `gavel ssh serve` answers it in proxy mode
// with SSHSession.
//
// The session's input starts with one line of JSON, a workspace.Request without a Fingerprint. The rest of it is the
// input of the request, raw. The session's output is the broker's answer unchanged: workspace.Frames as lines of
// JSON, of which the last one has Done. Standard error is only for messages of the server itself.
//
// A client that closes its input only ends that of the request. To cancel the request it sends a signal, whose name
// doesn't matter, and closes the session. The end of the connection cancels it too.
//
// A server that doesn't know the command exits without a frame, which Client reports as workspace.ErrOutdated. One that
// doesn't know the operation or a field of the request ends with a frame whose Reason is workspace.ReasonOutdated, and
// one that lost the broker with CodeStopping, if it still can.
const SSHCommand = "gavel-proxy frames"

const (
	// maxHeader bounds the line with the request, which holds a job's environment. The broker takes no longer one.
	maxHeader = 1 << 20
	// headerReserve is room for the fingerprint, which the server adds to the line.
	headerReserve = 1 << 10
	// brokerTimeout bounds connecting to the broker's socket.
	brokerTimeout = 5 * time.Second
)

// sshOps are the broker's operations that Client needs.
var sshOps = []string{"list", "capacity", "job", "renew", "release", "exec", "receive"}

// SSHSession is the server's side of one SSHCommand session.
type SSHSession struct {
	// Socket is the broker's.
	Socket string
	// Fingerprint is that of the key the user proved to own, in the form of ssh.FingerprintSHA256.
	Fingerprint string
	// Stdin must end with the session, for Serve can leave a read of it behind.
	Stdin  io.Reader
	Stdout io.Writer
}

// Serve passes the session's request to the broker and the answer back. The caller cancels ctx when the client sends
// a signal or its connection ends. An error is for the server's log. The client has had its last frame by then, unless
// its session is gone.
func (s SSHSession) Serve(ctx context.Context) error {
	if s.Socket == "" || s.Fingerprint == "" {
		return errors.New("an SSH session of a builder needs the broker's socket and the user's key")
	}
	in := bufio.NewReaderSize(s.Stdin, maxHeader)
	req, refused := readRequest(in)
	if refused != nil {
		return s.end(refused.Code, refused)
	}
	req.Fingerprint = s.Fingerprint
	conn, err := (&net.Dialer{Timeout: brokerTimeout}).DialContext(ctx, "unix", s.Socket)
	if err != nil {
		return errors.Join(err, s.end(CodeStopping, errors.New("the builder's broker does not answer")))
	}
	broker := conn.(*net.UnixConn)
	defer broker.Close()
	stop := context.AfterFunc(ctx, func() { broker.Close() })
	defer stop()
	if err := json.NewEncoder(broker).Encode(req); err != nil {
		return errors.Join(err, s.end(CodeStopping, errors.New("the builder's broker went away")))
	}
	go func() {
		// The broker can end the request before it has read all of its input, and then says so in a frame.
		_, _ = io.Copy(broker, in)
		_ = broker.CloseWrite()
	}()
	return s.relay(ctx, broker)
}

func readRequest(in *bufio.Reader) (workspace.Request, *Failure) {
	var req workspace.Request
	line, err := in.ReadSlice('\n')
	if errors.Is(err, bufio.ErrBufferFull) {
		return req, &Failure{CodeInvalid, fmt.Sprintf("the request is longer than %d bytes", maxHeader)}
	}
	if err != nil {
		return req, &Failure{CodeInvalid, "want a request as one line of JSON"}
	}
	decoder := json.NewDecoder(bytes.NewReader(line))
	// A newer client's field must not be dropped.
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		code := CodeInvalid
		if json.Unmarshal(line, &workspace.Request{}) == nil {
			code = workspace.ReasonOutdated
		}
		return req, &Failure{code, "decode the request: " + err.Error()}
	}
	if req.Fingerprint != "" {
		return req, &Failure{CodeInvalid, "a request over SSH cannot name a key, the session's own counts"}
	}
	if !slices.Contains(sshOps, req.Op) {
		return req, &Failure{workspace.ReasonOutdated, fmt.Sprintf("unsupported operation %.40q", req.Op)}
	}
	return req, nil
}

// relay copies whole frames, so that one of its own can follow the broker's last one.
func (s SSHSession) relay(ctx context.Context, broker io.Reader) error {
	frames := json.NewDecoder(broker)
	for {
		var frame json.RawMessage
		if err := frames.Decode(&frame); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return errors.Join(fmt.Errorf("read the broker's answer: %w", err), s.end(CodeStopping, errors.New("the builder's broker stopped")))
		}
		if _, err := s.Stdout.Write(append(frame, '\n')); err != nil {
			return fmt.Errorf("answer the client: %w", err)
		}
		var last struct{ Done bool }
		if err := json.Unmarshal(frame, &last); err != nil {
			return fmt.Errorf("read the broker's answer: %w", err)
		}
		if last.Done {
			return nil
		}
	}
}

// end is the last frame of a session that the broker does not end.
func (s SSHSession) end(reason string, message error) error {
	if err := json.NewEncoder(s.Stdout).Encode(workspace.Frame{Done: true, Code: 1, Reason: reason, Error: message.Error()}); err != nil {
		return fmt.Errorf("answer the client: %w", err)
	}
	return nil
}
