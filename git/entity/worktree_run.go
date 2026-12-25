package entity

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"github.com/flanksource/clicky/entity"
	cexec "github.com/flanksource/clicky/exec"
	clickytask "github.com/flanksource/clicky/task"
)

// TestOptions are `worktree test`'s parameters: the dashboard's test action
// options (schemas/test.schema.json), passed to `gavel test` as its own flags.
type TestOptions struct {
	Paths        []string `flag:"paths" positional:"true" help:"Package paths to test; empty discovers every package"`
	Frameworks   []string `flag:"framework" help:"Select one or more frameworks (go, ginkgo, jest, vitest, playwright)"`
	Changed      bool     `flag:"changed" help:"Run the tests affected by local edits"`
	Since        string   `flag:"since" help:"Select changes since a ref's merge-base plus local edits"`
	ChangedFiles []string `flag:"changed-files" help:"Select the tests affected by these worktree-relative files"`
	Recursive    bool     `flag:"recursive" default:"true" help:"Discover test packages below each path"`
	Ignore       []string `flag:"ignore" help:"Glob patterns for packages and paths to exclude"`
	Tags         []string `flag:"tags" help:"Go build tags"`
	Lint         bool     `flag:"lint" help:"Run linters alongside tests"`
	Cache        bool     `flag:"cache" help:"Skip unchanged packages that passed the previous run"`
	Fixtures     bool     `flag:"fixtures" help:"Discover and run fixtures alongside tests"`
	Bench        string   `flag:"bench" help:"Run Go benchmarks matching this regex"`
	ExtraArgs    []string `flag:"extra-args" help:"Additional arguments passed to every selected test runner"`
	Timeout      string   `flag:"timeout" help:"Wall-clock deadline for the whole run (e.g. 20m)"`
	TestTimeout  string   `flag:"test-timeout" help:"Per-test-package deadline"`
	ShowPassed   bool     `flag:"show-passed" help:"Include passing tests in the report"`
	DryRun       bool     `flag:"dry-run" help:"Show the planned test commands without running them"`
}

func (TestOptions) ClickyActionFlags() {}

// LintOptions are `worktree lint`'s parameters: the dashboard's lint action
// options (schemas/lint.schema.json), passed to `gavel lint` as its own flags.
type LintOptions struct {
	Files        []string `flag:"files" positional:"true" help:"Worktree-relative paths to lint; empty lints the whole worktree"`
	Linters      []string `flag:"linters" help:"Only run the named linters"`
	Changed      bool     `flag:"changed" help:"Lint local staged, unstaged and untracked files"`
	Since        string   `flag:"since" help:"Select changes since a ref's merge-base plus local edits"`
	ChangedFiles []string `flag:"changed-files" help:"Explicit changed files"`
	Ignore       []string `flag:"ignore" help:"Glob patterns to exclude from linting"`
	Exclude      []string `flag:"exclude" help:"Exclude rule IDs or * patterns, optionally source:rule"`
	Tags         []string `flag:"tags" help:"Go build tags for golangci-lint"`
	Timeout      string   `flag:"timeout" help:"Timeout per linter"`
	NoCache      bool     `flag:"no-lint-cache" help:"Re-check every input instead of reusing cached results"`
	Summary      bool     `flag:"summary" help:"Group the output by linter and rule"`
	DryRun       bool     `flag:"dry-run" help:"Print the linter commands without running them"`
}

func (LintOptions) ClickyActionFlags() {}

// RunResult is a finished `gavel test`/`gavel lint` run: its exit code and the
// tail of its output. TaskID is the clicky task the run was, which the
// dashboard follows on its task API.
type RunResult struct {
	entity.TaskHandle
	Action   string   `json:"action"`
	Worktree string   `json:"worktree"`
	Args     []string `json:"args"`
	ExitCode int      `json:"exitCode"`
	Passed   bool     `json:"passed"`
	Output   string   `json:"output"`
}

// gavelExecutable is the binary test and lint run as. They run in a subprocess
// so a run inside `gavel serve` never touches the server's process state:
// signal handlers, output capture, the global task list or its exit code.
var gavelExecutable = os.Executable

// runOutputTail caps the output a RunResult carries.
const runOutputTail = 16 * 1024

