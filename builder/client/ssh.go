package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/ssh"

	"github.com/flanksource/gavel/builder/workspace"
)

const maxDiagnostic = 4 << 10

// sshClient is the SSH transport. Every call is one session of one connection, and its jobs end with it.
type sshClient struct {
	conn    *ssh.Client
	address string
	// life ends with the connection.
	life context.Context
	end  context.CancelCauseFunc

	mu         sync.Mutex
	workspaces map[string]Workspace
	jobs       map[string]*sshJob
	// unnamed are jobs that the builder has not admitted yet.
	unnamed map[*sshJob]struct{}
}

var _ Client = (*sshClient)(nil)

// DialSSH connects to a builder's SSH listener. Many calls and jobs can share the client, but its jobs live only as
// long as its connection, which is never opened again.
func DialSSH(ctx context.Context, options SSHOptions) (Client, error) {
	listener, err := options.listener()
	if err != nil {
		return nil, err
	}
	host, err := loadHostKeys(options, listener.address())
	if err != nil {
		return nil, err
	}
	signers, release, err := options.signers(ctx)
	if err != nil {
		return nil, err
	}
	defer release()
	var refusals []error
	for _, signer := range signers {
		c, err := dialSSH(ctx, options, listener, host, signer)
		if err == nil {
			return c, nil
		}
		if !errors.Is(err, workspace.ErrDenied) {
			return nil, err
		}
		refusals = append(refusals, fmt.Errorf("log in to the builder with key %s: %w", ssh.FingerprintSHA256(signer.PublicKey()), err))
	}
	return nil, fmt.Errorf("%w: %w", workspace.ErrDenied, errors.Join(refusals...))
}

// dialSSH tries one key. The listener lets every one in, so only a request to the broker shows whether it is the right
// one. That also finds a server too old for this client.
func dialSSH(ctx context.Context, options SSHOptions, listener listener, host hostKeys, signer ssh.Signer) (*sshClient, error) {
	conn, err := connect(ctx, listener, host, signer)
	if err != nil {
		return nil, err
	}
	c := &sshClient{conn: conn, address: listener.address(), workspaces: map[string]Workspace{}, jobs: map[string]*sshJob{}, unnamed: map[*sshJob]struct{}{}}
	c.life, c.end = context.WithCancelCause(context.Background())
	go func() { c.end(fmt.Errorf("%w: the SSH connection was lost: %w", ErrUnreachable, conn.Wait())) }()
	go c.keepAlive(options.maxSilence())
	if _, err := c.do(ctx, workspace.Request{Op: "list"}, workspace.Streams{}); err != nil {
		return nil, errors.Join(err, c.Close())
	}
	return c, nil
}

func connect(ctx context.Context, listener listener, host hostKeys, signer ssh.Signer) (*ssh.Client, error) {
	address := listener.address()
	conn, err := (&net.Dialer{Timeout: dialTimeout, KeepAlive: dialTimeout}).DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, lost(ctx, err)
	}
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	limit := time.AfterFunc(loginTimeout, func() { conn.Close() })
	defer limit.Stop()
	client, channels, requests, err := ssh.NewClientConn(conn, address, &ssh.ClientConfig{User: listener.user,
		Auth: []ssh.AuthMethod{ssh.PublicKeys(signer)}, HostKeyCallback: host.callback, HostKeyAlgorithms: host.algorithms()})
	var disagreed *ssh.AlgorithmNegotiationError
	switch {
	case err == nil:
		return ssh.NewClient(client, channels, requests), nil
	case errors.As(err, &disagreed) && disagreed.What == "host key":
		err = host.differs(address, "only has host keys of type "+strings.Join(disagreed.RequestedAlgorithms, ", "))
	case strings.Contains(err.Error(), "unable to authenticate"):
		// The package has no error value for this.
		err = fmt.Errorf("%w: %w", workspace.ErrDenied, err)
	default:
		err = lost(ctx, err)
	}
	conn.Close()
	return nil, err
}

// keepAlive closes a connection whose other end no longer answers.
func (c *sshClient) keepAlive(silence time.Duration) {
	tick := time.NewTicker(silence)
	defer tick.Stop()
	for {
		select {
		case <-c.life.Done():
			return
		case <-tick.C:
		}
		late := time.AfterFunc(silence, func() { c.conn.Close() })
		_, _, err := c.conn.SendRequest("keepalive@openssh.com", true, nil)
		late.Stop()
		if err != nil {
			c.conn.Close()
			return
		}
	}
}

