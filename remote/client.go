package remote

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/flanksource/commons/text"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
	"golang.org/x/crypto/ssh/knownhosts"
)

// RunOptions is one offloaded job on a named runner.
type RunOptions struct {
	Runner verify.RemoteRunner
	Name   string // runner name, for messages
	// ClientVersion is this gavel's version, compared with the runner's in the handshake.
	ClientVersion string
	// HTTPClient supplies the HTTPS run API transport. Git obtains its own credentials.
	HTTPClient *http.Client
	GitRoot    string
	// Job's SHA is set by the caller; an empty Ref gets a fresh offload ref.
	// Job.EnvNames is derived from Env.
	Job Job
	// Env is the job's environment on the runner (verify.RemoteConfig.ResolveEnv),
	// sent as the offload push's EnvPushOption.
	Env map[string]string
	// Stderr receives the remote run's human-readable log.
	Stderr io.Writer
	// GitOutput receives the push output, including job logs carried by HTTPS.
	// It defaults to Stderr.
	GitOutput io.Writer
	// OnPushDone is called after Git's output has been delivered and before
	// the SSH job starts or the HTTPS result is fetched.
	OnPushDone func(error)
	// OnUI is called once the remote UI is bound, with its URL and token.
	OnUI func(url, token string)
	// OnResult is called with the downloaded snapshot before the runner is
	// told to shut down; its error fails the run.
	OnResult func(snapshot *testui.Snapshot) error
	// OnPhase is called as each phase of the run starts; a failed run fails
	// in the last phase reported.
	OnPhase func(phase Phase)
}

// Phase is one phase of an offloaded run.
type Phase struct {
	Name   string
	Detail string
}

// The phases of an offloaded run, in order.
const (
	PhaseConnect   = "connect"   // dial the runner and handshake; Detail is host:port
	PhaseHandshake = "handshake" // the runner answered; Detail is its gavel version
	PhasePush      = "push"      // push the job's commit to its offload ref
	PhaseRunning   = "running"   // the job runs on the runner
	PhaseResult    = "result"    // the result arrived; Detail is its compressed size
	PhaseShutdown  = "shutdown"  // the runner was told to stop the job
)

func (p Phase) String() string {
	if p.Detail == "" {
		return p.Name
	}
	return p.Name + " " + p.Detail
}

func (o RunOptions) phase(name, detail string) {
	if o.OnPhase != nil {
		o.OnPhase(Phase{Name: name, Detail: detail})
	}
}

func (o RunOptions) gitOutput() io.Writer {
	if o.GitOutput != nil {
		return o.GitOutput
	}
	return o.Stderr
}

func (o RunOptions) finishPush(err error) {
	if o.OnPushDone != nil {
		o.OnPushDone(err)
	}
}

// runnerEndpoint is a parsed runner URL.
type runnerEndpoint struct {
	host, user, repo string
	port             int
}

// ErrNotAuthorized is a runner that refused this client's key.
var ErrNotAuthorized = errors.New("this client's key is not authorized on the runner")

// Run handshakes with the runner, pushes the job's commit, runs it there
// through `gavel-run` and returns the remote snapshot and exit code. A runner
// of another protocol fails the run before anything is pushed.
func Run(ctx context.Context, opts RunOptions) (*testui.Snapshot, int, error) {
	if opts.Stderr == nil || opts.ClientVersion == "" {
		return nil, 0, fmt.Errorf("runner %s: RunOptions.Stderr and ClientVersion are required", opts.Name)
	}
	if strings.HasPrefix(opts.Runner.URL, "https://") {
		return runHTTPS(ctx, opts)
	}
	endpoint, err := parseEndpoint(opts.Runner)
	if err != nil {
		return nil, 0, fmt.Errorf("runner %s: %w", opts.Name, err)
	}
	if opts.Job.Ref == "" {
		id, err := randomHex(12)
		if err != nil {
			return nil, 0, err
		}
		opts.Job.Ref = OffloadRefPrefix + id
	}
	opts.Job.Protocol = ProtocolVersion
	if opts.Job.EnvNames, err = envNames(opts.Env); err != nil {
		return nil, 0, fmt.Errorf("runner %s: %w", opts.Name, err)
	}
	if err := opts.Job.Validate(); err != nil {
		return nil, 0, fmt.Errorf("runner %s: %w", opts.Name, err)
	}
	opts.phase(PhaseConnect, net.JoinHostPort(endpoint.host, strconv.Itoa(endpoint.port)))
	client, err := dial(ctx, opts.Runner, endpoint)
	if err != nil {
		return nil, 0, fmt.Errorf("runner %s: %w", opts.Name, err)
	}
	defer client.Close()
	stop := context.AfterFunc(ctx, func() { client.Close() })
	defer stop()
	if err := checkRunner(client, opts); err != nil {
		return nil, 0, err
	}
	if err := pushOffloadRef(ctx, opts); err != nil {
		return nil, 0, fmt.Errorf("runner %s: %w", opts.Name, err)
	}
	snapshot, exitCode, err := runSession(client, endpoint, opts)
	if err != nil {
		return nil, exitCode, fmt.Errorf("runner %s: %w", opts.Name, err)
	}
	return snapshot, exitCode, nil
}