func worktreeRunActions() []entity.EntityAction {
	additive := false
	hints := entity.MCPToolHints{Group: "Verify", DestructiveHint: &additive}
	return []entity.EntityAction{
		entity.TypedActionWithContext("test", TestOptions{}, func(ctx context.Context, id string, opts TestOptions) (RunResult, error) {
			return runGavel(ctx, id, "test", opts)
		}).WithShort("Run the worktree's tests in a gavel subprocess").WithMethod("POST").WithToolHints(hints),
		entity.TypedActionWithContext("lint", LintOptions{}, func(ctx context.Context, id string, opts LintOptions) (RunResult, error) {
			return runGavel(ctx, id, "lint", opts)
		}).WithShort("Run the worktree's linters in a gavel subprocess").WithMethod("POST").WithToolHints(hints),
	}
}

// runGavel runs `gavel <action> <opts>` in the worktree id names, as a clicky
// task, and waits for it. A non-zero exit is an error carrying the result.
func runGavel(ctx context.Context, id, action string, opts any) (RunResult, error) {
	wt, err := worktreeOf(ctx, id)
	if err != nil {
		return RunResult{}, err
	}
	args, err := subprocessArgs(opts)
	if err != nil {
		return RunResult{}, err
	}
	if err := RequireHumanForHostConfig(ctx, wt.Path, action); err != nil {
		return RunResult{}, err
	}
	executable, err := gavelExecutable()
	if err != nil {
		return RunResult{}, fmt.Errorf("resolve the gavel executable: %w", err)
	}
	output := &lockedBuffer{}
	task := cexec.NewExec(executable, append([]string{action}, args...)...).WithCwd(wt.Path).Stream(output, output).
		RunAsTask("gavel "+action+" "+wt.Path, clickytask.WithContext(ctx),
			clickytask.WithRetryConfig(clickytask.RetryConfig{Retryable: func(error) bool { return false }}))
	exec, runErr := task.GetResult()
	result := RunResult{
		TaskHandle: entity.TaskHandle{TaskID: task.ID()}, Action: action, Worktree: wt.Path, Args: args,
		ExitCode: exec.ExitCode, Passed: runErr == nil && exec.ExitCode == 0, Output: output.tail(runOutputTail),
	}
	if runErr != nil {
		return result, fmt.Errorf("gavel %s in %s: %w", action, wt.Path, runErr)
	}
	if exec.ExitCode != 0 {
		return result, fmt.Errorf("gavel %s in %s exited %d", action, wt.Path, exec.ExitCode)
	}
	return result, nil
}

// subprocessArgs renders an options struct as the command line its `flag`
// tags name: every bool explicitly, other values when set, and the
// `positional` field's values last.
func subprocessArgs(opts any) ([]string, error) {
	value := reflect.ValueOf(opts)
	var args, positional []string
	for i := range value.NumField() {
		field, fieldValue := value.Type().Field(i), value.Field(i)
		name := field.Tag.Get("flag")
		switch {
		case field.Tag.Get("positional") == "true":
			positional = fieldValue.Interface().([]string)
		case fieldValue.Kind() == reflect.Bool:
			args = append(args, "--"+name+"="+strconv.FormatBool(fieldValue.Bool()))
		case fieldValue.Kind() == reflect.String && fieldValue.String() != "":
			args = append(args, "--"+name+"="+fieldValue.String())
		case fieldValue.Kind() == reflect.Slice && fieldValue.Type().Elem().Kind() == reflect.String:
			for _, item := range fieldValue.Interface().([]string) {
				args = append(args, "--"+name+"="+item)
			}
		case fieldValue.Kind() != reflect.String:
			return nil, fmt.Errorf("option %s has unsupported kind %s", field.Name, fieldValue.Kind())
		}
	}
	for _, path := range positional {
		if !filepath.IsLocal(path) || strings.HasPrefix(path, "-") {
			return nil, fmt.Errorf("path %q must be relative to the worktree and stay inside it", path)
		}
	}
	return append(args, positional...), nil
}

// lockedBuffer collects a subprocess's interleaved stdout and stderr.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) tail(limit int) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := b.buf.Bytes()
	if len(out) > limit {
		out = out[len(out)-limit:]
	}
	return string(out)
}
