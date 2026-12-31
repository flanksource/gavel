package workspace

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"syscall"
	"time"
)

const (
	// ProtocolVersion 2 adds Links. A request with links must carry it, so a
	// broker that predates links refuses the request instead of dropping them.
	ProtocolVersion = 2
	DefaultSocket   = "/run/gavel-proxy/control.sock"
)

type Request struct {
	CPU                                            string `json:",omitempty"`
	Memory                                         string `json:",omitempty"`
	StorageOrg                                     string `json:",omitempty"`
	TTL                                            time.Duration
	Version                                        int
	Op, Fingerprint, Repo, Name, Ref, ID, Dir, SHA string
	Argv                                           []string
	Env                                            map[string]string
	Success, Apply, Force                          bool
	Base                                           *Base
	Links                                          []Link
	// Select names what a job request is for. A broker that does not read it prepares everything.
	Select *Selection `json:",omitempty"`
	// Session makes a job request prepare a workspace that only forks run in. It holds no job slot, and
	// ends SessionTTL after its last renewal.
	Session bool `json:",omitempty"`
	// Fork runs an exec request in a snapshot of a session, as a job with a slot of its own.
	Fork bool `json:",omitempty"`
	// NoWait fails with ReasonBusy instead of waiting for a job slot, or for a command in the session itself.
	NoWait bool `json:",omitempty"`
	// GitHTTP makes a receive request one half of a push over HTTP, GitAdvertise or GitReceive.
	GitHTTP string `json:",omitempty"`
}

// Link is a linked checkout a job or sync request needs beside its source:
// the commit SHA of Repo, stored by a gavel.store=true push to an offload ref
// ending in -<SHA[:12]>, checked out at Path ("../clicky") relative to src.
type Link struct {
	Path string `json:"path"`
	Repo string `json:"repo"`
	SHA  string `json:"sha"`
}

type Base struct {
	SHA, Main string
}

type Frame struct {
	Stdout, Stderr []byte
	Done           bool
	Code           int
	Error          string
	// Reason classifies Error, see ReasonBusy.
	Reason string `json:",omitempty"`
	// Job is the ID of the job that a fork or a command in a session runs as, sent once before anything else. Its
	// artifacts carry the same ID.
	Job string `json:",omitempty"`
	// State is what the request does from now on, see StatePreparing. Only requests of version 3 get it, and Job.
	State string `json:",omitempty"`
	// Queue is the request's place in line, sent when it starts to wait for a job slot and whenever that
	// changes, and with Over once it has one. Only requests of version 3 get it.
	Queue *Queue `json:",omitempty"`
}

type Client struct {
	Progress            io.Writer
	Socket, Fingerprint string
}

type Streams struct {
	// The caller owns Stdin and must unblock reads after Do returns if it can block indefinitely.
	Stdin          io.Reader
	Stdout, Stderr io.Writer
	// OnJob is called with the ID of the job that a fork or a command in a session runs as, and OnState with each
	// Frame.State. A builder older than SessionProtocolVersion refuses a request that sets either.
	OnJob   func(id string)
	OnState func(state string)
	// OnQueue is called with each Frame.Queue, which a builder that does not send it leaves out.
	OnQueue func(Queue)
}

func (c Client) Do(ctx context.Context, req Request, streams Streams) (int, error) {
	version := streams.version(req)
	if req.Version != 0 && req.Version != version {
		return 0, fmt.Errorf("unsupported workspace protocol version %d", req.Version)
	}
	// The oldest version that will do, so this client can still talk to the builder it upgrades.
	req.Version = version
	if req.Fingerprint == "" {
		req.Fingerprint = c.Fingerprint
	}
	socket := c.Socket
	if socket == "" {
		socket = DefaultSocket
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "unix", socket)
	if err != nil {
		return 0, unavailable(ctx, fmt.Errorf("connect to workspace socket %s: %w", socket, err))
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	if err := json.NewEncoder(conn).Encode(req); err != nil {
		return 0, unavailable(ctx, fmt.Errorf("send workspace request: %w", err))
	}
	unix := conn.(*net.UnixConn)
	inputErr := make(chan error, 1)
	if streams.Stdin == nil {
		if err := endInput(unix); err != nil {
			return 0, unavailable(ctx, fmt.Errorf("finish workspace request: %w", err))
		}
	} else {
		go sendInput(unix, streams.Stdin, inputErr)
	}
	code, err := readFrames(conn, streams)
	if ctx.Err() != nil {
		return 0, ctx.Err()
	}
	select {
	case sendErr := <-inputErr:
		if err != nil || !errors.Is(sendErr, syscall.EPIPE) {
			return code, errors.Join(err, sendErr)
		}
	default:
	}
	return code, err
}

// unavailable marks an error of the connection, unless the caller ended it.
func unavailable(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return err
	}
	return fmt.Errorf("%w: %w", ErrUnavailable, err)
}

// endInput tells the builder that no more input follows. macOS reports ENOTCONN when the builder has already hung up,
// which it does after answering, so the answer is still there to read.
func endInput(conn *net.UnixConn) error {
	if err := conn.CloseWrite(); !errors.Is(err, syscall.ENOTCONN) {
		return err
	}
	return nil
}

