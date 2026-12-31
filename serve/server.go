package serve

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	gossh "golang.org/x/crypto/ssh"

	"github.com/gliderlabs/ssh"
)

type Options struct {
	// ProxySocket delegates SSH runner requests to a local gavel-proxy service.
	ProxySocket string
	Host        string
	Port        int
	HostKeyPath string
	RepoDir     string
	// WorkRoot holds the git worktrees gavel-exec children use: a stable
	// workspace per repository and branch (<WorkRoot>/workspaces/<repo>/<name>/src)
	// and one per offload job (<WorkRoot>/jobs/<repo>/<id>/src); default
	// ~/.gavel/work. Every gavel-exec child but __workspace works inside one.
	// A sweep every 24h removes jobs unused for 48h and workspaces unused for 14 days.
	WorkRoot string
	// RepoCacheMaxBytes sets the Git object cache target of each offload repository. Zero uses age-based cleanup.
	RepoCacheMaxBytes int64
	HookWriter        func(bareRepo string, shim HookShim) error
	// Authorizer, when set, decides which keys and repositories a push may use, and
	// pushes are received without running any hook. nil is local mode, where
	// AuthorizedKeys or InsecureAcceptAnyKey decides which keys may connect.
	Authorizer Authorizer
	// AuthorizedKeys is the local mode allowlist, re-read on every connection.
	AuthorizedKeys string
	// InsecureAcceptAnyKey lets any key connect in local mode.
	InsecureAcceptAnyKey bool
	// Version, Commit and Built are this gavel's build, reported to gavel-version.
	// Version is required in local mode.
	Version, Commit, Built string
	// OnPushed is called after an authorized push with the refs it changed.
	OnPushed func(ctx context.Context, push Push)
	// GavelPath is the gavel binary the post-receive hook and `gavel-doctor` children
	// use. Empty means this executable.
	GavelPath string
	// RunCommand runs a `gavel-doctor` child. nil runs it with job.RunCommand.
	RunCommand func(ctx context.Context, spec job.CommandSpec) (exitCode int, err error)
	// HTTPListen, when set, also serves pushes over git's smart-HTTP protocol
	// on this address (local mode only), for a proxy that authenticates pushers.
	HTTPListen string
	// HTTPToken is the bearer token every HTTP request must carry; required with HTTPListen.
	HTTPToken     string
	HTTPPublicURL string
	// DisableSSH serves only HTTPListen, as a sidecar behind an HTTP proxy does.
	DisableSSH bool
	// PushConfig is a push config file (LoadPushConfig) whose commands replace
	// the pushed repository's; checked at start and read again by every push.
	PushConfig string
	// proxyInfo describes the gavel-proxy builder behind ProxySocket; NewServer reads it from the environment.
	proxyInfo *remote.ProxyInfo
}

type Server struct {
	opts       Options
	srv        *ssh.Server
	http       *http.Server
	httpRuns   *httpRunServer
	hookWriter func(bareRepo string, shim HookShim) error
	proxy      *runnerProxy
	// stopWorkspaceGC stops the workspace sweep; nil when gavel-exec is not served.
	stopWorkspaceGC func()
}

