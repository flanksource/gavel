package serve

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/gliderlabs/ssh"
	gossh "golang.org/x/crypto/ssh"
)

const (
	proxyCommand    = "gavel-proxy"
	proxyHeaderSize = 64 * 1024
)

func newProxyServer(opts Options) (*Server, error) {
	if !filepath.IsAbs(opts.ProxySocket) {
		return nil, fmt.Errorf("%s must be an absolute Unix socket path", ProxySocketEnv)
	}
	if opts.DisableSSH || opts.HTTPListen != "" || opts.HTTPPublicURL != "" || opts.HTTPToken != "" || opts.Authorizer != nil || opts.PushConfig != "" {
		return nil, fmt.Errorf("%s requires standalone SSH mode without smart-HTTP or push hooks", ProxySocketEnv)
	}
	s := &Server{opts: opts, proxy: &runnerProxy{socket: opts.ProxySocket}}
	if err := s.setupSSH(); err != nil {
		return nil, err
	}
	s.srv.PtyCallback = func(_ ssh.Context, _ ssh.Pty) bool { return false }
	s.srv.ServerConfigCallback = func(ctx ssh.Context) *gossh.ServerConfig {
		return &gossh.ServerConfig{VerifiedPublicKeyCallback: func(_ gossh.ConnMetadata, key gossh.PublicKey, permissions *gossh.Permissions, _ string) (*gossh.Permissions, error) {
			ctx.SetValue(ssh.ContextKeyPublicKey, key)
			return permissions, nil
		}}
	}
	return s, nil
}

func (s *Server) handleProxySession(sess ssh.Session, cmd []string) {
	key := sess.PublicKey()
	if key == nil {
		fmt.Fprintln(sess.Stderr(), "runner proxy requires SSH public key authentication")
		_ = sess.Exit(1)
		return
	}
	fingerprint := gossh.FingerprintSHA256(key)
	if len(cmd) == 1 && cmd[0] == remote.ExecCommand {
		s.proxy.handleExec(sess, fingerprint)
		return
	}
	_ = sess.Exit(s.proxySessionCommand(sess, cmd, fingerprint))
}

func (s *Server) proxySessionCommand(sess ssh.Session, cmd []string, fingerprint string) int {
	switch {
	case len(cmd) == 1 && cmd[0] == remote.VersionCommand:
		return s.replyVersion(sess)
	case len(cmd) == 1 && cmd[0] == proxyCommand:
		return s.proxy.handleAdmin(sess, fingerprint)
	case len(cmd) == 2 && (cmd[0] == "git-receive-pack" || cmd[0] == remote.DoctorCommand):
		repo, err := checkedProxyRepo(cmd[1])
		if err != nil {
			fmt.Fprintln(sess.Stderr(), err)
			return 1
		}
		if cmd[0] == remote.DoctorCommand {
			return s.proxyDoctor(sess, fingerprint, repo)
		}
		return s.proxy.sessionCall(sess, proxyRequest{Op: "receive", Fingerprint: fingerprint, Repo: repo}, sess)
	default:
		fmt.Fprintf(sess.Stderr(), "unsupported SSH runner proxy command: %v\n", cmd)
		return 1
	}
}

func (p *runnerProxy) sessionCall(sess ssh.Session, req proxyRequest, stdin io.Reader) int {
	code, err := p.call(sess.Context(), req, proxyStreams{stdin: stdin, stdout: sess, stderr: sess.Stderr()})
	if err != nil {
		fmt.Fprintln(sess.Stderr(), err)
	}
	return code
}

type proxyAdminRequest struct {
	Op, Repo, Ref, SHA, ID string
	// A client-supplied fingerprint is ignored. SSH provides the verified key.
	Fingerprint string
	Argv        []string
	Env         map[string]string
	Base        *job.SourceBase
	Apply       bool
	Force       bool
}

func (p *runnerProxy) handleAdmin(sess ssh.Session, fingerprint string) int {
	in := bufio.NewReaderSize(sess, proxyHeaderSize)
	var req proxyAdminRequest
	if err := readProxyHeader(in, &req); err != nil {
		fmt.Fprintln(sess.Stderr(), err)
		return remote.ExecRefusedExitCode
	}
	var stdin io.Reader
	switch req.Op {
	case "run":
		stdin = in
	case "status", "templates", "inspect", "preview", "warm", "promote", "prune", "artifact-list", "artifact-get", "artifact-trends":
		if req.SHA != "" || len(req.Argv) != 0 || len(req.Env) != 0 {
			fmt.Fprintf(sess.Stderr(), "%s operation %q does not accept a commit, command or environment\n", proxyCommand, req.Op)
			return remote.ExecRefusedExitCode
		}
	default:
		fmt.Fprintf(sess.Stderr(), "unsupported %s operation %q\n", proxyCommand, req.Op)
		return remote.ExecRefusedExitCode
	}
	repo, err := checkedProxyRepo(req.Repo)
	if err != nil {
		fmt.Fprintln(sess.Stderr(), err)
		return remote.ExecRefusedExitCode
	}
	return p.sessionCall(sess, proxyRequest{
		Op: req.Op, Fingerprint: fingerprint, Repo: repo, Ref: req.Ref, SHA: req.SHA, ID: req.ID,
		Argv: req.Argv, Env: req.Env, Base: req.Base, Apply: req.Apply, Force: req.Force,
	}, stdin)
}

func readProxyHeader(in *bufio.Reader, out any) error {
	line, err := in.ReadSlice('\n')
	if errors.Is(err, bufio.ErrBufferFull) {
		return fmt.Errorf("SSH runner proxy request exceeds %d bytes", proxyHeaderSize)
	}
	if err != nil {
		return fmt.Errorf("read SSH runner proxy request: %w", err)
	}
	if !json.Valid(line) {
		return errors.New("invalid SSH runner proxy request JSON")
	}
	decoder := json.NewDecoder(bytes.NewReader(line))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil {
		return fmt.Errorf("decode SSH runner proxy request: %w", err)
	}
	return nil
}

func checkedProxyRepo(raw string) (string, error) {
	repo, err := cleanRepoPath(raw)
	if err != nil {
		return "", err
	}
	if strings.Count(repo, "/") != 1 {
		return "", fmt.Errorf("runner proxy repository %q must use owner/name", repo)
	}
	return repo, nil
}