// Handshake asks the runner for its version, protocol and platform. A runner
// that refuses this client's key fails with ErrNotAuthorized.
func Handshake(ctx context.Context, runner verify.RemoteRunner) (RunnerInfo, error) {
	endpoint, err := parseEndpoint(runner)
	if err != nil {
		return RunnerInfo{}, err
	}
	client, err := dial(ctx, runner, endpoint)
	if err != nil {
		return RunnerInfo{}, err
	}
	defer client.Close()
	stop := context.AfterFunc(ctx, func() { client.Close() })
	defer stop()
	return handshake(client)
}

func handshake(client *ssh.Client) (RunnerInfo, error) {
	session, err := client.NewSession()
	if err != nil {
		return RunnerInfo{}, fmt.Errorf("open %s session: %w", VersionCommand, err)
	}
	defer session.Close()
	var stderr strings.Builder
	session.Stderr = &stderr
	out, err := session.Output(VersionCommand)
	if err != nil {
		return RunnerInfo{}, fmt.Errorf("%s: %w: %s (a runner that predates the version handshake needs: gavel remote update <name>)",
			VersionCommand, err, strings.TrimSpace(stderr.String()))
	}
	var info RunnerInfo
	if err := json.Unmarshal(out, &info); err != nil {
		return RunnerInfo{}, fmt.Errorf("decode %s reply %q: %w", VersionCommand, out, err)
	}
	if info.Version == "" || info.Protocol <= 0 {
		return RunnerInfo{}, fmt.Errorf("%s reply %q has no version or protocol", VersionCommand, out)
	}
	return info, nil
}

// checkRunner fails on a runner of another protocol and warns on stderr when
// only its version differs from this client's.
func checkRunner(client *ssh.Client, opts RunOptions) error {
	info, err := handshake(client)
	if err != nil {
		return fmt.Errorf("runner %s: %w", opts.Name, err)
	}
	opts.phase(PhaseHandshake, info.Version)
	if info.Protocol != ProtocolVersion {
		return ProtocolMismatch(opts.Name, info, opts.ClientVersion, ProtocolVersion)
	}
	if info.Version != opts.ClientVersion {
		fmt.Fprintf(opts.Stderr, "warning: runner %s runs gavel %s; this client is %s (both protocol %d) — to match, run: gavel remote update %s\n",
			opts.Name, info.Version, opts.ClientVersion, ProtocolVersion, opts.Name)
	}
	return nil
}

func parseEndpoint(runner verify.RemoteRunner) (runnerEndpoint, error) {
	host, port, repo, err := runner.Parse()
	if err != nil {
		return runnerEndpoint{}, err
	}
	endpoint := runnerEndpoint{host: host, port: port, repo: repo}
	if u, err := url.Parse(runner.URL); err == nil && u.User != nil {
		endpoint.user = u.User.Username()
	}
	if endpoint.user == "" {
		current, err := user.Current()
		if err != nil {
			return runnerEndpoint{}, fmt.Errorf("resolve ssh user (set one in the runner url): %w", err)
		}
		endpoint.user = current.Username
	}
	return endpoint, nil
}

// envNames are the sorted names of env, the job's EnvNames.
func envNames(env map[string]string) ([]string, error) {
	if len(env) == 0 {
		return nil, nil
	}
	_, names, err := EncodeEnv(env)
	return names, err
}

