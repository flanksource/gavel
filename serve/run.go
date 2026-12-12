package serve

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/slots"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/gliderlabs/ssh"
	gossh "golang.org/x/crypto/ssh"
)

// The child's inherited file descriptors: exec.Cmd.ExtraFiles start at 3.
const (
	uiListenerFD = 3 // the pre-bound UI listener
	resultFD     = 4 // the write end of the result pipe
)

// childStopGrace is how long a cancelled child gets after SIGTERM before it is killed.
const childStopGrace = 30 * time.Second

// RunCommandSpec is the `gavel test|lint` child a `gavel-run` session starts.
// RunCommand closes ExtraFiles once the child has started (or failed to), so
// the result pipe reaches EOF when the child closes its end.
type RunCommandSpec struct {
	Dir        string
	Args       []string // Args[0] is the gavel binary
	Env        []string
	ExtraFiles []*os.File
	Stdout     io.Writer
	Stderr     io.Writer
}

// runCommand runs the child in its own process group, returning its exit code.
// A cancelled ctx stops the group (stopChildGroup); a child that then exits
// normally reports its own code. A child that did not exit normally (killed by
// a signal, failed to start) is an error. The child's output reaches the
// session through pipes that outlive it (sessionOutput).
func runCommand(ctx context.Context, spec RunCommandSpec) (int, error) {
	cmd := exec.Command(spec.Args[0], spec.Args[1:]...)
	cmd.Dir, cmd.Env, cmd.ExtraFiles = spec.Dir, spec.Env, spec.ExtraFiles
	startErr := childProcessGroup(cmd)
	var stdoutDrained, stderrDrained <-chan struct{}
	if startErr == nil {
		cmd.Stdout, stdoutDrained, startErr = pipeOutput(spec.Stdout)
	}
	if startErr == nil {
		cmd.Stderr, stderrDrained, startErr = pipeOutput(spec.Stderr)
	}
	if startErr == nil {
		startErr = cmd.Start()
	}
	// The child holds its own copies now: closing ours lets the output drain.
	closeErr := closeFiles(append(slices.Clone(spec.ExtraFiles), outputFiles(cmd)...))
	if startErr != nil {
		return 0, errors.Join(fmt.Errorf("start %s %s: %w", spec.Args[0], spec.Args[1], startErr), closeErr)
	}
	childExited := stopChildGroup(ctx, cmd.Process.Pid)
	waitErr := cmd.Wait()
	stopErr := childExited()
	awaitDrained(childStopGrace, stdoutDrained, stderrDrained)
	if state := cmd.ProcessState; state != nil && state.Exited() {
		return state.ExitCode(), errors.Join(closeErr, stopErr)
	}
	return 0, errors.Join(fmt.Errorf("%s %s: %w", spec.Args[0], spec.Args[1], waitErr), closeErr, stopErr)
}

// outputFiles are the pipe write ends runCommand gave the child as stdout and stderr.
func outputFiles(cmd *exec.Cmd) []*os.File {
	var files []*os.File
	for _, w := range []io.Writer{cmd.Stdout, cmd.Stderr} {
		if f, ok := w.(*os.File); ok && f != nil {
			files = append(files, f)
		}
	}
	return files
}

func closeFiles(files []*os.File) error {
	var errs []error
	for _, f := range files {
		errs = append(errs, f.Close())
	}
	return errors.Join(errs...)
}

