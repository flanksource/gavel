package types

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	osExec "os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	clickyExec "github.com/flanksource/clicky/exec"
	"github.com/flanksource/clicky/task"
	"github.com/flanksource/commons-db/tracing/terminal"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/processruntime"
	"github.com/flanksource/gavel/slots"
	"github.com/flanksource/repomap"
)

// ExecFixture runs a command fixture: a markdown fence or table row, or a
// YAML/JSON `kind: exec` step once its config is applied (see execKind).
type ExecFixture struct {
	// Stdout and Stderr, when set, receive the command's output as it runs
	// (a step's StepContext.Stdout/Stderr, which keep it and stream it live);
	// a PTY run, whose output is one terminal stream, streams to neither.
	Stdout, Stderr io.Writer
	RecordStdout   bool
}

// Run executes the command test with gomplate template support
func (e *ExecFixture) Run(ctx context.Context, fixture fixtures.FixtureTest, opts fixtures.RunOptions) fixtures.FixtureResult {
	execBase := setExecTemplateVars(&fixture, opts)

	result := fixtures.FixtureResult{
		Test:     fixture,
		Name:     fixture.Name,
		Type:     "exec",
		Metadata: make(map[string]interface{}),
	}

	templateData := fixture.AsMap()
	templatedCWD, err := templateString(fixture.ExecBase().CWD, templateData)
	if err != nil {
		return result.Errorf(err, "failed to template cwd")
	}
	workDir := ResolveWorkDirFromCWD(templatedCWD, execBase, opts)

	fixture.TemplateVars["workDir"] = workDir
	fixture.TemplateVars["CWD"] = workDir
	result.Test = fixture
	templateData = fixture.AsMap()

	// The child starts from the fixture's ChildEnv — the process environment,
	// the armed traces' exports, front matter and the setup — and the rest is
	// set over it. Precedence, highest first: the fixture's own `env:` >
	// its `connections:` > variables earlier steps exported into the fixture Env > the setup's
	// environment > the auto-injected roots > ChildEnv.
	childEnv, err := opts.ChildEnv()
	if err != nil {
		return result.Errorf(err, "child environment")
	}
	// `$VAR` in a program's exec and args expands to what the child will see:
	// its environment, under the template variables, under the fixture's own `env:`.
	expandEnv := maps.Clone(childEnv)
	base := fixture.ExecBase()
	if opts.Traces.Terminal() != nil {
		base.Terminal = "pty"
	}
	if base.Env, err = opts.ResolvedEnv(base.Env); err != nil {
		return result.Errorf(err, "read env")
	}
	if fixture.Step == nil {
		if err := renderReferencedEnv(base, templateData); err != nil {
			return result.Errorf(err, "failed to template env")
		}
	}
	for name, value := range base.Env {
		expandEnv[name] = fmt.Sprint(value)
	}
	hookEnv := opts.HookEnv()
	maps.Copy(expandEnv, hookEnv)
	for name, value := range hookEnv {
		if _, shadowed := templateData[name]; shadowed {
			templateData[name] = value
		}
	}
	command := fixtures.CommandTemplate{Data: templateData, Env: expandEnv, Rendered: fixture.Step != nil}
	exec, scripts, err := base.Template(command)
	if err != nil {
		return result.Errorf(err, "failed to template exec base")
	}
	exec.CWD = templatedCWD
	exec.Args = append(exec.Args, opts.Args...)

	result.CWD = workDir
	setExecEnvironment(&exec, opts, templateData)
	for name, value := range fixtures.ShellVars(scripts, templateData) {
		if _, ok := exec.Env[name]; ok {
			continue
		}
		if exec.Env[name], err = command.Render(value); err != nil {
			return result.Errorf(err, "failed to template variable %s", name)
		}
	}
	for k, v := range hookEnv {
		exec.Env[k] = v
	}
	var profiles *preparedGoProfiles
	if opts.Profile || opts.SQLProfile {
		if opts.WorkDir == "" {
			return result.Errorf(fmt.Errorf("profile artifact working directory is empty"), "prepare Go profiles")
		}
		outputs := exec.GoProfiles
		if !opts.Profile {
			outputs = nil
		}
		profiles, err = prepareGoProfiles(opts.WorkDir, outputs)
		if err != nil {
			return result.Errorf(err, "prepare Go profiles")
		}
		if opts.Profile {
			exec.Args = append(exec.Args, profiles.Args...)
		}
		for key, value := range profiles.Env {
			if declared, exists := exec.Env[key]; exists && fmt.Sprint(declared) != value {
				return result.Errorf(fmt.Errorf("environment variable %s conflicts with goProfiles", key), "prepare Go profiles")
			}
			exec.Env[key] = value
		}
		if _, exists := exec.Env["SQL_PROFILE_FILE"]; exists {
			return result.Errorf(fmt.Errorf("environment variable SQL_PROFILE_FILE conflicts with fixture profiling"), "prepare SQL profile")
		}
		exec.Env["SQL_PROFILE_FILE"] = filepath.Join(profiles.Root, "sqlprofile.jsonl")
	}
	return e.execute(ctx, result, execCommand{spec: exec, env: childEnv, profiles: profiles}, opts)
}

