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
	"net/url"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/flanksource/gavel/verify"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
	"golang.org/x/crypto/ssh/knownhosts"
	"golang.org/x/term"
)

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

// runnerEndpoint is a parsed runner URL.
type runnerEndpoint struct {
	host, user, repo string
	port             int
}

// ErrNotAuthorized is a runner that refused this client's key.
var ErrNotAuthorized = errors.New("this client's key is not authorized on the runner")

// ConnectError is a runner that could not be reached or refused the SSH
// handshake, unlike a problem on this machine such as an unreadable identity.
type ConnectError struct{ Err error }

func (e *ConnectError) Error() string { return e.Err.Error() }
func (e *ConnectError) Unwrap() error { return e.Err }

// Handshake asks the runner for its version, protocol and platform. A runner
// that refuses this client's key fails with ErrNotAuthorized.
func Handshake(ctx context.Context, runner verify.RemoteRunner) (RunnerInfo, error) {
	if runner.SSH == nil {
		return RunnerInfo{}, fmt.Errorf("a %s runner has no gavel version handshake; only ssh runners do", runner.Kind())
	}
	client, err := DialRunner(ctx, *runner.SSH)
	if err != nil {
		return RunnerInfo{}, err
	}
	defer client.Close()
	stop := context.AfterFunc(ctx, func() { client.Close() })
	defer stop()
	return ClientHandshake(client)
}

// DialRunner opens an SSH connection to an ssh runner with its identity and
// known hosts; the caller closes it. A runner it cannot connect to, also
// because ctx ended first, fails with a *ConnectError.
func DialRunner(ctx context.Context, runner verify.SSHRunner) (*ssh.Client, error) {
	endpoint, err := parseEndpoint(runner)
	if err != nil {
		return nil, err
	}
	return dial(ctx, runner, endpoint)
}

// ClientHandshake asks the runner behind client for its RunnerInfo.
func ClientHandshake(client *ssh.Client) (RunnerInfo, error) {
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

func parseEndpoint(runner verify.SSHRunner) (runnerEndpoint, error) {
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

// SSHPush is one commit pushed to an ssh runner's repository.
type SSHPush struct {
	Runner   verify.SSHRunner
	GitRoot  string
	SHA, Ref string
	Output   io.Writer // git's progress and errors
}

// PushSSH force-pushes push.SHA to push.Ref with the system git, with strict
// host key checking and the runner's identity.
func PushSSH(ctx context.Context, push SSHPush) error {
	sshCommand, err := gitSSHCommand(push.Runner)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "git", "push", "--progress", "--no-verify", "--force", "--", push.Runner.URL, push.SHA+":"+push.Ref)
	cmd.Dir = push.GitRoot
	cmd.Env = append(os.Environ(), "GIT_SSH_COMMAND="+sshCommand, "LC_ALL=C")
	cmd.Stdout, cmd.Stderr = push.Output, push.Output
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git push %s to %s: %w", push.SHA, push.Runner.URL, err)
	}
	return nil
}

// gitSSHCommand is the GIT_SSH_COMMAND for the push, with strict host key
// checking and the runner's identity and known hosts when set.
func gitSSHCommand(runner verify.SSHRunner) (string, error) {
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

// dial opens the SSH connection the gavel-exec, version and push sessions run on.
func dial(ctx context.Context, runner verify.SSHRunner, endpoint runnerEndpoint) (*ssh.Client, error) {
	auth, closeAuth, err := runnerAuth(endpoint.user, runner.Identity)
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
		return nil, &ConnectError{fmt.Errorf("connect %s: %w", addr, err)}
	}
	// The negotiation takes no context, and may be waiting for the runner or
	// for the ssh-agent to sign.
	stop := context.AfterFunc(ctx, func() {
		conn.Close()
		closeAuth()
	})
	clientConn, chans, reqs, err := ssh.NewClientConn(conn, addr, &ssh.ClientConfig{User: endpoint.user, Auth: []ssh.AuthMethod{auth}, HostKeyCallback: hostKeys})
	if !stop() {
		conn.Close()
		return nil, &ConnectError{fmt.Errorf("ssh %s: %w", addr, context.Cause(ctx))}
	}
	if err != nil {
		conn.Close()
		return nil, &ConnectError{negotiationError(addr, endpoint.user, err)}
	}
	return ssh.NewClient(clientConn, chans, reqs), nil
}

func negotiationError(addr, user string, err error) error {
	// x/crypto/ssh reports a refused key only in its error text.
	if strings.Contains(err.Error(), "unable to authenticate") {
		return fmt.Errorf("ssh %s as %s: %w: authorize it with `gavel remote add` from this client, or `gavel ssh authorize <pubkey-file>` on the runner (%v)",
			addr, user, ErrNotAuthorized, err)
	}
	return fmt.Errorf("ssh %s: %w", addr, err)
}

func runnerAuth(user, identity string) (ssh.AuthMethod, func(), error) {
	if user != "ws" || os.Getenv("GAVEL_WORKSPACE_TOKEN_PROMPT") != "1" {
		return authMethod(identity)
	}
	if identity != "" {
		return nil, nil, errors.New("choose either workspace token prompt or identity")
	}
	return ssh.PasswordCallback(func() (string, error) {
		tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
		if err != nil {
			return "", fmt.Errorf("open controlling terminal for workspace token: %w", err)
		}
		defer tty.Close()
		if _, err := fmt.Fprint(tty, "Workspace token: "); err != nil {
			return "", err
		}
		token, err := term.ReadPassword(int(tty.Fd()))
		_, newline := fmt.Fprintln(tty)
		return string(token), errors.Join(err, newline)
	}), func() {}, nil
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

func exitStatus(err error) (int, error) {
	var exitErr *ssh.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitStatus(), nil
	}
	if err != nil {
		return 0, fmt.Errorf("ssh session: %w", err)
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