func NewServer(opts Options) (*Server, error) {
	if opts.ProxySocket != "" {
		var err error
		if opts.proxyInfo, err = proxyInfoFromEnv(); err != nil {
			return nil, err
		}
		return newProxyServer(opts)
	}
	if opts.RepoCacheMaxBytes < 0 {
		return nil, errors.New("repository cache max size cannot be negative")
	}
	if opts.RepoDir == "" {
		home, _ := os.UserHomeDir()
		opts.RepoDir = filepath.Join(home, ".gavel", "repos")
	}
	repoDir, err := filepath.Abs(opts.RepoDir)
	if err != nil {
		return nil, fmt.Errorf("resolve repository directory: %w", err)
	}
	opts.RepoDir = repoDir
	if err := os.MkdirAll(opts.RepoDir, 0o755); err != nil {
		return nil, fmt.Errorf("create repo dir: %w", err)
	}
	if opts.WorkRoot, err = defaultWorkRoot(opts.WorkRoot); err != nil {
		return nil, err
	}

	if opts.GavelPath == "" {
		path, err := os.Executable()
		if err != nil {
			return nil, fmt.Errorf("resolve gavel binary (set --gavel-path): %w", err)
		}
		opts.GavelPath = path
	}
	if opts.RunCommand == nil {
		opts.RunCommand = job.RunCommand
	}

	if opts.PushConfig != "" {
		if opts.Authorizer != nil {
			return nil, errors.New("serve.Options.PushConfig is local mode only: a hosted push server runs no hooks")
		}
		// Hooks run in the bare repository: they need the file's absolute path.
		if opts.PushConfig, err = filepath.Abs(opts.PushConfig); err != nil {
			return nil, fmt.Errorf("push config: %w", err)
		}
		if _, err := LoadPushConfig(opts.PushConfig); err != nil {
			return nil, err
		}
	}
	s := &Server{opts: opts, hookWriter: opts.HookWriter}
	if s.hookWriter == nil {
		s.hookWriter = writeHooks
	}
	if err := s.setupHTTP(); err != nil {
		return nil, err
	}
	if opts.DisableSSH {
		return s, nil
	}
	if err := s.setupSSH(); err != nil {
		return nil, err
	}
	if opts.Authorizer == nil {
		s.stopWorkspaceGC = startWorkspaceGC(opts.RepoDir, opts.WorkRoot)
	}
	return s, nil
}

func (s *Server) setupSSH() error {
	hostKey, err := LoadOrGenerateHostKey(s.opts.HostKeyPath)
	if err != nil {
		return fmt.Errorf("host key: %w", err)
	}
	s.srv = &ssh.Server{Addr: fmt.Sprintf("%s:%d", s.opts.Host, s.opts.Port), Handler: s.handleSession}
	if s.srv.PublicKeyHandler, err = s.keyHandler(); err != nil {
		return err
	}
	s.srv.AddHostKey(hostKey)
	s.srv.ServerConfigCallback = verifiedKeyConfig
	return nil
}

// verifiedKeyConfig makes ssh.Session.PublicKey the key the client proved to
// own, not merely the last one it offered.
func verifiedKeyConfig(ctx ssh.Context) *gossh.ServerConfig {
	return &gossh.ServerConfig{VerifiedPublicKeyCallback: func(_ gossh.ConnMetadata, key gossh.PublicKey, permissions *gossh.Permissions, _ string) (*gossh.Permissions, error) {
		ctx.SetValue(ssh.ContextKeyPublicKey, key)
		return permissions, nil
	}}
}

// hookOptions writes a pushed repository's hooks for this server.
func (s *Server) hookOptions() HookOptions {
	return HookOptions{Writer: s.hookWriter, Shim: HookShim{GavelPath: s.opts.GavelPath, PushConfig: s.opts.PushConfig}}
}

// setupHTTP builds the smart-HTTP transport when HTTPListen asks for one.
func (s *Server) setupHTTP() error {
	switch {
	case s.opts.HTTPListen == "" && s.opts.DisableSSH:
		return errors.New("serve.Options.DisableSSH leaves nothing to serve: set HTTPListen")
	case s.opts.HTTPListen == "":
		if s.opts.HTTPPublicURL != "" {
			return errors.New("--public-url requires --http-listen")
		}
		return nil
	case s.opts.Authorizer != nil:
		return errors.New("serve.Options.HTTPListen is local mode only: a hosted push server receives over SSH")
	case s.opts.HTTPToken == "":
		return errors.New("serve.Options.HTTPToken is required with HTTPListen: every HTTP push must carry it as a bearer token")
	}
	handler, err := s.httpHandler()
	if err != nil {
		return err
	}
	s.http = &http.Server{Addr: s.opts.HTTPListen, Handler: handler, ReadHeaderTimeout: 30 * time.Second}
	return nil
}

