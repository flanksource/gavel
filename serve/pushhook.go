package serve

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/verify"
	"github.com/ghodss/yaml"
)

// The hooks a push to `gavel ssh serve` runs, as `gavel ssh hook <phase>`.
const (
	HookPreReceive  = "pre-receive"
	HookPostReceive = "post-receive"
)

// HookRequest is one run of a bare repository's pre- or post-receive hook.
type HookRequest struct {
	Phase string
	// GitDir is the bare repository, absolute.
	GitDir string
	// Updates is the hook's stdin: "<old> <new> <ref>" lines.
	Updates io.Reader
	// Env is the hook's environment, holding GIT_PUSH_OPTION_* and, in
	// pre-receive, the quarantine's GIT_OBJECT_DIRECTORY.
	Env []string
	// Out reaches the pusher's terminal.
	Out io.Writer
	// RepoDir is the server's repository directory, from RepoDirEnv: where a
	// push's linked repositories live.
	RepoDir string
	// GavelPath is the gavel binary the push's jobs run.
	GavelPath string
	// PushConfig is the server's own commands; nil reads the pushed repository's.
	PushConfig *PushConfig
}

// HookShim is what a repository's hook shims exec: `<GavelPath> ssh hook
// <phase> [--push-config <PushConfig>]`.
type HookShim struct {
	GavelPath string
	// PushConfig is the server's --push-config file; empty when it has none.
	PushConfig string
}

// HookMain runs the phase hook as git invokes it, in the bare repository with
// the ref updates on stdin, and returns its exit code. Jobs run shim.GavelPath.
func HookMain(ctx context.Context, phase string, shim HookShim) int {
	code, err := hookMain(ctx, phase, shim)
	if err != nil {
		fmt.Fprintf(os.Stderr, "gavel %s hook: %v\n", phase, err)
		return 1
	}
	return code
}

func hookMain(ctx context.Context, phase string, shim HookShim) (int, error) {
	gitDir, err := filepath.Abs(cmp.Or(os.Getenv("GIT_DIR"), "."))
	if err != nil {
		return 0, err
	}
	var config *PushConfig
	if shim.PushConfig != "" {
		if config, err = LoadPushConfig(shim.PushConfig); err != nil {
			return 0, err
		}
	}
	return RunHook(ctx, HookRequest{Phase: phase, GitDir: gitDir, Updates: os.Stdin, Env: os.Environ(), Out: os.Stderr,
		GavelPath: shim.GavelPath, PushConfig: config, RepoDir: os.Getenv(RepoDirEnv)})
}

// RunHook runs a push's jobs. Pre-receive refuses invalid gavel.* push
// options and, with gavel.gate=true, runs the jobs and rejects the push when
// one fails; post-receive runs the jobs of an ungated push. It returns the hook's exit code; an error is a failure to run.
func RunHook(ctx context.Context, req HookRequest) (int, error) {
	if req.Phase != HookPreReceive && req.Phase != HookPostReceive {
		return 0, fmt.Errorf("hook phase %q: must be %s or %s", req.Phase, HookPreReceive, HookPostReceive)
	}
	updates, err := readRefUpdates(req.Updates)
	if err != nil {
		return 0, err
	}
	if req.Phase == HookPreReceive && slices.ContainsFunc(updates, func(u RefUpdate) bool {
		return u.Name == strings.TrimSuffix(remote.BaseRefPrefix, "/") || strings.HasPrefix(u.Name, remote.BaseRefPrefix)
	}) {
		return reject(req.Out, errors.New("offload base refs are managed by the runner"))
	}
	options, err := pushOptions(req.Env)
	if err != nil {
		return 0, err
	}
	if slices.ContainsFunc(options, func(o string) bool { return strings.HasPrefix(o, remote.PushOptionStore+"=") }) {
		if done, code, err := storePush(req, updates, options); done {
			return code, err
		}
	}
	if slices.ContainsFunc(updates, func(u RefUpdate) bool { return strings.HasPrefix(u.Name, remote.HTTPSRunRefPrefix) }) {
		return runHTTPSOffload(ctx, req, updates, options)
	}
	updates = slices.DeleteFunc(updates, func(u RefUpdate) bool {
		return strings.HasPrefix(u.Name, "refs/gavel/") || isZeroOID(u.New)
	})
	if len(updates) == 0 {
		return 0, nil // offload refs and deletions run nothing
	}
	push, err := remote.ParsePushOptions(options, req.PushConfig.pushKinds())
	if err != nil {
		return reject(req.Out, err)
	}
	if push.Gate != (req.Phase == HookPreReceive) {
		return 0, nil
	}
	code := 0
	for _, update := range updates {
		updateCode, err := runPushUpdate(ctx, req, push, update)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", update.Name, err)
		}
		if code == 0 {
			code = updateCode
		}
	}
	return code, nil
}

