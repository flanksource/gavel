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
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/remote"
	gossh "golang.org/x/crypto/ssh"

	"github.com/gliderlabs/ssh"
)

type Options struct {
	Host        string
	Port        int
	HostKeyPath string
	RepoDir     string
	HookWriter  func(bareRepo, gavelPath string) error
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
	// GavelPath is the gavel binary the post-receive hook and `gavel-run` children
	// use. Empty means this executable.
	GavelPath string
	// RunCommand runs a `gavel-run` child. nil runs it with os/exec.
	RunCommand func(ctx context.Context, spec RunCommandSpec) (exitCode int, err error)
}

type Server struct {
	opts       Options
	srv        *ssh.Server
	hookWriter func(bareRepo, gavelPath string) error
}

func NewServer(opts Options) (*Server, error) {
	if opts.RepoDir == "" {
		home, _ := os.UserHomeDir()
		opts.RepoDir = filepath.Join(home, ".gavel", "repos")
	}
	if err := os.MkdirAll(opts.RepoDir, 0o755); err != nil {
		return nil, fmt.Errorf("create repo dir: %w", err)
	}

	if opts.GavelPath == "" {
		path, err := os.Executable()
		if err != nil {
			return nil, fmt.Errorf("resolve gavel binary (set --gavel-path): %w", err)
		}
		opts.GavelPath = path
	}
	if opts.RunCommand == nil {
		opts.RunCommand = runCommand
	}

	hostKey, err := LoadOrGenerateHostKey(opts.HostKeyPath)
	if err != nil {
		return nil, fmt.Errorf("host key: %w", err)
	}

	s := &Server{opts: opts, hookWriter: opts.HookWriter}
	if s.hookWriter == nil {
		s.hookWriter = writePostReceiveHook
	}
	s.srv = &ssh.Server{Addr: fmt.Sprintf("%s:%d", opts.Host, opts.Port), Handler: s.handleSession}
	if s.srv.PublicKeyHandler, err = s.keyHandler(); err != nil {
		return nil, err
	}
	s.srv.AddHostKey(hostKey)
	return s, nil
}

// keyHandler is the hosted Authorizer's key check, or local mode's policy.
func (s *Server) keyHandler() (ssh.PublicKeyHandler, error) {
	if s.opts.Authorizer != nil {
		return s.authorizeKey, nil
	}
	if s.opts.Version == "" {
		return nil, errors.New("serve.Options.Version is required in local mode: gavel-version reports it")
	}
	return localKeyHandler(s.opts.AuthorizedKeys, s.opts.InsecureAcceptAnyKey)
}

func (s *Server) ListenAndServe() error {
	addr := fmt.Sprintf("%s:%d", s.opts.Host, s.opts.Port)
	logger.Infof("SSH server listening on %s", addr)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	return s.srv.Serve(ln)
}

func (s *Server) Serve(ln net.Listener) error {
	return s.srv.Serve(ln)
}

func (s *Server) Close() error {
	return s.srv.Close()
}

func (s *Server) handleSession(sess ssh.Session) {
	cmd := sess.Command()
	logger.V(1).Infof("SSH session from %s, command: %v", sess.RemoteAddr(), cmd)
	if len(cmd) == 1 && cmd[0] == remote.VersionCommand && s.opts.Authorizer == nil {
		sess.Exit(s.replyVersion(sess)) //nolint:errcheck
		return
	}
	if len(cmd) != 2 || (cmd[0] != "git-receive-pack" && cmd[0] != "gavel-run" && cmd[0] != remote.DoctorCommand) {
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
	case cmd[0] == "gavel-run":
		exitCode = HandleRun(sess, repoPath, s.opts)
	case cmd[0] == remote.DoctorCommand:
		exitCode = HandleDoctor(sess, repoPath, s.opts)
	case s.opts.Authorizer != nil:
		exitCode = s.receiveAuthorized(sess, repoPath)
	default:
		exitCode = HandleGitReceive(sess, repoPath, s.opts.RepoDir, HookOptions{Writer: s.hookWriter, GavelPath: s.opts.GavelPath})
	}
	logger.V(1).Infof("%s for %s completed with exit code %d", cmd[0], repoPath, exitCode)
	sess.Exit(exitCode) //nolint:errcheck
}

// runnerInfo is this server's gavel-version reply.
func runnerInfo(opts Options) remote.RunnerInfo {
	return remote.RunnerInfo{Version: opts.Version, Commit: opts.Commit, Built: opts.Built, Protocol: remote.ProtocolVersion, OS: runtime.GOOS, Arch: runtime.GOARCH}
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