// keyHandler selects the key policy for the configured SSH server.
func (s *Server) keyHandler() (ssh.PublicKeyHandler, error) {
	if s.opts.Authorizer != nil {
		return s.authorizeKey, nil
	}
	if s.opts.Version == "" {
		return nil, errors.New("serve.Options.Version is required in local mode: gavel-version reports it")
	}
	if s.proxy != nil {
		// Require proof of key ownership in SSH. The proxy checks the verified
		// fingerprint's grant against each request's repository and operation.
		return func(_ ssh.Context, key ssh.PublicKey) bool { return key != nil }, nil
	}
	return localKeyHandler(s.opts.AuthorizedKeys, s.opts.InsecureAcceptAnyKey)
}

// ListenAndServe serves SSH on Host:Port and, with HTTPListen, smart HTTP,
// until one of them stops.
func (s *Server) ListenAndServe() error {
	var sshLn, httpLn net.Listener
	var err error
	if s.srv != nil {
		if sshLn, err = net.Listen("tcp", fmt.Sprintf("%s:%d", s.opts.Host, s.opts.Port)); err != nil {
			return fmt.Errorf("listen: %w", err)
		}
		logger.Infof("SSH server listening on %s", sshLn.Addr())
	}
	if s.http != nil {
		if httpLn, err = net.Listen("tcp", s.opts.HTTPListen); err != nil {
			return errors.Join(fmt.Errorf("listen http: %w", err), closeListener(sshLn))
		}
		logger.Infof("git smart-HTTP push server listening on %s", httpLn.Addr())
	}
	stopped := make(chan error, 2)
	if sshLn != nil {
		go func() { stopped <- s.srv.Serve(sshLn) }()
	}
	if httpLn != nil {
		go func() { stopped <- s.ServeHTTP(httpLn) }()
	}
	return <-stopped
}

func closeListener(ln net.Listener) error {
	if ln == nil {
		return nil
	}
	return ln.Close()
}

// Serve serves SSH on ln.
func (s *Server) Serve(ln net.Listener) error {
	if s.srv == nil {
		return errors.New("SSH is disabled on this server")
	}
	return s.srv.Serve(ln)
}

// ServeHTTP serves smart-HTTP pushes on ln.
func (s *Server) ServeHTTP(ln net.Listener) error {
	if s.http == nil {
		return errors.New("HTTP is not enabled on this server: set HTTPListen")
	}
	return s.http.Serve(ln)
}

func (s *Server) Close() error {
	if s.stopWorkspaceGC != nil {
		s.stopWorkspaceGC()
	}
	var errs []error
	if s.srv != nil {
		errs = append(errs, s.srv.Close())
	}
	if s.http != nil {
		errs = append(errs, s.http.Close())
	}
	if s.httpRuns != nil {
		errs = append(errs, s.httpRuns.replays.CloseTraces())
	}
	return errors.Join(errs...)
}

func (s *Server) handleSession(sess ssh.Session) {
	cmd := sess.Command()
	logger.V(1).Infof("SSH session from %s, command: %v", sess.RemoteAddr(), cmd)
	if s.proxy != nil {
		s.handleProxySession(sess, cmd)
		return
	}
	if len(cmd) == 1 && cmd[0] == remote.VersionCommand && s.opts.Authorizer == nil {
		sess.Exit(s.replyVersion(sess)) //nolint:errcheck
		return
	}
	if len(cmd) == 1 && cmd[0] == remote.ExecCommand {
		sess.Exit(s.handleExec(sess)) //nolint:errcheck
		return
	}
	if len(cmd) != 2 || (cmd[0] != "git-receive-pack" && cmd[0] != remote.DoctorCommand) {
		logger.Infof("Rejected unsupported command from %s: %v", sess.RemoteAddr(), cmd)
		fmt.Fprintf(sess.Stderr(), "unsupported command: %v\n", cmd)
		sess.Exit(1) //nolint:errcheck
		return
	}
	if cmd[0] != "git-receive-pack" && s.opts.Authorizer != nil {
		logger.Infof("Rejected %s from %s: hosted mode never runs pushed code", cmd[0], sess.RemoteAddr())
		fmt.Fprintln(sess.Stderr(), cmd[0]+" is not available on a hosted push server: it never runs pushed code; point the runner at a local `gavel ssh serve`")
		sess.Exit(1) //nolint:errcheck
		return
	}

	repoPath, err := cleanRepoPath(cmd[1])
	if err != nil {
		logger.Infof("Rejected %s from %s: %v", cmd[0], sess.RemoteAddr(), err)
		fmt.Fprintln(sess.Stderr(), err)
		sess.Exit(1) //nolint:errcheck
		return
	}
	logger.Infof("%s for %s from %s", cmd[0], repoPath, sess.RemoteAddr())
	var exitCode int
	switch {
	case cmd[0] == remote.DoctorCommand:
		exitCode = HandleDoctor(sess, repoPath, s.opts)
	case s.opts.Authorizer != nil:
		exitCode = s.receiveAuthorized(sess, repoPath)
	default:
		exitCode = HandleGitReceive(sess, repoPath, s.opts, s.hookOptions())
	}
	logger.V(1).Infof("%s for %s completed with exit code %d", cmd[0], repoPath, exitCode)
	sess.Exit(exitCode) //nolint:errcheck
}