// Close ends the connection and with it every job that still runs. Workspaces stay until they expire.
func (c *sshClient) Close() error {
	c.end(fmt.Errorf("%w: the SSH connection was closed", ErrUnreachable))
	err := c.conn.Close()
	if errors.Is(err, net.ErrClosed) {
		err = nil
	}
	return err
}

// do runs one request in a session of its own. A code besides 0 is the exit status of a command.
func (c *sshClient) do(ctx context.Context, req workspace.Request, streams workspace.Streams) (int, error) {
	req.Version = workspace.SessionProtocolVersion
	header, err := json.Marshal(req)
	if err != nil {
		return 0, fmt.Errorf("encode a request for the builder: %w", err)
	}
	if len(header) > maxHeader-headerReserve {
		return 0, invalid(fmt.Sprintf("the request with its environment is %d bytes long, and a builder takes %d", len(header), maxHeader-headerReserve))
	}
	session, err := c.open(ctx)
	if err != nil {
		return 0, err
	}
	defer session.Close()
	stopped := context.AfterFunc(ctx, session.cancel)
	defer stopped()
	go session.send(append(header, '\n'), streams.Stdin)
	code, err := session.read(streams)
	if err != nil {
		// The builder may still be at it.
		session.cancel()
	}
	if err != nil && ctx.Err() != nil {
		return 0, ctx.Err()
	}
	return code, err
}

// sshSession is one SSHCommand session.
type sshSession struct {
	*ssh.Session
	stdin  io.WriteCloser
	stdout io.Reader
	stderr *cappedBuffer
}