// renderReferencedEnv renders the templates in those of a Markdown command's own
// `env:` values that the command refers to. A typed step's are rendered already.
func renderReferencedEnv(base fixtures.ExecFixtureBase, data map[string]any) error {
	for _, name := range fixtures.VarNames(strings.Join(append([]string{base.Exec}, base.Args...), "\n"), base.Env) {
		text, ok := base.Env[name].(string)
		if !ok {
			continue
		}
		rendered, err := fixtures.RenderGoTemplate(text, data)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		base.Env[name] = rendered
	}
	return nil
}

func setExecTemplateVars(fixture *fixtures.FixtureTest, opts fixtures.RunOptions) string {
	// Two directories, deliberately distinct. sourceDir is where the markdown
	// lives — golden files resolve against it. execBase is where commands run:
	// a `setup:` with a checkout moves it into the prepared worktree, and
	// without one the two are the same directory.
	sourceDir := ResolveSourceDir(*fixture, opts)
	execBase := opts.Setup.Dir(sourceDir)

	// Compute root dirs from the exec base, not the markdown's directory: a
	// worktree fixture that kept GIT_ROOT_DIR pointing at the original repo
	// would silently exercise the tree it was trying to isolate itself from.
	// The CWD itself may reference these auto-injected vars, so they must be
	// resolved before the final working directory.
	gitRoot := repomap.FindGitRoot(execBase)
	goRoot := findGoModRoot(execBase)
	rootDir := gitRoot
	if rootDir == "" {
		rootDir = goRoot
	}
	if rootDir == "" {
		rootDir = execBase
	}

	if gitRoot != goRoot {
		logger.V(3).Infof("Directories: source=%s exec=%s git=%s go=%s root=%s", sourceDir, execBase, gitRoot, goRoot, rootDir)
	}

	// Inject auto-injected vars into TemplateVars so they're available
	// in both Template() expansion and CEL evaluation via AsMap()
	if fixture.TemplateVars == nil {
		fixture.TemplateVars = make(map[string]any)
	}
	fixture.TemplateVars["workDir"] = execBase
	fixture.TemplateVars["executablePath"] = opts.ExecutablePath
	fixture.TemplateVars["GIT_ROOT_DIR"] = gitRoot
	fixture.TemplateVars["GO_ROOT_DIR"] = goRoot
	fixture.TemplateVars["ROOT_DIR"] = rootDir
	fixture.TemplateVars["SETUP_DIR"] = execBase
	fixture.TemplateVars["GOOS"] = runtime.GOOS
	fixture.TemplateVars["GOARCH"] = runtime.GOARCH
	fixture.TemplateVars["GOPATH"] = os.Getenv("GOPATH")
	fixture.TemplateVars["CWD"] = execBase
	// `setup` carries what the prepared tree turned out to be — commit,
	// worktree, path, dirtyFiles. Absent rather than empty when no setup ran,
	// so `{{.setup.commit}}` in a fixture without one fails instead of
	// templating a blank.
	if opts.Setup != nil {
		fixture.TemplateVars["setup"] = opts.Setup.Extra
	}
	return execBase
}