// HandleRun serves a `gavel-run <repo>` session: it reads a remote.Job from
// stdin, runs `gavel test|lint` on the pushed commit and reports NDJSON
// remote.Events on stdout. The child's output goes to the session's stderr.
// It returns the session's exit code, which is the child's.
func HandleRun(sess ssh.Session, repoPath string, opts Options) int {
	events := json.NewEncoder(sess)
	commands := json.NewDecoder(sess)
	var job remote.Job
	if err := commands.Decode(&job); err != nil {
		return runFailed(events, fmt.Errorf("read job: %w", err))
	}
	if job.Protocol != remote.ProtocolVersion {
		// The client names its runners; the server only knows it is one.
		return runFailed(events, remote.ProtocolMismatch("<name>", runnerInfo(opts), "", job.Protocol))
	}
	if err := job.Validate(); err != nil {
		return runFailed(events, err)
	}
	bareRepo := filepath.Join(opts.RepoDir, repoPath+".git")
	lease, err := leaseOffloadRepo(sess.Context(), bareRepo, false, 0)
	if err != nil {
		return runFailed(events, err)
	}
	defer releaseOffloadRepo(lease)
	defer deleteOffloadEnv(sess.Stderr(), bareRepo, job.Ref)
	if err := verifyOffloadRef(bareRepo, job.Ref, job.SHA); err != nil {
		return runFailed(events, err)
	}
	defer deleteOffloadRef(sess.Stderr(), bareRepo, job.Ref)
	if err := retainOffloadBase(sess.Context(), bareRepo, job.SHA, job.Base, time.Now()); err != nil {
		return runFailed(events, err)
	}
	env, err := readOffloadEnv(bareRepo, job.Ref, job.EnvNames)
	if err != nil {
		return runFailed(events, err)
	}
	if key := sess.PublicKey(); key != nil {
		env = append(env, prepare.CacheScopeEnv+"="+bareRepo+":"+gossh.FingerprintSHA256(key))
	}

	tmp, err := os.MkdirTemp("", "gavel-run-*")
	if err != nil {
		return runFailed(events, fmt.Errorf("create run directory: %w", err))
	}
	defer removeRunDir(sess.Stderr(), tmp)
	in := runJobInput{sess: sess, events: events, commands: commands, job: job, src: filepath.Join(tmp, "src"), env: env, opts: opts}
	if err := checkoutJob(bareRepo, in.src, job.Ref, job.SHA); err != nil {
		return runFailed(events, err)
	}
	if len(job.Failed) > 0 {
		in.failed = filepath.Join(tmp, "failed.json")
		if err := os.WriteFile(in.failed, job.Failed, 0o600); err != nil {
			return runFailed(events, fmt.Errorf("write failed snapshot: %w", err))
		}
	}
	return runJob(in)
}

type runJobInput struct {
	sess     ssh.Session
	events   *json.Encoder
	commands *json.Decoder
	job      remote.Job
	src      string
	failed   string   // --failed snapshot file, when the job carries one
	env      []string // the environment the offload push carried
	opts     Options
}

// runJob binds the UI listener, announces it and runs the child. Once the
// child has written its result, the result is sent and the child keeps its UI
// up until the client sends shutdown or goes away; then the child is stopped
// and its exit code is the session's.
func runJob(in runJobInput) int {
	listener, port, err := listenUI(in.opts.Host)
	if err != nil {
		return runFailed(in.events, err)
	}
	token, err := mintToken()
	if err != nil {
		return runFailed(in.events, errors.Join(err, listener.Close()))
	}
	results, resultWriter, err := os.Pipe()
	if err != nil {
		return runFailed(in.events, errors.Join(fmt.Errorf("result pipe: %w", err), listener.Close()))
	}
	defer results.Close()
	if err := in.events.Encode(remote.Event{Event: remote.EventUI, Port: port, Token: token}); err != nil {
		logger.Infof("gavel-run: send ui event: %v", errors.Join(err, listener.Close(), resultWriter.Close()))
		return 1
	}
	childCtx, stopChild := context.WithCancel(in.sess.Context())
	defer stopChild()
	exited := make(chan childExit, 1)
	go func() {
		code, err := in.opts.RunCommand(childCtx, RunCommandSpec{
			Dir: in.src, Args: childArgs(in.opts, in.job, in.src, in.failed), Env: childEnv(in.env, testui.TokenEnv+"="+token),
			ExtraFiles: []*os.File{listener, resultWriter}, Stdout: in.sess.Stderr(), Stderr: in.sess.Stderr(),
		})
		exited <- childExit{code: code, err: err}
	}()
	payload, readErr := io.ReadAll(results)
	delivery := resultDelivery{produced: readErr == nil && len(payload) > 0}
	if delivery.produced {
		delivery.sendErr = sendResult(in.events, payload)
		delivery.sessionClosed = in.sess.Context().Err() != nil
	}
	if delivery.delivered() {
		awaitShutdown(in.sess.Context(), in.commands)
	}
	stopChild()
	return finishJob(in, <-exited, delivery, readErr)
}