// open does not wait for a connection that hangs any longer than ctx lasts.
func (c *sshClient) open(ctx context.Context) (*sshSession, error) {
	type opened struct {
		session *sshSession
		err     error
	}
	result := make(chan opened)
	go func() {
		session, err := c.start()
		select {
		case result <- opened{session, err}:
		case <-ctx.Done():
			if err == nil {
				session.Close()
			}
		}
	}()
	select {
	case o := <-result:
		return o.session, o.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (c *sshClient) start() (*sshSession, error) {
	session, err := c.conn.NewSession()
	if err != nil {
		return nil, fmt.Errorf("%w: open an SSH session: %w", ErrUnreachable, err)
	}
	s := &sshSession{Session: session, stderr: &cappedBuffer{}}
	session.Stderr = s.stderr
	if s.stdin, err = session.StdinPipe(); err == nil {
		s.stdout, err = session.StdoutPipe()
	}
	if err == nil {
		err = session.Start(SSHCommand)
	}
	if err != nil {
		session.Close()
		return nil, fmt.Errorf("%w: start an SSH session: %w", ErrUnreachable, err)
	}
	return s, nil
}

// cancel tells the server to end the request, which it cannot tell from the end of the input otherwise.
func (s *sshSession) cancel() {
	// Neither has anything left to do if the session is over.
	_ = s.Signal(ssh.SIGTERM)
	_ = s.Close()
}

// send needs no error: a request whose input breaks off ends by itself, and says how in its last frame.
func (s *sshSession) send(header []byte, input io.Reader) {
	defer s.stdin.Close()
	if _, err := s.stdin.Write(header); err == nil && input != nil {
		_, _ = io.Copy(s.stdin, input)
	}
}

// read passes the frames on until the last one.
func (s *sshSession) read(streams workspace.Streams) (int, error) {
	frames := json.NewDecoder(s.stdout)
	for answered := false; ; answered = true {
		var frame workspace.Frame
		if err := frames.Decode(&frame); err != nil {
			return 0, s.unfinished(answered, err)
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
		if err := write(streams.Stdout, frame.Stdout); err != nil {
			return 0, err
		}
		if err := write(streams.Stderr, frame.Stderr); err != nil {
			return 0, err
		}
		if frame.Done {
			return frame.Code, frameError(frame)
		}
	}
}

func write(to io.Writer, data []byte) error {
	if to == nil || len(data) == 0 {
		return nil
	}
	_, err := to.Write(data)
	return err
}

func frameError(frame workspace.Frame) error {
	if frame.Error == "" {
		return nil
	}
	failure := Failure{Code: frame.FailureReason(), Message: frame.Error}
	switch failure.Code {
	case "":
		failure.Code = CodeInternal
		return unexplained{failure}
	case workspace.ReasonBadCommand, CodeInternal:
		// The builder's words say it already.
		return failure
	}
	if meaning := failure.Unwrap(); meaning != nil {
		failure.Message = meaning.Error() + ": " + frame.Error
	}
	return failure
}

// unfinished explains a session that ended without its last frame.
func (s *sshSession) unfinished(answered bool, err error) error {
	var exit *ssh.ExitError
	if !answered && errors.Is(err, io.EOF) && errors.As(s.Wait(), &exit) {
		return Failure{Code: workspace.ReasonOutdated, Message: fmt.Sprintf("%s: its gavel does not know %q and said: %s", workspace.ErrOutdated, SSHCommand, s.stderr)}
	}
	return fmt.Errorf("%w: the SSH session ended before the answer did: %w", ErrUnreachable, err)
}

// cappedBuffer keeps the start of a diagnostic.
type cappedBuffer struct {
	mu   sync.Mutex
	data bytes.Buffer
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.data.Write(p[:min(len(p), maxDiagnostic-c.data.Len())])
	return len(p), nil
}

func (c *cappedBuffer) String() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return strings.TrimSpace(c.data.String())
}

// ask runs a request that is no command.
func (c *sshClient) ask(ctx context.Context, req workspace.Request, streams workspace.Streams) ([]byte, error) {
	var out, diagnostics bytes.Buffer
	streams.Stdout = &out
	if streams.Stderr == nil {
		streams.Stderr = &diagnostics
	}
	code, err := c.do(ctx, req, streams)
	if err == nil && code != 0 {
		err = fmt.Errorf("the builder's %s ended with status %d: %s", req.Op, code, strings.TrimSpace(diagnostics.String()))
	}
	return out.Bytes(), err
}

// Builder leaves Version empty, which only the API tells.
func (c *sshClient) Builder(ctx context.Context, repo string) (Builder, error) {
	data, err := c.ask(ctx, workspace.Request{Op: "capacity", Repo: repo}, workspace.Streams{})
	if err != nil {
		return Builder{}, err
	}
	var builder Builder
	if err := json.Unmarshal(data, &builder.Capacity); err != nil {
		return Builder{}, fmt.Errorf("decode the builder's capacity: %w", err)
	}
	return builder, nil
}

func (c *sshClient) CreateWorkspace(ctx context.Context, req CreateWorkspace, progress io.Writer) (Workspace, error) {
	if progress == nil {
		progress = io.Discard
	}
	data, err := c.ask(ctx, workspace.Request{Op: "job", Session: true, NoWait: !req.Queue, Repo: req.Repo, Ref: req.Ref, SHA: req.SHA,
		Base: req.Base, Links: req.Links, Select: req.Select}, workspace.Streams{Stderr: progress, OnQueue: req.OnQueue})
	if err != nil {
		return Workspace{}, err
	}
	id, dir, ok := strings.Cut(strings.TrimSuffix(string(data), "\n"), "\t")
	if !ok || id == "" || !strings.HasPrefix(dir, "/") || strings.ContainsAny(dir, "\r\n\t") {
		return Workspace{}, fmt.Errorf("the builder answered %.200q instead of a workspace", data)
	}
	made := Workspace{ID: id, Repo: req.Repo, SHA: req.SHA, Dir: dir, Expires: time.Now().Add(workspace.SessionTTL).UTC()}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.workspaces[id] = made
	return made, nil
}

func (c *sshClient) RenewWorkspace(ctx context.Context, repo, id string) error {
	_, err := c.ask(ctx, workspace.Request{Op: "renew", Repo: repo, ID: id}, workspace.Streams{})
	return err
}

// ReleaseWorkspace also ends the workspace's jobs, as the API does.
func (c *sshClient) ReleaseWorkspace(ctx context.Context, repo, id string) error {
	for _, job := range c.of(func(job *sshJob) bool { return job.workspace == id }) {
		job.cancel(errReleased)
		if err := job.wait(ctx); err != nil {
			return err
		}
	}
	c.mu.Lock()
	delete(c.workspaces, id)
	c.mu.Unlock()
	_, err := c.ask(ctx, workspace.Request{Op: "release", Repo: repo, ID: id}, workspace.Streams{})
	return err
}

// UI connects to the job's web server through commands on the builder, as the API does.
func (c *sshClient) UI(id string, port int) http.RoundTripper {
	return roundTripper(func(r *http.Request) (*http.Response, error) {
		job, err := c.job(id)
		if err != nil {
			return nil, errors.Join(err, closeBody(r))
		}
		transport, err := job.dialer(port)
		if err != nil {
			return nil, errors.Join(err, closeBody(r))
		}
		out := r.Clone(r.Context())
		out.URL.Scheme, out.URL.Host, out.Host = "http", loopback(port), ""
		out.Header.Del("Origin")
		response, err := transport.RoundTrip(out)
		if response != nil {
			response.Request = r
		}
		return response, err
	})
}