func setExecEnvironment(exec *fixtures.ExecFixtureBase, opts fixtures.RunOptions, templateData map[string]any) {
	if exec.Env == nil {
		exec.Env = make(map[string]any)
	}
	for name, value := range opts.ConnectionEnv {
		if _, ok := exec.Env[name]; !ok {
			exec.Env[name] = value
		}
	}
	for name := range opts.Scope.Env.Exported() {
		if _, ok := exec.Env[name]; !ok {
			exec.Env[name], _ = opts.Scope.Env.Get(name)
		}
	}
	if opts.Setup != nil {
		for k, v := range opts.Setup.Env {
			if _, ok := exec.Env[k]; !ok {
				exec.Env[k] = v
			}
		}
	}
	for _, k := range []string{"GIT_ROOT_DIR", "GO_ROOT_DIR", "ROOT_DIR", "SETUP_DIR", "GOOS", "GOARCH", "GOPATH"} {
		if _, ok := exec.Env[k]; !ok {
			exec.Env[k] = templateData[k]
		}
	}
}

type execCommand struct {
	spec     fixtures.ExecFixtureBase
	env      map[string]string
	profiles *preparedGoProfiles
}

func (e *ExecFixture) execute(ctx context.Context, result fixtures.FixtureResult, command execCommand, opts fixtures.RunOptions) fixtures.FixtureResult {
	exec, childEnv, workDir := command.spec, command.env, result.CWD
	if exec.Exec == "" {
		return result.Errorf(fmt.Errorf("no command specified"), "no command specified")
	}

	// An armed terminal trace implies a PTY: there is no terminal to trace
	// from a pipe.
	terminalTrace := opts.Traces.Terminal()
	if len(exec.Input) > 0 && exec.Terminal != "pty" && terminalTrace == nil {
		return result.Errorf(fmt.Errorf("input needs terminal: pty"), "prepare terminal input")
	}
	if e.RecordStdout && (exec.Terminal == "pty" || terminalTrace != nil) {
		return result.Errorf(fmt.Errorf("exec records require separate stdout and stderr"), "prepare exec records")
	}
	if exec.Stdin != "" && (exec.Terminal == "pty" || terminalTrace != nil) {
		return result.Errorf(fmt.Errorf("stdin cannot be combined with a pty or an armed terminal trace"), "prepare stdin")
	}
	lease, err := slots.Acquire(ctx, slots.Request{Limits: opts.ProcessRuntime.Slots.ForTool(exec.Exec), WorkDir: workDir, Command: strings.Join(append([]string{exec.Exec}, exec.Args...), " ")})
	if err != nil {
		return result.Errorf(err, "fixture slots")
	}
	defer func() {
		if err := lease.Close(); err != nil {
			logger.Errorf("release fixture slots: %v", err)
		}
	}()
	maps.Copy(childEnv, lease.Env())
	var p *clickyExec.ExecResult
	if exec.Terminal == "pty" || terminalTrace != nil {
		p = runWithPTY(ctx, ptyRun{exec: exec, workDir: workDir, env: childEnv, terminal: terminalTrace, runtime: opts.ProcessRuntime, output: e.Stdout})
	} else {
		process := clickyExec.NewExec(exec.Exec, exec.Args...).WithCwd(workDir).WithProcessGroup().WithExactEnv(childEnv)
		if e.Stdout != nil && e.Stderr != nil {
			process = process.Stream(e.Stdout, e.Stderr)
		}
		if exec.Stdin != "" {
			process = process.WithStdin(strings.NewReader(exec.Stdin))
		}
		if err := opts.ProcessRuntime.Apply(process); err != nil {
			return result.Errorf(err, "fixture runtime")
		}
		if e.RecordStdout {
			process.WithCaptureLimit(task.SnapshotStreamLimit)
		}
		p = process.WithEnv(stringEnv(exec.Env)).WithContext(ctx).Run().Result()
	}
	if err := lease.Close(); err != nil {
		return result.Errorf(err, "release fixture slots")
	}
	// The step's StepContext streams applied the workflow commands; what the
	// command printed, its expectations and CEL see without them.
	result.Actual = p
	pid := 0
	if p != nil {
		p.Stdout = opts.Scope.Mask(fixtures.StripWorkflowCommands(p.Stdout))
		p.Stderr = opts.Scope.Mask(fixtures.StripWorkflowCommands(p.Stderr))
		if e.RecordStdout {
			p.Stdout = ""
		}
		result.CommandDuration = p.Duration
		pid = p.PID
		if p.PID > 0 {
			if err := fixtures.ReportProcess(ctx, p.PID); err != nil {
				return result.Errorf(err, "report command process")
			}
		}
	}
	profileErr := command.collectProfiles(ctx, &result, opts.Traces, pid)
	return evaluateExec(result, p, execEvaluationOptions(ctx, result.Test, opts), profileErr)
}