type childExit struct {
	code int
	err  error
}

// resultDelivery is whether the child produced a result and the client got it.
type resultDelivery struct {
	produced      bool
	sendErr       error
	sessionClosed bool // when sending failed
}

func (d resultDelivery) delivered() bool { return d.produced && d.sendErr == nil }

// failure explains a job whose result the client did not get: the child
// wrote none, or it could not be sent.
func (d resultDelivery) failure(kind string, code int) error {
	switch {
	case !d.produced:
		return fmt.Errorf("gavel %s exited %d without a result", kind, code)
	case d.sessionClosed:
		return fmt.Errorf("gavel %s exited %d; result not delivered: session closed", kind, code)
	}
	return fmt.Errorf("gavel %s exited %d; result not delivered: %w", kind, code, d.sendErr)
}

// finishJob reports a child that ended without a delivered result as the
// error event, and returns the session's exit code.
func finishJob(in runJobInput, exit childExit, delivery resultDelivery, readErr error) int {
	switch {
	case exit.err != nil:
		return runFailed(in.events, exit.err)
	case readErr != nil:
		return runFailed(in.events, fmt.Errorf("read gavel %s result: %w", in.job.Kind, readErr))
	case delivery.produced && delivery.sendErr != nil:
		// The client cannot get an error event it could not get the result on.
		logger.Infof("gavel-run: %v", delivery.failure(in.job.Kind, exit.code))
		return max(exit.code, 1)
	case !delivery.produced:
		runFailed(in.events, delivery.failure(in.job.Kind, exit.code))
		return max(exit.code, 1)
	}
	logger.Infof("gavel-run: gavel %s stopped after shutdown with exit code %d", in.job.Kind, exit.code)
	return exit.code
}

// sendResult sends the child's compressed snapshot as the result event.
func sendResult(events *json.Encoder, payload []byte) error {
	if err := events.Encode(remote.Event{Event: remote.EventResult, Encoding: remote.EncodingZstd, Data: payload}); err != nil {
		return fmt.Errorf("send result event: %w", err)
	}
	return nil
}

// awaitShutdown blocks until the client sends shutdown, closes stdin or the
// session ends. Anything other than shutdown is logged; all of them stop the child.
func awaitShutdown(session context.Context, commands *json.Decoder) {
	received := make(chan error, 1)
	go func() {
		var cmd remote.Command
		err := commands.Decode(&cmd)
		if err == nil && cmd.Cmd != remote.CmdShutdown {
			err = fmt.Errorf("unknown command %q", cmd.Cmd)
		}
		received <- err
	}()
	select {
	case err := <-received:
		if err != nil {
			logger.Infof("gavel-run: stopping the child: %v", err)
		}
	case <-session.Done():
		logger.Infof("gavel-run: session closed; stopping the child")
	}
}

// childArgs is the `gavel test|lint` argv for a job. The child writes its
// result to fd 4 and keeps its UI up until it is stopped. Every value uses the
// --flag=value form so none can be read as a separate flag; paths are
// validated not to start with '-', and pass-through follows --.
func childArgs(opts Options, job remote.Job, src, failed string) []string {
	args := []string{opts.GavelPath, job.Kind,
		"--work-dir", src, "--no-remote",
		"--ui", "--ui-listener-fd", fmt.Sprint(uiListenerFD), "--result-fd", fmt.Sprint(resultFD),
		"--no-progress", "--prepare",
	}
	if job.Kind == remote.KindTest {
		args = append(args, "--skip-hooks")
	}
	args = append(args, selectorArgs(job)...)
	add := func(flag string, values ...string) {
		for _, value := range values {
			if value != "" {
				args = append(args, "--"+flag+"="+value)
			}
		}
	}
	add("failed", failed)
	args = append(args, job.Paths...)
	if len(job.PassThrough) > 0 {
		args = append(append(args, "--"), job.PassThrough...)
	}
	return args
}