// pushOffloadRef pushes the job's commit to its offload ref with the system git.
func pushOffloadRef(ctx context.Context, opts RunOptions) (pushErr error) {
	opts.phase(PhasePush, "")
	defer func() { opts.finishPush(pushErr) }()
	sshCommand, err := gitSSHCommand(opts.Runner)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "git", "push", "--progress", "--no-verify", "--force", "--", opts.Runner.URL, opts.Job.SHA+":"+opts.Job.Ref)
	cmd.Dir = opts.GitRoot
	if cmd.Env, err = pushEnv(os.Environ(), sshCommand, opts.Env); err != nil {
		return err
	}
	cmd.Env = append(cmd.Env, "LC_ALL=C")
	out := opts.gitOutput()
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git push %s to %s: %w", opts.Job.SHA, opts.Runner.URL, err)
	}
	return nil
}

// pushEnv is the git push's environment. A job environment goes as the
// push.pushOption config through GIT_CONFIG_* rather than a -o argument, so
// its values never appear in the process list; it is appended after any
// GIT_CONFIG_* entries already in environ.
func pushEnv(environ []string, sshCommand string, env map[string]string) ([]string, error) {
	return pushEnvOption(append(slices.Clone(environ), "GIT_SSH_COMMAND="+sshCommand), env)
}

func pushEnvOption(out []string, env map[string]string) ([]string, error) {
	if len(env) == 0 {
		return out, nil
	}
	option, _, err := EncodeEnv(env)
	if err != nil {
		return nil, err
	}
	count := 0
	if raw, ok := lookupEnviron(out, "GIT_CONFIG_COUNT"); ok && raw != "" {
		if count, err = strconv.Atoi(raw); err != nil || count < 0 {
			return nil, fmt.Errorf("GIT_CONFIG_COUNT %q: not a count", raw)
		}
	}
	return append(out,
		fmt.Sprintf("GIT_CONFIG_KEY_%d=push.pushOption", count),
		fmt.Sprintf("GIT_CONFIG_VALUE_%d=%s", count, option),
		fmt.Sprintf("GIT_CONFIG_COUNT=%d", count+1),
	), nil
}

// lookupEnviron is the last value of name in environ, as exec uses it.
func lookupEnviron(environ []string, name string) (string, bool) {
	for i := len(environ) - 1; i >= 0; i-- {
		if value, ok := strings.CutPrefix(environ[i], name+"="); ok {
			return value, true
		}
	}
	return "", false
}

// gitSSHCommand is the GIT_SSH_COMMAND for the push, with strict host key
// checking and the runner's identity and known hosts when set.
func gitSSHCommand(runner verify.RemoteRunner) (string, error) {
	parts := []string{"ssh", "-o", "StrictHostKeyChecking=yes"}
	if runner.KnownHosts != "" {
		path, err := expandHome(runner.KnownHosts)
		if err != nil {
			return "", err
		}
		parts = append(parts, "-o", shellQuote("UserKnownHostsFile="+path))
	}
	if runner.Identity != "" {
		path, err := expandHome(runner.Identity)
		if err != nil {
			return "", err
		}
		parts = append(parts, "-o", "IdentitiesOnly=yes", "-i", shellQuote(path))
	}
	return strings.Join(parts, " "), nil
}

// dial opens the SSH connection the `gavel-run` session runs on.
func dial(ctx context.Context, runner verify.RemoteRunner, endpoint runnerEndpoint) (*ssh.Client, error) {
	auth, closeAuth, err := authMethod(runner.Identity)
	if err != nil {
		return nil, err
	}
	// Keys are only needed for the handshake.
	defer closeAuth()
	hostKeys, err := hostKeyCallback(runner.KnownHosts, endpoint)
	if err != nil {
		return nil, err
	}
	addr := net.JoinHostPort(endpoint.host, strconv.Itoa(endpoint.port))
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("connect %s: %w", addr, err)
	}
	clientConn, chans, reqs, err := ssh.NewClientConn(conn, addr, &ssh.ClientConfig{User: endpoint.user, Auth: []ssh.AuthMethod{auth}, HostKeyCallback: hostKeys})
	if err != nil {
		conn.Close()
		// x/crypto/ssh reports a refused key only in its error text.
		if strings.Contains(err.Error(), "unable to authenticate") {
			return nil, fmt.Errorf("ssh %s as %s: %w: authorize it with `gavel remote add` from this client, or `gavel ssh authorize <pubkey-file>` on the runner (%v)",
				addr, endpoint.user, ErrNotAuthorized, err)
		}
		return nil, fmt.Errorf("ssh %s: %w", addr, err)
	}
	return ssh.NewClient(clientConn, chans, reqs), nil
}