func (command execCommand) collectProfiles(ctx context.Context, result *fixtures.FixtureResult, traces *fixtures.FixtureTraces, pid int) error {
	profiles := command.profiles
	if profiles == nil {
		return nil
	}
	var profileErr error
	if len(profiles.Paths) > 0 {
		profileErr = ingestGoProfiles(ctx, traces, profiles, pid)
	}
	sqlPath := filepath.Join(profiles.Root, "sqlprofile.jsonl")
	if info, err := os.Lstat(sqlPath); err == nil {
		if !info.Mode().IsRegular() {
			profileErr = errors.Join(profileErr, fmt.Errorf("SQL profile %s is not a regular file", sqlPath))
		} else {
			result.SQLProfile, err = fixtures.ReadSQLProfile(sqlPath)
			profileErr = errors.Join(profileErr, err)
		}
	} else if !os.IsNotExist(err) {
		profileErr = errors.Join(profileErr, fmt.Errorf("inspect SQL profile %s: %w", sqlPath, err))
	}
	return profileErr
}

func execEvaluationOptions(ctx context.Context, fixture fixtures.FixtureTest, opts fixtures.RunOptions) fixtures.EvaluateOptions {
	// A markdown command's traces are collected here rather than by the runner
	// because the CEL roots — one per armed trace, named by its kind — have to
	// exist before Evaluate runs its expression; the runner lands the same
	// harvest on the result. A typed exec step may be re-run by its wait, so
	// its traces end only once it is done, and its `cel:` reads them.
	evaluate := fixtures.EvaluateOptions{SourceDir: fixture.SourceDir, UpdateGolden: opts.UpdateGolden}
	if fixture.Step == nil {
		evaluate.CELVars = maps.Clone(opts.Traces.Collect(ctx).CELVars)
	}
	// The change under review, as the CEL root `changed_files`, so a fixture that
	// only makes sense against particular files can say so; absent, not empty,
	// when the verification is not scoped to a change.
	if len(opts.Changed) > 0 {
		if evaluate.CELVars == nil {
			evaluate.CELVars = map[string]any{}
		}
		evaluate.CELVars["changed_files"] = opts.Changed
	}
	return evaluate
}

func evaluateExec(result fixtures.FixtureResult, p *clickyExec.ExecResult, evaluate fixtures.EvaluateOptions, profileErr error) fixtures.FixtureResult {
	// Deliberately fixture.SourceDir, not execBase: `@golden` files belong next
	// to the markdown that asserts them. A worktree is disposable, so writing
	// an updated golden into one would discard it on cleanup. The command moves;
	// its expectations do not.
	if err := processError(p); err != nil {
		if p != nil {
			result.Stdout = p.Stdout
			result.Stderr = p.Stderr
			result.ExitCode = p.ExitCode
			if p.Command != "" {
				if len(p.Args) > 0 {
					result.Command = p.Command + " " + strings.Join(p.Args, " ")
				} else {
					result.Command = p.Command
				}
			}
		}
		return result.Errorf(errors.Join(err, profileErr), "command execution failed")
	}
	evaluated := result.Test.Expected.Evaluate(result, *p, evaluate)
	evaluated.SQLProfile = result.SQLProfile
	if profileErr != nil {
		if evaluated.Error != "" {
			evaluated.Error += "; " + profileErr.Error()
		} else {
			evaluated = evaluated.Failf("%v", profileErr)
		}
	}
	return evaluated
}