// selectorArgs are a validated job's selectors as --flag=value arguments.
func selectorArgs(job remote.Job) []string {
	var args []string
	add := func(flag string, values ...string) {
		for _, value := range values {
			if value != "" {
				args = append(args, "--"+flag+"="+value)
			}
		}
	}
	add("framework", job.Frameworks...)
	add("linters", job.Linters...)
	add("tags", job.Tags...)
	add("changed-files", job.ChangedFiles...)
	add("timeout", job.Timeout)
	add("focus", job.Focus)
	add("extra-args", job.ExtraArgs...)
	add("bench", job.Bench)
	return args
}

// childEnv is a child's environment: the runner's own, then the job's, which
// overrides it, then the runner-owned extra variables, which nothing overrides.
func childEnv(job []string, runner ...string) []string {
	return independentJobEnv(slices.Concat(os.Environ(), job, runner))
}

func independentJobEnv(env []string) []string {
	return slices.DeleteFunc(env, func(entry string) bool {
		return strings.HasPrefix(entry, slots.HeldEnv+"=")
	})
}

// runFailed reports err as the session's error event and returns exit code 1.
func runFailed(events *json.Encoder, err error) int {
	logger.Infof("gavel-run failed: %v", err)
	if encodeErr := events.Encode(remote.Event{Event: remote.EventError, Error: err.Error()}); encodeErr != nil {
		logger.Infof("gavel-run: send error event: %v", encodeErr)
	}
	return 1
}

// verifyOffloadRef checks the bare repository exists and ref points at sha.
func verifyOffloadRef(bareRepo, ref, sha string) error {
	out, err := exec.Command("git", "--git-dir", bareRepo, "rev-parse", "--verify", "--quiet", ref).Output()
	if err != nil {
		return fmt.Errorf("ref %s not found in %s: push it first", ref, filepath.Base(bareRepo))
	}
	if got := strings.TrimSpace(string(out)); got != sha {
		return fmt.Errorf("ref %s points at %s, not the job's sha %s", ref, got, sha)
	}
	return nil
}

// checkoutJob fetches the offload ref into a fresh repository at src and
// detaches it at the job's sha. A plain clone would not fetch refs/gavel/*.
func checkoutJob(bareRepo, src, ref, sha string) error {
	for _, args := range [][]string{
		{"init", "--quiet", src},
		{"-C", src, "fetch", "--quiet", "--no-tags", bareRepo, ref},
		{"-C", src, "checkout", "--quiet", "--detach", sha},
	} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			return fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
		}
	}
	return nil
}

func deleteOffloadRef(stderr io.Writer, bareRepo, ref string) {
	if out, err := exec.Command("git", "--git-dir", bareRepo, "update-ref", "-d", ref).CombinedOutput(); err != nil {
		logger.Infof("gavel-run: delete %s in %s: %v: %s", ref, bareRepo, err, out)
		fmt.Fprintf(stderr, "failed to delete %s: %v: %s\n", ref, err, out)
		return
	}
	logger.Infof("gavel-run: deleted %s", ref)
}

func removeRunDir(stderr io.Writer, dir string) {
	if err := safefs.SafeRemove(dir, safefs.RemoveContext{AllowedRoot: os.TempDir()}); err != nil {
		logger.Infof("gavel-run: remove %s: %v", dir, err)
		fmt.Fprintf(stderr, "failed to remove %s: %v\n", dir, err)
		return
	}
	logger.Infof("gavel-run: removed %s", dir)
}

// listenUI pre-binds the child's UI listener and returns it as a file to pass
// down, with its port.
func listenUI(host string) (*os.File, int, error) {
	if host == "" {
		host = "0.0.0.0"
	}
	ln, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
	if err != nil {
		return nil, 0, fmt.Errorf("bind UI listener: %w", err)
	}
	defer ln.Close()
	file, err := ln.(*net.TCPListener).File()
	if err != nil {
		return nil, 0, fmt.Errorf("UI listener file: %w", err)
	}
	return file, ln.Addr().(*net.TCPAddr).Port, nil
}

func mintToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("mint UI token: %w", err)
	}
	return hex.EncodeToString(buf), nil
}