// storePush handles a push with gavel.store=true: it may only add or move
// offload refs, which it keeps for a later push to link, and runs nothing.
// done is false for gavel.store=false, which RunHook handles as any push.
func storePush(req HookRequest, updates []RefUpdate, options []string) (done bool, code int, err error) {
	push, err := remote.ParsePushOptions(options, req.PushConfig.pushKinds())
	if err != nil {
		code, err = reject(req.Out, err)
		return true, code, err
	}
	if !push.Store {
		return false, 0, nil
	}
	for _, u := range updates {
		id, ok := strings.CutPrefix(u.Name, remote.OffloadRefPrefix)
		if !ok || !offloadIDPattern.MatchString(id) {
			code, err = reject(req.Out, fmt.Errorf("a push with %s=true may only update %s<id> refs, not %s", remote.PushOptionStore, remote.OffloadRefPrefix, u.Name))
			return true, code, err
		}
	}
	return true, 0, nil
}

// readRefUpdates parses a receive hook's stdin.
func readRefUpdates(r io.Reader) ([]RefUpdate, error) {
	var updates []RefUpdate
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) != 3 {
			return nil, fmt.Errorf("hook input line %q: want <old> <new> <ref>", scanner.Text())
		}
		updates = append(updates, RefUpdate{Old: fields[0], New: fields[1], Name: fields[2]})
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read hook input: %w", err)
	}
	return updates, nil
}

// pushOptions are the push's -o options, which git hands receive hooks as
// GIT_PUSH_OPTION_COUNT and GIT_PUSH_OPTION_<i>.
func pushOptions(env []string) ([]string, error) {
	raw := envValue(env, "GIT_PUSH_OPTION_COUNT")
	if raw == "" {
		return nil, nil
	}
	count, err := strconv.Atoi(raw)
	if err != nil || count < 0 {
		return nil, fmt.Errorf("GIT_PUSH_OPTION_COUNT %q: not a count", raw)
	}
	options := make([]string, 0, count)
	for i := range count {
		options = append(options, envValue(env, fmt.Sprintf("GIT_PUSH_OPTION_%d", i)))
	}
	return options, nil
}

func envValue(env []string, name string) string {
	for i := len(env) - 1; i >= 0; i-- {
		if value, ok := strings.CutPrefix(env[i], name+"="); ok {
			return value
		}
	}
	return ""
}

// offloadIDPattern is the id an offload ref names after OffloadRefPrefix.
var offloadIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func isZeroOID(oid string) bool {
	return strings.Trim(oid, "0") == ""
}

// runPushUpdate checks one pushed ref out and runs the push's jobs on it,
// returning the first failing job's exit code.
func runPushUpdate(ctx context.Context, req HookRequest, push remote.PushRequest, update RefUpdate) (int, error) {
	root, err := os.MkdirTemp("", "gavel-push-*")
	if err != nil {
		return 0, fmt.Errorf("create checkout directory: %w", err)
	}
	defer func() {
		if err := safefs.SafeRemove(root, safefs.RemoveContext{AllowedRoot: os.TempDir()}); err != nil {
			fmt.Fprintf(req.Out, "gavel: remove push checkout %s: %v\n", root, err)
		}
	}()
	dir := filepath.Join(root, "src")
	if err := checkoutPush(req.GitDir, dir, update.New, req.Env); err != nil {
		return 0, err
	}
	releaseLinks, err := checkoutPushLinks(ctx, req, root, push.Links)
	if err != nil {
		return reject(req.Out, err)
	}
	defer releaseLinks()
	plan := pushPlan{Push: push, Server: req.PushConfig, GavelPath: req.GavelPath, Dir: dir, Environment: envValue(req.Env, PushEnvironmentEnv)}
	if req.PushConfig == nil {
		if plan.SSH, err = readPushSSHConfig(dir); err != nil {
			return 0, err
		}
	}
	steps, err := planPush(plan)
	if err != nil {
		return reject(req.Out, err)
	}
	env := append(withoutGitEnv(req.Env), "CI=1", "GAVEL_PUSH_REF="+update.Name, verify.PushedCommitEnv+"="+update.New)
	code := 0
	for i, step := range steps {
		run := pushStepRun{Dir: dir, Env: env, Update: update, ResultFile: filepath.Join(root, fmt.Sprintf("result-%d.json", i))}
		runner := runPushStep
		if step.Native && envValue(req.Env, httpPushRunURLEnv) != "" {
			runner = runHTTPPushStep
		}
		stepCode, err := runner(ctx, req.Out, step, run)
		if err != nil {
			return 0, err
		}
		if code == 0 {
			code = stepCode
		}
	}
	result := "PASSED"
	if code != 0 {
		result = "FAILED"
	}
	banner(req.Out, result+" "+update.Name)
	return code, nil
}