// stringEnv renders a fixture's env values as the strings a process takes.
func stringEnv(env map[string]any) map[string]string {
	out := make(map[string]string, len(env))
	for key, value := range env {
		out[key] = fmt.Sprintf("%v", value)
	}
	return out
}

// ptyWidth and ptyHeight are the terminal a fixture sees when it does not say.
// A size is mandatory: the previous implementation started a 0x0 PTY, which
// makes a CLI that queries its width fall back to a default that has nothing to
// do with what the fixture asserts.
const (
	ptyWidth  = 120
	ptyHeight = 40
)

// processError reports a command that did not start, or that was stopped: by
// its context, its runtime timeout or a resource limit. A stopped command may
// still exit 0, so its exit code says nothing. Ordinary non-zero exits stay
// with Evaluate so fixtures can still assert them.
func processError(p *clickyExec.ExecResult) error {
	if p == nil {
		return fmt.Errorf("command produced no result")
	}
	if p.Error == nil {
		return nil
	}
	var exit *osExec.ExitError
	// clicky replaces the exit error of a shell that could not run its command.
	shellFailure := p.ExitCode == 126 || p.ExitCode == 127
	if p.PID != 0 && (errors.As(p.Error, &exit) || shellFailure) {
		return nil
	}
	return p.Error
}

// ptyRun is one command run under a pseudo-terminal: the fixture's command,
// where and with which environment it runs, the terminal trace its output
// feeds, nil when none is armed, and the stream its output is copied to as it
// is read, nil for none.
type ptyRun struct {
	exec     fixtures.ExecFixtureBase
	workDir  string
	env      map[string]string
	terminal *fixtures.TerminalTrace
	runtime  processruntime.Options
	output   io.Writer
}

// runWithPTY runs the command under a pseudo-terminal, of the terminal trace's
// size when one is armed. The trace is fed the output as it is read, told the
// size and how the command exited, and closed, which ends its capture; a feed
// that fails fails the command.
func runWithPTY(ctx context.Context, run ptyRun) *clickyExec.ExecResult {
	// Invoke the configured executable directly so shells like bash/sh don't
	// get double-wrapped (`bash -c "bash -c '<script>'"` mis-parses: the
	// outer shell treats the inner `bash` as the script and the rest as
	// positional args — the command never runs and we get the target
	// program's help banner instead).
	opts := fixtures.CaptureOptions{
		Runtime: run.runtime, Context: ctx, Dir: run.workDir,
		Command: append([]string{run.exec.Exec}, run.exec.Args...),
		Width:   ptyWidth, Height: ptyHeight, BaseEnv: run.env, Input: run.exec.Input,
	}
	for k, v := range run.exec.Env {
		opts.Env = append(opts.Env, fmt.Sprintf("%s=%v", k, v))
	}
	now := time.Now()
	failed := func(err error) *clickyExec.ExecResult {
		return &clickyExec.ExecResult{ExitCode: -1, Error: err, Started: &now, Command: run.exec.Exec, Args: run.exec.Args}
	}
	var feed io.WriteCloser
	if run.terminal != nil {
		opts.Width, opts.Height = run.terminal.Width, run.terminal.Height
		var err error
		if feed, err = startTerminalFeed(*run.terminal); err != nil {
			return failed(err)
		}
		opts.Output = feed
	}
	if run.output != nil {
		// The feed goes first: a failed feed fails the command, the step's
		// stream never fails a write.
		opts.Output = run.output
		if feed != nil {
			opts.Output = io.MultiWriter(feed, run.output)
		}
	}
	capture, err := fixtures.CaptureANSI(opts)
	if err != nil {
		return failed(errors.Join(fmt.Errorf("failed to start PTY: %w", err), closeTerminalFeed(run.terminal, feed, -1)))
	}

	// PTY merges stdout+stderr into a single byte stream; there is no way
	// to separate them at the consumer. Assign the full capture to Stdout
	// only and leave Stderr empty so that CEL expressions (which build
	// `combined := stdout + stderr`) see the stream once, not twice.
	result := &clickyExec.ExecResult{
		Stdout:   capture.Raw(),
		ExitCode: capture.ExitCode,
		Started:  &now,
		Duration: time.Duration(capture.DurationMs) * time.Millisecond,
		Command:  run.exec.Exec,
		Args:     run.exec.Args,
	}
	result.Error = errors.Join(ctx.Err(), capture.TimeoutError(), closeTerminalFeed(run.terminal, feed, capture.ExitCode))
	return result
}