// runnerInfo is this server's gavel-version reply.
func runnerInfo(opts Options) remote.RunnerInfo {
	return remote.RunnerInfo{Version: opts.Version, Commit: opts.Commit, Built: opts.Built, Protocol: job.ProtocolVersion, OS: runtime.GOOS, Arch: runtime.GOARCH, Proxy: opts.proxyInfo}
}

func (s *Server) replyVersion(sess ssh.Session) int {
	if err := json.NewEncoder(sess).Encode(runnerInfo(s.opts)); err != nil {
		logger.Infof("%s: send reply to %s: %v", remote.VersionCommand, sess.RemoteAddr(), err)
		return 1
	}
	return 0
}

// LoadOrGenerateHostKey loads the host key at path (default
// ~/.gavel/ssh_host_key), generating an ed25519 key when it is missing.
func LoadOrGenerateHostKey(path string) (gossh.Signer, error) {
	if path == "" {
		home, _ := os.UserHomeDir()
		path = filepath.Join(home, ".gavel", "ssh_host_key")
	}

	if data, err := os.ReadFile(path); err == nil {
		logger.V(1).Infof("Loaded SSH host key from %s", path)
		return gossh.ParsePrivateKey(data)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("read host key: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}

	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}

	privBytes, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return nil, err
	}

	pemBlock := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privBytes,
	})

	if err := os.WriteFile(path, pemBlock, 0o600); err != nil {
		return nil, err
	}

	logger.Infof("Generated SSH host key at %s", path)
	return gossh.ParsePrivateKey(pemBlock)
}

// maxRepoSegments bounds a pushed repository's path: <repo> or <owner>/<repo>.
const maxRepoSegments = 2

// cleanRepoPath turns git-receive-pack's path argument into a relative repository path.
// Each segment must be a plain name, so the path can never leave the repository directory.
func cleanRepoPath(raw string) (string, error) {
	// git-receive-pack sends the path with surrounding quotes
	path := raw
	if len(path) >= 2 && path[0] == '\'' && path[len(path)-1] == '\'' {
		path = path[1 : len(path)-1]
	}
	// Strip leading slash
	for len(path) > 0 && path[0] == '/' {
		path = path[1:]
	}
	if path == "" {
		return "default", nil
	}
	segments := strings.Split(path, "/")
	for _, segment := range segments {
		switch {
		case segment == "":
			return "", fmt.Errorf("repository path %q has an empty segment", path)
		case segment == "." || segment == "..":
			return "", fmt.Errorf("repository path %q may not contain %q", path, segment)
		case strings.IndexFunc(segment, func(r rune) bool { return !repoNameRune(r) }) >= 0:
			return "", fmt.Errorf("repository path %q may only use letters, digits, '.', '_' and '-' in each segment", path)
		}
	}
	if len(segments) > maxRepoSegments {
		return "", fmt.Errorf("repository path %q has %d segments; use at most %d (<repo> or <owner>/<repo>)", path, len(segments), maxRepoSegments)
	}
	return path, nil
}

func repoNameRune(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-'
}
