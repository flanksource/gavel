package serve

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/gliderlabs/ssh"
	gossh "golang.org/x/crypto/ssh"
)

// The environment a gavel-exec child gets from the server, which no request
// can override: where the server keeps its bare repositories and workspaces,
// and the fingerprint of the client's verified key, empty for a keyless one.
const (
	RepoDirEnv  = "GAVEL_SERVE_REPO_DIR"
	WorkRootEnv = "GAVEL_SERVE_WORK_ROOT"
	ClientEnv   = "GAVEL_SERVE_CLIENT"
)

// execPathOperand is the argv index of a subcommand's directory operand,
// which must lie inside the same workspace or job src as the request's Dir.
var execPathOperand = map[string]int{"__tar": 3, "__remote-glob": 2}

// handleExec serves a gavel-exec session: it runs this server's own gavel
// with the request's allowlisted subcommand, wired to the session. A child
// working in a workspace or job holds it for its lifetime, so rm, release and
// GC leave it alone; sync runs alongside it.
func (s *Server) handleExec(sess ssh.Session) int {
	if s.opts.Authorizer != nil {
		logger.Infof("Rejected %s from %s: hosted mode never runs pushed code", remote.ExecCommand, sess.RemoteAddr())
		fmt.Fprintln(sess.Stderr(), remote.ExecCommand+" is not available on a hosted push server: it never runs pushed code; point the runner at a local `gavel ssh serve`")
		return 1
	}
	in := bufio.NewReader(sess)
	req, err := remote.ReadExecRequest(in)
	if err != nil {
		fmt.Fprintln(sess.Stderr(), err)
		return 1
	}
	cmd, release, err := s.execCommand(sess.Context(), req, sess.PublicKey())
	if err != nil {
		logger.Infof("Rejected %s from %s: %v", remote.ExecCommand, sess.RemoteAddr(), err)
		fmt.Fprintln(sess.Stderr(), err)
		return remote.ExecRefusedExitCode
	}
	defer release()
	logger.Infof("%s %s in %s from %s", remote.ExecCommand, strings.Join(req.Argv[1:], " "), cmd.Dir, sess.RemoteAddr())
	return runExec(cmd, in, sess, sess.Stderr())
}

// execCommand is the child a valid request runs: this server's gavel, in a
// workspace or job src (the work root for __workspace, which makes them),
// with the server's environment, then the request's, then the server's own
// paths and the client's identity, and the workspace held (holdWorkspace)
// until release. A child in a workspace or job prepares in a cache scoped to
// its repository and the client's key. A cancelled ctx (the client went away)
// sends the child SIGTERM, so it stops its own children; WaitDelay is the hard
// stop.
func (s *Server) execCommand(ctx context.Context, req remote.ExecRequest, key ssh.PublicKey) (cmd *exec.Cmd, release func(), err error) {
	if err := req.Validate(); err != nil {
		return nil, nil, err
	}
	if err := os.MkdirAll(s.opts.WorkRoot, 0o755); err != nil {
		return nil, nil, fmt.Errorf("create the work root: %w", err)
	}
	dir, workspace, argv, err := s.execPlace(req)
	if err != nil {
		return nil, nil, err
	}
	release = func() {}
	if workspace != "" {
		if release, err = holdWorkspace(workspace, time.Now(), execHoldWait); err != nil {
			return nil, nil, err
		}
	}
	cmd = exec.CommandContext(ctx, s.opts.GavelPath, argv...)
	cmd.Dir = dir
	cmd.Env = independentJobEnv(os.Environ())
	for name, value := range req.Env {
		cmd.Env = append(cmd.Env, name+"="+value)
	}
	client := ""
	if key != nil {
		client = gossh.FingerprintSHA256(key)
	}
	cmd.Env = append(cmd.Env, RepoDirEnv+"="+s.opts.RepoDir, WorkRootEnv+"="+s.opts.WorkRoot, ClientEnv+"="+client)
	if scope, ok := s.cacheScope(workspace, key); ok {
		cmd.Env = append(cmd.Env, prepare.CacheScopeEnv+"="+scope)
	}
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = job.ChildStopGrace
	return cmd, release, nil
}