// startTerminalFeed tells the terminal trace the PTY's size and returns the
// writer its output is copied into.
func startTerminalFeed(trace fixtures.TerminalTrace) (io.WriteCloser, error) {
	if err := terminal.Resize(trace.Stream, trace.Width, trace.Height); err != nil {
		return nil, fmt.Errorf("terminal trace: %w", err)
	}
	feed, err := terminal.Writer(trace.Stream)
	if err != nil {
		return nil, fmt.Errorf("terminal trace: %w", err)
	}
	return feed, nil
}

// closeTerminalFeed records how the command exited and closes the feed,
// which ends the terminal capture; nothing when no terminal is traced.
func closeTerminalFeed(trace *fixtures.TerminalTrace, feed io.WriteCloser, exitCode int) error {
	if feed == nil {
		return nil
	}
	if err := terminal.SetExitCode(trace.Stream, exitCode); err != nil {
		return errors.Join(fmt.Errorf("terminal trace: %w", err), feed.Close())
	}
	if err := feed.Close(); err != nil {
		return fmt.Errorf("terminal trace: %w", err)
	}
	trace.Fed = true
	return nil
}

// ResolveWorkDir determines the working directory for fixture execution.
// Priority: test-level CWD > file-level frontmatter CWD > prepared setup cwd >
// SourceDir > opts.WorkDir. Relative CWD paths are resolved from the prepared
// setup's directory when the file declared one, otherwise from SourceDir (the
// fixture file's location) or opts.WorkDir.
func ResolveWorkDir(fixture fixtures.FixtureTest, opts fixtures.RunOptions) string {
	baseDir := opts.Setup.Dir(ResolveSourceDir(fixture, opts))

	// Get the merged CWD (file-level frontmatter + test-level override)
	cwd := fixture.ExecBase().CWD
	result := ResolveWorkDirFromCWD(cwd, baseDir, opts)
	logger.V(4).Infof("ResolveWorkDir: opts.WorkDir=%s sourceDir=%s cwd=%s → %s", opts.WorkDir, fixture.SourceDir, cwd, result)
	return result
}

func ResolveSourceDir(fixture fixtures.FixtureTest, opts fixtures.RunOptions) string {
	baseDir := opts.WorkDir
	if fixture.SourceDir != "" {
		baseDir = fixture.SourceDir
	}
	if baseDir == "" {
		baseDir, _ = os.Getwd()
	}
	return baseDir
}

func ResolveWorkDirFromCWD(cwd, baseDir string, opts fixtures.RunOptions) string {
	var result string
	if cwd == "" || cwd == "." {
		result = baseDir
	} else if filepath.IsAbs(cwd) {
		result = cwd
	} else {
		result = filepath.Join(baseDir, cwd)
	}
	logger.V(4).Infof("ResolveWorkDir: opts.WorkDir=%s baseDir=%s cwd=%s → %s", opts.WorkDir, baseDir, cwd, result)
	return result
}

func templateString(value string, data map[string]any) (string, error) {
	value = fixtures.ExpandVars(value, data)
	return fixtures.RenderGoTemplate(value, data)
}

func findGoModRoot(path string) string {
	dir := path
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		dir = filepath.Dir(path)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			if abs, err := filepath.Abs(dir); err == nil {
				return abs
			}
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}