// pushStepRun is where and on what a step runs.
type pushStepRun struct {
	Dir, ResultFile string
	Env             []string
	Update          RefUpdate
}

// runPushStep runs one step and prints its result line: passed or failed by
// its exit code, with the detail it wrote to its result file. A result file
// that is not one small JSON object fails the step.
func runPushStep(ctx context.Context, out io.Writer, step pushStep, run pushStepRun) (int, error) {
	banner(out, step.Label)
	cmd := exec.CommandContext(ctx, step.Args[0], step.Args[1:]...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = run.Dir, out, out
	cmd.Env = slices.Concat(run.Env, []string{remote.PushResultFileEnv + "=" + run.ResultFile})
	started := time.Now()
	code, err := exitCode(cmd.Run())
	if err != nil {
		return 0, fmt.Errorf("%s: %w", step.Label, err)
	}
	result := remote.PushResult{Kind: step.Kind, Ref: run.Update.Name, SHA: run.Update.New, Status: remote.PushPassed,
		DurationMs: time.Since(started).Milliseconds()}
	if err := loadPushResultDetail(&result, run.ResultFile); err != nil {
		return 0, fmt.Errorf("%s: %w", step.Label, err)
	}
	if result.Error != "" || code != 0 {
		code = max(code, 1)
		result.Status = remote.PushFailed
	}
	result.ExitCode = &code
	return code, printResult(out, result)
}

func loadPushResultDetail(result *remote.PushResult, path string) error {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read result file: %w", err)
	}
	if result.Detail, err = remote.DecodePushResultDetail(data); err != nil {
		result.Error = err.Error()
	}
	return nil
}

// reject reports a push refused before any job ran, failing the hook.
func reject(out io.Writer, cause error) (int, error) {
	fmt.Fprintf(out, "gavel: %v\n", cause)
	return 1, printResult(out, remote.PushResult{Status: remote.PushRejected, Error: cause.Error()})
}

func printResult(out io.Writer, result remote.PushResult) error {
	line, err := result.Line()
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, line)
	return err
}

func banner(out io.Writer, text string) {
	fmt.Fprintf(out, "============================\n %s\n============================\n", text)
}

// exitCode is a finished command's exit code; an error is one that did not exit.
func exitCode(err error) (int, error) {
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		return 0, nil
	case errors.As(err, &exitErr) && exitErr.Exited():
		return exitErr.ExitCode(), nil
	}
	return 0, err
}

// checkoutPush checks sha out at dir. The new repository borrows the bare
// repository's objects, and in pre-receive the quarantined objects of the push
// being received, through alternates, so nothing is copied or fetched.
func checkoutPush(gitDir, dir, sha string, env []string) error {
	alternates := []string{filepath.Join(gitDir, "objects")}
	if quarantine := envValue(env, "GIT_OBJECT_DIRECTORY"); quarantine != "" {
		if !filepath.IsAbs(quarantine) {
			quarantine = filepath.Join(gitDir, quarantine)
		}
		alternates = append([]string{quarantine}, alternates...)
	}
	clean := withoutGitEnv(env)
	git := func(args ...string) error {
		cmd := exec.Command("git", args...)
		cmd.Env = clean
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	if err := git("init", "--quiet", dir); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, ".git", "objects", "info", "alternates"), []byte(strings.Join(alternates, "\n")+"\n"), 0o644); err != nil {
		return fmt.Errorf("link %s objects: %w", sha, err)
	}
	return git("-C", dir, "checkout", "--quiet", "--detach", sha)
}

// withoutGitEnv drops the GIT_* variables receive-pack gives its hooks, which
// would point git in a job at the bare repository or its quarantine.
func withoutGitEnv(env []string) []string {
	clean := make([]string, 0, len(env))
	for _, kv := range env {
		if !strings.HasPrefix(kv, "GIT_") {
			clean = append(clean, kv)
		}
	}
	return clean
}

// readPushSSHConfig reads the pushed tree's own ssh section; the server's
// configuration never applies to a pushed repository.
func readPushSSHConfig(dir string) (verify.SSHConfig, error) {
	data, err := os.ReadFile(filepath.Join(dir, verify.GavelConfigFileName))
	if errors.Is(err, fs.ErrNotExist) {
		return verify.SSHConfig{}, nil
	} else if err != nil {
		return verify.SSHConfig{}, fmt.Errorf("read pushed %s: %w", verify.GavelConfigFileName, err)
	}
	var config struct {
		SSH verify.SSHConfig `json:"ssh"`
	}
	if err := yaml.Unmarshal(data, &config); err != nil {
		return verify.SSHConfig{}, fmt.Errorf("parse pushed %s: %w", verify.GavelConfigFileName, err)
	}
	return config.SSH, nil
}