// execPlace is where req runs: its working directory, the workspace or job
// that holds it (empty for __workspace, which runs in the work root) and its
// argv after gavel, with a directory operand resolved. Dir and the operand
// must resolve, following symlinks, into one workspace's or job's src; a
// request without a Dir runs in its operand's src.
func (s *Server) execPlace(req remote.ExecRequest) (dir, workspace string, argv []string, err error) {
	sub, argv := req.Argv[1], slices.Clone(req.Argv[1:])
	if sub == WorkspaceCommand {
		if req.Dir != "" {
			return "", "", nil, fmt.Errorf("gavel %s runs in the work root: send no dir (got %s)", sub, req.Dir)
		}
		// It runs any argv, which would sidestep the allowlist and the path checks below.
		if len(argv) > 1 && argv[1] == holdVerb {
			return "", "", nil, fmt.Errorf("gavel %s %s is not available through %s, which holds a child's workspace itself", sub, holdVerb, remote.ExecCommand)
		}
		return s.opts.WorkRoot, "", argv, nil
	}
	if req.Dir != "" {
		if workspace, dir, err = resolveInWorkspace(s.opts.WorkRoot, req.Dir); err != nil {
			return "", "", nil, err
		}
	}
	if i, ok := execPathOperand[sub]; ok && len(req.Argv) > i {
		operand := req.Argv[i]
		if !filepath.IsAbs(operand) {
			operand = filepath.Join(dir, operand)
		}
		operandWorkspace, resolved, err := resolveInWorkspace(s.opts.WorkRoot, operand)
		switch {
		case err != nil:
			return "", "", nil, fmt.Errorf("gavel %s: %s is not inside a workspace or job: %w", sub, req.Argv[i], err)
		case workspace != "" && operandWorkspace != workspace:
			return "", "", nil, fmt.Errorf("gavel %s: %s is not inside the request's workspace %s", sub, req.Argv[i], filepath.Base(workspace))
		}
		workspace, argv[i-1] = operandWorkspace, resolved
		if dir == "" {
			dir = filepath.Join(workspace, "src")
		}
	}
	if dir == "" {
		return "", "", nil, fmt.Errorf("gavel %s needs a dir inside a workspace or job", sub)
	}
	return dir, workspace, argv, nil
}

// cacheScope is the prepare cache scope of a child in workspace: the bare
// repository its worktree shares, then the client's key, so stable workspaces
// and jobs of one repository reuse each other's preparation and two clients'
// never mix. A child outside a workspace, or of a keyless session, has none.
func (s *Server) cacheScope(workspace string, key ssh.PublicKey) (string, bool) {
	if workspace == "" || key == nil {
		return "", false
	}
	// workspace is <WorkRoot>/{workspaces|jobs}/<owner>/<repo>/<name>.
	repoDir := filepath.Dir(workspace)
	repo := filepath.Join(filepath.Base(filepath.Dir(repoDir)), filepath.Base(repoDir))
	return filepath.Join(s.opts.RepoDir, repo+".git") + ":" + gossh.FingerprintSHA256(key), true
}

// runExec runs cmd with stdin copied from in, returning its exit status. The
// copy is not waited for: a child may exit before its stdin ends.
func runExec(cmd *exec.Cmd, in io.Reader, stdout, stderr io.Writer) int {
	stdin, err := cmd.StdinPipe()
	if err != nil {
		fmt.Fprintf(stderr, "stdin pipe: %v\n", err)
		return 1
	}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	if err := cmd.Start(); err != nil {
		fmt.Fprintf(stderr, "start gavel %s: %v\n", cmd.Args[1], err)
		return 1
	}
	go func() {
		if _, err := io.Copy(stdin, in); err != nil && !errors.Is(err, os.ErrClosed) {
			logger.V(1).Infof("%s: copy stdin: %v", remote.ExecCommand, err)
		}
		_ = stdin.Close()
	}()
	err = cmd.Wait()
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &exitErr) && exitErr.Exited():
		return exitErr.ExitCode()
	}
	fmt.Fprintf(stderr, "gavel %s: %v\n", cmd.Args[1], err)
	return 1
}