// authMethod uses the runner's identity file, or the ssh-agent when none is
// set; a passphrase-protected identity signs through its ssh-agent key.
func authMethod(identity string) (ssh.AuthMethod, func(), error) {
	if identity == "" {
		sock := os.Getenv("SSH_AUTH_SOCK")
		if sock == "" {
			return nil, nil, errors.New("no identity configured and SSH_AUTH_SOCK is not set: set the runner's identity or start ssh-agent")
		}
		conn, err := net.Dial("unix", sock)
		if err != nil {
			return nil, nil, fmt.Errorf("connect ssh-agent %s: %w", sock, err)
		}
		return ssh.PublicKeysCallback(agent.NewClient(conn).Signers), func() { conn.Close() }, nil
	}
	path, err := expandHome(identity)
	if err != nil {
		return nil, nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("read identity: %w", err)
	}
	signer, err := ssh.ParsePrivateKey(data)
	var locked *ssh.PassphraseMissingError
	if errors.As(err, &locked) {
		return agentSignerFor(path, locked.PublicKey)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("parse identity %s: %w", path, err)
	}
	return ssh.PublicKeys(signer), func() {}, nil
}

// agentSignerFor signs with the ssh-agent key matching the passphrase-protected
// identity at path, whose public key is pub, or <path>.pub when the file does not hold it.
func agentSignerFor(path string, pub ssh.PublicKey) (ssh.AuthMethod, func(), error) {
	if pub == nil {
		data, err := os.ReadFile(path + ".pub")
		if err != nil {
			return nil, nil, fmt.Errorf("identity %s is passphrase-protected and its public key is unknown: %w", path, err)
		}
		if pub, _, _, _, err = ssh.ParseAuthorizedKey(data); err != nil {
			return nil, nil, fmt.Errorf("identity %s.pub: %w", path, err)
		}
	}
	notLoaded := fmt.Errorf("identity %s is passphrase-protected and not loaded in ssh-agent: run %s", path, strings.Join(AgentLoadCommand(path), " "))
	sock := os.Getenv("SSH_AUTH_SOCK")
	if sock == "" {
		return nil, nil, notLoaded
	}
	conn, err := net.Dial("unix", sock)
	if err != nil {
		return nil, nil, fmt.Errorf("%w (connect ssh-agent %s: %v)", notLoaded, sock, err)
	}
	signers, err := agent.NewClient(conn).Signers()
	if err != nil {
		conn.Close()
		return nil, nil, fmt.Errorf("list ssh-agent %s keys: %w", sock, err)
	}
	for _, signer := range signers {
		if bytes.Equal(signer.PublicKey().Marshal(), pub.Marshal()) {
			return ssh.PublicKeys(signer), func() { conn.Close() }, nil
		}
	}
	conn.Close()
	return nil, nil, notLoaded
}

// AgentLoadCommand is the ssh-add argv that loads identity into ssh-agent; on
// macOS it keeps the passphrase in the keychain, so the key reloads after a login.
func AgentLoadCommand(identity string) []string {
	if runtime.GOOS == "darwin" {
		return []string{"ssh-add", "--apple-use-keychain", identity}
	}
	return []string{"ssh-add", identity}
}

// hostKeyCallback verifies the runner against known_hosts and fails on an
// unknown or changed host key.
func hostKeyCallback(knownHostsPath string, endpoint runnerEndpoint) (ssh.HostKeyCallback, error) {
	path := knownHostsPath
	if path == "" {
		path = "~/.ssh/known_hosts"
	}
	path, err := expandHome(path)
	if err != nil {
		return nil, err
	}
	check, err := knownhosts.New(path)
	if err != nil {
		return nil, fmt.Errorf("load known hosts %s: %w", path, err)
	}
	return func(hostname string, remoteAddr net.Addr, key ssh.PublicKey) error {
		err := check(hostname, remoteAddr, key)
		var keyErr *knownhosts.KeyError
		if errors.As(err, &keyErr) && len(keyErr.Want) == 0 {
			return fmt.Errorf("host %s is not in %s; add it with: ssh-keyscan -p %d %s >> %s", hostname, path, endpoint.port, endpoint.host, path)
		}
		return err
	}, nil
}