func sendInput(conn *net.UnixConn, input io.Reader, result chan<- error) {
	_, err := io.Copy(conn, input)
	if err != nil {
		result <- fmt.Errorf("send workspace input: %w", err)
	}
	if err := endInput(conn); err != nil && !errors.Is(err, net.ErrClosed) {
		select {
		case result <- fmt.Errorf("finish workspace input: %w", err):
		default:
		}
	}
}

func readFrames(reader io.Reader, streams Streams) (int, error) {
	stdout, stderr := streams.Stdout, streams.Stderr
	if stdout == nil {
		stdout = io.Discard
	}
	if stderr == nil {
		stderr = io.Discard
	}
	decoder := json.NewDecoder(reader)
	for {
		var frame Frame
		if err := decoder.Decode(&frame); err != nil {
			err = fmt.Errorf("read workspace response before completion frame: %w", err)
			var lost net.Error
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.As(err, &lost) {
				err = fmt.Errorf("%w: %w", ErrUnavailable, err)
			}
			return 0, err
		}
		if frame.Job != "" && streams.OnJob != nil {
			streams.OnJob(frame.Job)
		}
		if frame.State != "" && streams.OnState != nil {
			streams.OnState(frame.State)
		}
		if frame.Queue != nil && streams.OnQueue != nil {
			streams.OnQueue(*frame.Queue)
		}
		if len(frame.Stdout) > 0 {
			if _, err := stdout.Write(frame.Stdout); err != nil {
				return 0, fmt.Errorf("write workspace stdout: %w", err)
			}
		}
		if len(frame.Stderr) > 0 {
			if _, err := stderr.Write(frame.Stderr); err != nil {
				return 0, fmt.Errorf("write workspace stderr: %w", err)
			}
		}
		if frame.Done {
			return frame.Code, frame.err()
		}
	}
}

type AcquireRequest struct {
	TTL                  time.Duration
	Repo, Name, Ref, SHA string
	Base                 *Base
	Links                []Link
	Select               *Selection
	Session, NoWait      bool
	OnQueue              func(Queue)
}

type Lease struct {
	Repo string `json:"repo"`
	ID   string `json:"id"`
	Dir  string `json:"dir"`
}

func (c Client) Acquire(ctx context.Context, req AcquireRequest) (Lease, error) {
	var stdout bytes.Buffer
	if err := c.call(ctx, Request{Op: "job", TTL: req.TTL, Repo: req.Repo, Name: req.Name, Ref: req.Ref, SHA: req.SHA, Base: req.Base, Links: req.Links, Select: req.Select, Session: req.Session, NoWait: req.NoWait}, Streams{Stdout: &stdout, OnQueue: req.OnQueue}); err != nil {
		return Lease{}, err
	}
	id, dir, ok := strings.Cut(strings.TrimSuffix(stdout.String(), "\n"), "\t")
	if !ok || id == "" || !strings.HasPrefix(dir, "/") || strings.ContainsAny(dir, "\r\n\t") {
		return Lease{}, errors.New("invalid workspace lease response")
	}
	return Lease{Repo: req.Repo, ID: id, Dir: dir}, nil
}

type ExecRequest struct {
	Repo, ID, Dir string
	Argv          []string
	Env           map[string]string
	Fork, NoWait  bool
	Streams       Streams
}

func (c Client) Exec(ctx context.Context, req ExecRequest) (int, error) {
	return c.Do(ctx, Request{Op: "exec", Repo: req.Repo, ID: req.ID, Dir: req.Dir, Argv: req.Argv, Env: req.Env, Fork: req.Fork, NoWait: req.NoWait}, req.Streams)
}

func (c Client) Renew(ctx context.Context, lease Lease) error {
	return c.call(ctx, Request{Op: "renew", Repo: lease.Repo, ID: lease.ID}, Streams{})
}

type ReleaseRequest struct {
	Repo, ID string
	Success  bool
}

func (c Client) Release(ctx context.Context, req ReleaseRequest) error {
	return c.call(ctx, Request{Op: "release", Repo: req.Repo, ID: req.ID, Success: req.Success}, Streams{})
}

func (c Client) Status(ctx context.Context, repo string) (map[string]any, error) {
	var stdout bytes.Buffer
	if err := c.call(ctx, Request{Op: "status", Repo: repo}, Streams{Stdout: &stdout}); err != nil {
		return nil, err
	}
	var status map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &status); err != nil {
		return nil, fmt.Errorf("decode workspace status: %w", err)
	}
	return status, nil
}

func (c Client) call(ctx context.Context, req Request, streams Streams) error {
	var stderr bytes.Buffer
	streams.Stderr = &stderr
	if c.Progress != nil {
		streams.Stderr = c.Progress
	}
	code, err := c.Do(ctx, req, streams)
	if err != nil {
		if stderr.Len() > 0 {
			return fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
		}
		return err
	}
	if code != 0 {
		return fmt.Errorf("workspace %s exited with status %d: %s", req.Op, code, strings.TrimSpace(stderr.String()))
	}
	return nil
}