// runSession runs `gavel-run <repo>`, sends the job and reads the events.
// stdin stays open after the job: the shutdown command goes there once the
// result is in, and closing it (on any early return) stops the remote child.
func runSession(client *ssh.Client, endpoint runnerEndpoint, opts RunOptions) (*testui.Snapshot, int, error) {
	session, err := client.NewSession()
	if err != nil {
		return nil, 0, fmt.Errorf("open session: %w", err)
	}
	defer session.Close()
	stdin, err := session.StdinPipe()
	if err != nil {
		return nil, 0, err
	}
	stdout, err := session.StdoutPipe()
	if err != nil {
		return nil, 0, err
	}
	session.Stderr = opts.Stderr
	if err := session.Start("gavel-run " + endpoint.repo); err != nil {
		return nil, 0, fmt.Errorf("start gavel-run: %w", err)
	}
	opts.phase(PhaseRunning, "")
	// A server that refuses the session closes stdin early; its reason is on
	// stderr and its exit code below, so a send error only adds detail.
	commands := json.NewEncoder(stdin)
	sendErr := commands.Encode(opts.Job)
	uiHost := opts.Runner.UIHost
	if uiHost == "" {
		uiHost = endpoint.host
	}
	snapshot, eventsErr := readEvents(stdout, eventHandlers{uiHost: uiHost, onUI: opts.OnUI, onPhase: opts.phase, onResult: func(snapshot *testui.Snapshot) error {
		if opts.OnResult != nil {
			if err := opts.OnResult(snapshot); err != nil {
				return err
			}
		}
		opts.phase(PhaseShutdown, "")
		return commands.Encode(Command{Cmd: CmdShutdown})
	}})
	sendErr = errors.Join(sendErr, stdin.Close())
	exitCode, waitErr := exitStatus(session.Wait())
	switch {
	case eventsErr != nil:
		return nil, exitCode, eventsErr
	case waitErr != nil:
		return nil, exitCode, waitErr
	case snapshot == nil && sendErr != nil:
		return nil, exitCode, fmt.Errorf("gavel-run exited %d without a result (send job: %w)", exitCode, sendErr)
	case snapshot == nil:
		return nil, exitCode, fmt.Errorf("gavel-run exited %d without a result", exitCode)
	}
	return snapshot, exitCode, nil
}

type eventHandlers struct {
	uiHost   string
	onUI     func(url, token string)
	onPhase  func(name, detail string)
	onResult func(*testui.Snapshot) error
}

// readEvents decodes the NDJSON events until the session's stdout closes.
func readEvents(stdout io.Reader, handlers eventHandlers) (*testui.Snapshot, error) {
	decoder := json.NewDecoder(stdout)
	var snapshot *testui.Snapshot
	var remoteErr error
	for {
		var event Event
		if err := decoder.Decode(&event); errors.Is(err, io.EOF) {
			return snapshot, remoteErr
		} else if err != nil {
			return nil, fmt.Errorf("read gavel-run events: %w", err)
		}
		switch event.Event {
		case EventUI:
			if handlers.onUI != nil {
				handlers.onUI("http://"+net.JoinHostPort(handlers.uiHost, strconv.Itoa(event.Port)), event.Token)
			}
		case EventResult:
			handlers.onPhase(PhaseResult, text.HumanizeBytes(len(event.Data)))
			var err error
			if snapshot, err = DecodeResult(event); err != nil {
				return nil, err
			}
			if err := handlers.onResult(snapshot); err != nil {
				return nil, fmt.Errorf("handle result: %w", err)
			}
		case EventError:
			remoteErr = errors.New(event.Error)
		default:
			return nil, fmt.Errorf("unknown gavel-run event %q", event.Event)
		}
	}
}

func exitStatus(err error) (int, error) {
	var exitErr *ssh.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitStatus(), nil
	}
	if err != nil {
		return 0, fmt.Errorf("gavel-run session: %w", err)
	}
	return 0, nil
}

func expandHome(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("expand %s: %w", path, err)
	}
	return filepath.Join(home, strings.TrimPrefix(path[1:], "/")), nil
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func randomHex(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("random offload id: %w", err)
	}
	return hex.EncodeToString(buf), nil
}
