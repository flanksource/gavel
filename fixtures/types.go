package fixtures

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	captainapi "github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/clicky/task"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/fixtures/records"
	"github.com/flanksource/gavel/processruntime"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/utils"
)

// FixtureTest represents a single test case parsed from a markdown table.
// It contains the test definition including commands, queries, expected results,
// and environment configuration from both the table and file front-matter.
type FixtureTest struct {
	FrontMatter     `json:"frontmatter,omitempty"`
	ExecFixtureBase `json:",inline"`

	// Name of the test to be displayed in reports
	Name string `json:"name,omitempty"`
	// The working directory for executing the test
	SourceDir string       `json:"source_dir,omitempty"`
	Query     string       `json:"query,omitempty"`
	Expected  Expectations `json:"expected,omitempty"`

	// AIStep, when set, makes this an AI-prompt verification step: the agent
	// reviews the scope diff against the document's acceptance-criteria checklist
	// and returns a structured verify result. See fixtures/aistep.go.
	AIStep *AIStepSpec `json:"ai_step,omitempty"`

	// RunnerStep, when set, makes this a `yaml test` / `yaml lint` fence: the raw
	// YAML body is unmarshalled onto testrunner.RunOptions / lint.Options and the
	// engine is run. Dispatched to the `test` / `lint` kind (registered by
	// fixtures/types, which can import the engines without a cycle).
	RunnerStep *RunnerStepSpec `json:"runner_step,omitempty"`

	// Step is the typed step of a YAML/JSON fixture document: its kind, envelope
	// (id, cel, export, wait, retry, …) and kind-specific config. Markdown nodes
	// leave it nil; their kind is derived by KindName.
	Step *StepSpec `json:"step,omitempty"`

	// Per-test overrides for skip conditions (override file-level FrontMatter values)
	TestOS   string `json:"test_os,omitempty"`
	TestArch string `json:"test_arch,omitempty"`
	TestSkip string `json:"test_skip,omitempty"`
	// If is a markdown node's `if:` gate (an `If` column, a code-block
	// `if:` key), lowered onto its StepSpec like a typed step's.
	If string `json:"if,omitempty"`

	TemplateVars map[string]any           `json:"template_vars,omitempty"` // Template variables (.file, .filename, .dir)
	TempFiles    map[string]*TempFileInfo `json:"temp_files,omitempty"`
}

func NewFixtureTest(opts RunOptions) (*FixtureTest, error) {

	f := FixtureTest{
		TemplateVars: map[string]any{
			"executablePath": opts.ExecutablePath,
			"workDir":        opts.WorkDir,
		},
		TempFiles: map[string]*TempFileInfo{},
	}

	// Create temp files if needed

	if tempFileData, ok := opts.ExtraArgs["temp_files"].(map[string]interface{}); ok {
		for name, content := range tempFileData {
			tempFile, err := createTempFile(name, fmt.Sprint(content))
			if err != nil {
				return nil, fmt.Errorf("failed to create temp file for fixture: %w", err)
			}

			f.TempFiles[name] = tempFile

		}
	}
	return &f, nil
}

func (f *FixtureTest) Cleanup() {
	for _, tempFile := range f.TempFiles {
		defer os.Remove(tempFile.Path)
	}
}

func (fixture FixtureTest) AsMap() map[string]any {
	m := map[string]any{
		"name":         fixture.Name,
		"sourceDir":    fixture.SourceDir,
		"query":        fixture.Query,
		"expectations": fixture.Expected,
	}
	for k, v := range fixture.ExecBase().AsMap() {
		m[k] = v
	}
	// Global defaults from frontmatter metadata (lowest priority)
	for k, v := range fixture.Metadata {
		m[k] = v
	}
	// Custom columns from table Properties (overrides metadata)
	for k, v := range fixture.Expected.Properties {
		m[k] = v
	}
	for k, v := range fixture.TemplateVars {
		m[k] = v
	}
	return m
}

func (fixture FixtureTest) String() string {
	return fixture.Pretty().String()
}

func (fixture FixtureTest) ExecBase() ExecFixtureBase {
	return fixture.FrontMatter.MergeInto(fixture.ExecFixtureBase)
}

// IsAIStep reports whether this fixture runs an AI verification prompt instead of
// a shell/query step.
func (fixture FixtureTest) IsAIStep() bool {
	return fixture.AIStep != nil
}

// KindName is the registered Kind this fixture dispatches to: a YAML/JSON
// step's declared kind, or the kind a markdown node lowers to — `ai` for an AI
// step, `test`/`lint` for a runner fence, `query` for a query row, `exec` for
// anything with a command. Empty when the node declares nothing runnable.
func (fixture FixtureTest) KindName() string {
	switch {
	case fixture.Step != nil:
		return fixture.Step.Kind
	case fixture.IsAIStep():
		return "ai"
	case fixture.RunnerStep != nil:
		return fixture.RunnerStep.Kind
	case fixture.Query != "":
		return "query"
	case !fixture.IsEmpty():
		return "exec"
	default:
		return ""
	}
}

// StepSpec is the step envelope this fixture runs under: the YAML/JSON step
// itself, or a bare `{kind}` envelope for a markdown node.
func (fixture FixtureTest) StepSpec() StepSpec {
	if fixture.Step != nil {
		return *fixture.Step
	}
	return StepSpec{Kind: fixture.KindName(), If: fixture.If, Hooks: fixture.Hooks}
}

// RunnerStepKind identifies which engine a RunnerStep drives.
const (
	RunnerKindTest = "test"
	RunnerKindLint = "lint"
)

// RunnerStepSpec carries a parsed `yaml test` / `yaml lint` fixture step. Kind
// selects the engine; Config is the raw YAML body of the fence, unmarshalled by
// the runner hook onto the engine's own options struct (testrunner.RunOptions or
// lint.Options) so every CLI option is available as a YAML key.
type RunnerStepSpec struct {
	Kind   string `json:"kind"`   // "test" | "lint"
	Config string `json:"config"` // raw YAML body of the fence
}

// IsRunnerStep reports whether this fixture runs the test/lint engine.
func (fixture FixtureTest) IsRunnerStep() bool {
	return fixture.RunnerStep != nil
}

// IsTestStep reports whether this fixture runs the test engine (`yaml test`).
func (fixture FixtureTest) IsTestStep() bool {
	return fixture.RunnerStep != nil && fixture.RunnerStep.Kind == RunnerKindTest
}

// IsLintStep reports whether this fixture runs the lint engine (`yaml lint`).
func (fixture FixtureTest) IsLintStep() bool {
	return fixture.RunnerStep != nil && fixture.RunnerStep.Kind == RunnerKindLint
}

func (fixture FixtureTest) Pretty() api.Text {
	return clicky.Text(fixture.Name, "italic text-orange-500")
}

// ShouldSkip checks per-test overrides first, then falls back to file-level FrontMatter.
func (fixture FixtureTest) ShouldSkip(opts RunOptions) (string, error) {
	os := fixture.TestOS
	if os == "" {
		os = fixture.OS
	}
	arch := fixture.TestArch
	if arch == "" {
		arch = fixture.Arch
	}
	skip := fixture.TestSkip
	if skip == "" {
		skip = fixture.Skip
	}

	fm := FrontMatter{OS: os, Arch: arch, Skip: skip}
	return fm.ShouldSkip(opts)
}

type ExecFixtureBase struct {
	// Build command to run before tests
	Build string `yaml:"build,omitempty" json:"build,omitempty"`
	// Daemon command to run in the background after build, before tests.
	// Supports {{.port}} template for a free port. Terminated after all tests complete.
	Daemon string `yaml:"daemon,omitempty" json:"daemon,omitempty"`
	// Exec command to run for each test, can be overridden per test, defaults to running bash -c
	Exec string `yaml:"exec,omitempty" json:"exec,omitempty"`
	// Args are the base arguments to pass to the command
	Args []string `yaml:"args,omitempty" json:"args,omitempty"`
	// LiteralArgs holds the positions of already resolved $file and $cel inputs.
	LiteralArgs map[int]bool `yaml:"-" json:"-"`
	// Env defines environment variables for the tests
	Env map[string]any `yaml:"env,omitempty" json:"env,omitempty"`
	// Working directory for executing tests
	CWD string `yaml:"cwd,omitempty" json:"cwd,omitempty"`
	// Terminal mode: "pty" to allocate a pseudo-terminal, "" for piped (default)
	Terminal string `yaml:"terminal,omitempty" json:"terminal,omitempty"`
	// Input scripts a pty session: wait for each expectation, then type.
	Input []PTYInput `yaml:"input,omitempty" json:"input,omitempty"`
	// Stdin is piped to the command's standard input as written: never templated
	// again, and not available with a pty, which has no separate stdin.
	Stdin string `yaml:"stdin,omitempty" json:"stdin,omitempty"`
	// Traces declares the commons-db traces armed around this fixture — a
	// recording proxy for its children, its terminal, its SQL. Nil declares
	// none and leaves the run-wide --traces default in force; an empty list
	// opts out of it.
	Traces     *TraceSpecs                `yaml:"traces,omitempty" json:"traces,omitempty"`
	GoProfiles map[string]GoProfileOutput `yaml:"goProfiles,omitempty" json:"go_profiles,omitempty"`
}

type GoProfileOutput struct {
	File      string   `yaml:"file,omitempty" json:"file,omitempty"`
	Directory string   `yaml:"directory,omitempty" json:"directory,omitempty"`
	Args      []string `yaml:"args,omitempty" json:"args,omitempty"`
	Env       string   `yaml:"env,omitempty" json:"env,omitempty"`
}

func relativePath(path string) string {
	wd, _ := os.Getwd()
	rel, _ := filepath.Rel(wd, path)
	if rel == "." {
		return ""
	}
	return rel
}

func (e ExecFixtureBase) Pretty() api.Text {
	t := clicky.Text(e.Exec, "font-bold").Append(strings.Join(e.Args, " "), "wrap-space")
	if len(e.Env) > 0 {
		t = t.Append(" ").Append(clicky.Map(e.Env))
	}
	rel := relativePath(e.CWD)
	if rel != "" {
		t = t.Append(fmt.Sprintf(" (cwd: %s)", rel), "text-yellow-600")
	}

	return t
}

func (e ExecFixtureBase) IsEmpty() bool {
	return e.Exec == "" && e.Build == "" && e.Daemon == "" && len(e.Args) == 0
}

// CommandTemplate is what an exec base is rendered against.
type CommandTemplate struct {
	// Data are the template variables.
	Data map[string]any
	// Env is the environment the command runs with.
	Env map[string]string
	// Rendered leaves templates alone: a typed step's were rendered with the
	// step, and what looks like one now is a value.
	Rendered bool
}

// Render renders the templates in text.
func (t CommandTemplate) Render(text string) (string, error) {
	if t.Rendered {
		return text, nil
	}
	return RenderGoTemplate(text, t.Data)
}

// Template renders the exec base. `$VAR` expands (see commandVars) in the
// command and arguments of a program that is run directly, and an unknown
// variable is left as written. In text that a shell runs it is the shell's to
// expand: scripts is that text as written, whose ShellVars the shell needs in
// its environment.
func (e ExecFixtureBase) Template(t CommandTemplate) (_ ExecFixtureBase, scripts string, err error) {
	data := t.Data
	logger.V(5).Infof("Template data keys: %v", sortedKeys(data))

	vars := e.commandVars(t)
	orig := e
	origArgs := make([]string, len(e.Args))
	copy(origArgs, e.Args)

	command, err := t.Render(ExpandVars(e.Exec, vars))
	if err != nil {
		return ExecFixtureBase{}, "", err
	}
	inShell, script := e.inShell(command), scriptArg(command, e.Args)
	switch {
	case inShell:
		scripts = strings.Join(append([]string{e.Exec}, e.Args...), "\n")
		if e.Exec, err = t.Render(e.Exec); err != nil {
			return ExecFixtureBase{}, "", err
		}
	case script != noScript:
		scripts, e.Exec = e.Args[script], command
	default:
		e.Exec = command
	}

	e.Build = ExpandVars(e.Build, data)
	if e.Build, err = t.Render(e.Build); err != nil {
		return ExecFixtureBase{}, "", err
	}

	e.Daemon = ExpandVars(e.Daemon, data)
	if e.Daemon, err = t.Render(e.Daemon); err != nil {
		return ExecFixtureBase{}, "", err
	}

	e.CWD = ExpandVars(e.CWD, data)

	// Deep copy Args to avoid mutating the shared frontmatter slice
	args := make([]string, len(e.Args))
	copy(args, e.Args)
	e.Args = args

	for i := range e.Args {
		if e.LiteralArgs[i] {
			if inShell {
				e.Args[i] = utils.ShellQuote(e.Args[i])
			}
			continue
		}
		switch {
		case inShell || i == script:
		case i == 1 && e.Args[0] == "-c":
			// It may be code, which sets the variables it reads.
			e.Args[i] = ExpandVars(e.Args[i], data)
		default:
			e.Args[i] = ExpandVars(e.Args[i], vars)
		}
		if e.Args[i], err = t.Render(e.Args[i]); err != nil {
			return ExecFixtureBase{}, "", err
		}
	}

	// Log a single consolidated summary of all changed fields
	if logger.IsLevelEnabled(4) {
		var changes []string
		if e.Exec != orig.Exec {
			changes = append(changes, fmt.Sprintf("exec: %q→%q", orig.Exec, e.Exec))
		}
		if e.Build != orig.Build {
			changes = append(changes, fmt.Sprintf("build: %q→%q", orig.Build, e.Build))
		}
		if e.Daemon != orig.Daemon {
			changes = append(changes, fmt.Sprintf("daemon: %q→%q", orig.Daemon, e.Daemon))
		}
		if e.CWD != orig.CWD {
			changes = append(changes, fmt.Sprintf("cwd: %q→%q", orig.CWD, e.CWD))
		}
		for i, a := range e.Args {
			if i < len(origArgs) && a != origArgs[i] {
				changes = append(changes, fmt.Sprintf("args[%d]: %q→%q", i, origArgs[i], a))
			}
		}
		if len(changes) > 0 {
			logger.V(4).Infof("Template: %s", strings.Join(changes, ", "))
		}
	}

	return e, scripts, nil
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func (e ExecFixtureBase) AsMap() map[string]string {
	envMap := map[string]string{}
	if e.CWD != "" {
		envMap["CWD"] = e.CWD
	}
	if e.Build != "" {
		envMap["BUILD"] = e.Build
	}
	if e.Daemon != "" {
		envMap["DAEMON"] = e.Daemon
	}
	if e.Exec != "" {
		envMap["EXEC"] = e.Exec
	}
	if e.Terminal != "" {
		envMap["TERMINAL"] = e.Terminal
	}
	for k, v := range literalEnv(e.Env) {
		envMap[k] = fmt.Sprintf("%v", v)
	}
	return envMap
}

func (e ExecFixtureBase) String() string {
	return e.Pretty().String()
}

func (e ExecFixtureBase) MergeInto(other ExecFixtureBase) ExecFixtureBase {
	merged := e
	if other.Build != "" {
		merged.Build = other.Build
	}
	if other.Daemon != "" {
		merged.Daemon = other.Daemon
	}
	if other.Exec != "" {
		merged.Exec = other.Exec
	}
	if other.CWD != "" {
		merged.CWD = other.CWD
	}
	if len(other.Args) > 0 {
		merged.Args = other.Args
		merged.LiteralArgs = other.LiteralArgs
	}
	// A copy: e.Env is the file's (or document's) env, shared by every test in
	// it, and the merged map is filled per test.
	merged.Env = make(map[string]any)
	for k, v := range e.Env {
		merged.Env[k] = v
	}
	for k, v := range other.Env {
		merged.Env[k] = v
	}

	if other.Terminal != "" {
		merged.Terminal = other.Terminal
	}
	if len(other.Input) > 0 {
		merged.Input = other.Input
	}
	if other.Stdin != "" {
		merged.Stdin = other.Stdin
	}

	// A per-test `traces:` replaces the file's wholesale rather than unioning
	// with it, matching args/exec above — otherwise `traces: []` would have no
	// way to opt one test out.
	if other.Traces != nil {
		merged.Traces = other.Traces
	}
	if other.GoProfiles != nil {
		merged.GoProfiles = other.GoProfiles
	}

	if merged.Exec == "" {
		merged.Exec = "bash"
	}

	return merged
}

// FrontMatter represents the YAML front-matter section in markdown fixture files.
// It defines global configuration for all tests in the file including build commands,
// environment variables, and execution settings.
type FrontMatter struct {
	ExecFixtureBase `yaml:",inline" json:",inline"`

	Files string `yaml:"files,omitempty" json:"files,omitempty"` // Glob pattern to match files

	// CodeBlocks specifies which code block languages to execute (defaults to ["bash"])
	CodeBlocks []string `yaml:"codeBlocks,omitempty" json:"codeBlocks,omitempty"`

	// Total timeout for test execution
	Timeout *time.Duration `yaml:"timeout,omitempty" json:"timeout,omitempty"`

	// OS constrains the fixture to specific operating systems (e.g. "linux", "darwin").
	// Prefix with "!" to negate (e.g. "!darwin" runs on everything except macOS).
	OS string `yaml:"os,omitempty" json:"os,omitempty"`

	// Arch constrains the fixture to specific architectures (e.g. "amd64", "arm64").
	Arch string `yaml:"arch,omitempty" json:"arch,omitempty"`

	// Skip is a bash command; if it exits 0 (true), the fixture is skipped.
	Skip string `yaml:"skip,omitempty" json:"skip,omitempty"`

	// AI configures the captain agent for an AI verification step (its presence
	// marks the file as an AI fixture). Verify carries scope/threshold/check
	// overrides for that step. Both are nil for ordinary exec/query fixtures.
	AI     *FixtureAIConfig     `yaml:"ai,omitempty" json:"ai,omitempty"`
	Verify *FixtureVerifyConfig `yaml:"verify,omitempty" json:"verify,omitempty"`

	// Setup declares the environment every test in this file runs against —
	// dotenv files, env vars, cloud/k8s connections, and a git checkout that can
	// relocate the run into an isolated worktree. It is prepared once per file
	// before `build:` and torn down after the file's last test, so the tests in a
	// file share one prepared tree rather than getting one each.
	//
	// File-level only: there is deliberately no per-test override (Setup is not on
	// ExecFixtureBase), and the per-test frontmatter parser rejects it rather than
	// dropping it silently.
	Setup *SetupSpec `yaml:"setup,omitempty" json:"setup,omitempty"`

	// Params is the JSON Schema of the run's parameters, lowered to a leading
	// `params` form step (ParamsStepID). File-level only.
	Params map[string]any `yaml:"params,omitempty" json:"params,omitempty"`

	// Connections declares the fixture's connections: a list of defaults (one
	// per connection type) or a map of named connections. File-level only.
	Connections *ConnectionSet `yaml:"connections,omitempty" json:"connections,omitempty"`

	// Records names the record store the file's query steps record into
	// (.gavel/records/<name>), reopened by every run, empty being the run's
	// own, and the row count a step's result reaches before it is recorded
	// (records.Threshold). File-level only.
	Records records.Spec `yaml:"records,omitempty" json:"records,omitzero"`

	// RunsOn is the remote runner every test of the file runs on (a YAML
	// document's `runsOn:`); a typed step's own runsOn overrides it.
	// File-level only.
	RunsOn string `yaml:"runsOn,omitempty" json:"runsOn,omitempty"`

	// Include lists partials merged under this file's front matter (after
	// ParseOptions.Includes). File-level only; consumed at parse.
	Include []string `yaml:"include,omitempty" json:"include,omitempty"`

	// Hooks are the step hooks of every row: the file's, merged by name over
	// its includes', until parsing lowers each row's own selected hooks here.
	Hooks []HookSpec `yaml:"hooks,omitempty" json:"hooks,omitempty"`

	// On is the events that start the file's runs, which the file's node holds
	// too (FixtureNode.On). File-level only.
	On *Triggers `yaml:"on,omitempty" json:"on,omitempty"`

	// Document is the YAML document the step belongs to as a node of its
	// file's DAG (id, needs, if, outputs, group); nil when it declares none.
	Document *DocumentSpec `yaml:"-" json:"document,omitempty"`

	Metadata map[string]interface{} `yaml:",inline" json:"metadata,omitempty"`
}

// EffectiveRunsOn is where the test runs: its typed step's runsOn, else the
// file's; empty or "local" is the host.
func (fixture FixtureTest) EffectiveRunsOn() string {
	if fixture.Step != nil && fixture.Step.RunsOn != "" {
		return fixture.Step.RunsOn
	}
	return fixture.RunsOn
}

// CleanMetadata removes keys from Metadata that match struct field yaml tags.
// This fixes a goccy/go-yaml bug where inline maps capture ALL fields.
func (f *FrontMatter) CleanMetadata() {
	if f.Metadata == nil {
		return
	}
	// Keys from ExecFixtureBase
	delete(f.Metadata, "build")
	delete(f.Metadata, "daemon")
	delete(f.Metadata, "exec")
	delete(f.Metadata, "args")
	delete(f.Metadata, "env")
	delete(f.Metadata, "cwd")
	delete(f.Metadata, "terminal")
	delete(f.Metadata, "traces")
	// Keys from FrontMatter itself
	delete(f.Metadata, "files")
	delete(f.Metadata, "codeBlocks")
	delete(f.Metadata, "timeout")
	delete(f.Metadata, "os")
	delete(f.Metadata, "arch")
	delete(f.Metadata, "skip")
	delete(f.Metadata, "ai")
	delete(f.Metadata, "verify")
	delete(f.Metadata, "setup")
	delete(f.Metadata, "params")
	delete(f.Metadata, "connections")
	delete(f.Metadata, "records")
	delete(f.Metadata, "runsOn")
	delete(f.Metadata, "include")
	delete(f.Metadata, "hooks")
	delete(f.Metadata, "on")
}

// ShouldSkip returns a non-empty reason string if the fixture should be skipped
// based on os, arch, or skip command constraints.
func (f *FrontMatter) ShouldSkip(opts RunOptions) (string, error) {
	if f.OS != "" {
		if strings.HasPrefix(f.OS, "!") {
			if runtime.GOOS == f.OS[1:] {
				return fmt.Sprintf("os %s excluded", runtime.GOOS), nil
			}
		} else if runtime.GOOS != f.OS {
			return fmt.Sprintf("requires os %s, got %s", f.OS, runtime.GOOS), nil
		}
	}

	if f.Arch != "" {
		if runtime.GOARCH != f.Arch {
			return fmt.Sprintf("requires arch %s, got %s", f.Arch, runtime.GOARCH), nil
		}
	}

	if f.Skip != "" {
		ctx := opts.Context
		if ctx == nil {
			ctx = context.Background()
		}
		command := processruntime.NewCommand(ctx, opts.ProcessRuntime, "bash", "-c", f.Skip)
		command.Dir = opts.WorkDir
		err := command.Run()
		if err == nil {
			return fmt.Sprintf("skip command returned true: %s", f.Skip), nil
		}
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			return "", fmt.Errorf("fixture skip command: %w", err)
		}
	}

	return "", nil
}

// TODO: Register custom renderer for status icons when clicky supports it
// For now, the pretty tags with color mapping should handle this

// Text is a type alias for api.Text used for rendering formatted text output.
type Text api.Text

// NodeType represents the type of fixture node in the hierarchical tree structure.
// It distinguishes between file-level, section-level, and individual test nodes.
type NodeType int

const (
	// FileNode represents a markdown file containing fixture tests.
	FileNode NodeType = iota
	// SectionNode represents a section or subsection within a fixture file.
	SectionNode
	// TestNode represents an individual test case within a section.
	TestNode
	// TableNode represents a markdown table containing row-based fixture tests.
	TableNode
)

func (nt NodeType) Pretty() api.Text {
	return clicky.Text(nt.String(), "text-gray-500")
}

// FixtureResult represents the outcome of executing a single fixture test.
// It contains core information, execution results, and metadata about the test run.
type FixtureResult struct {
	// Core fields
	Name            string          `json:"name" pretty:"label=Test Name,style=text-blue-600"`
	Type            string          `json:"type,omitempty" pretty:"label=Type,style=text-gray-500"`
	Status          task.Status     `json:"status,omitempty" `
	Duration        time.Duration   `json:"duration,omitempty" pretty:"label=Duration,style=text-yellow-600,omitempty"`
	CommandDuration time.Duration   `json:"command_duration,omitempty"`
	Profile         *FixtureProfile `json:"profile,omitempty"`
	SQLProfile      *SQLProfile     `json:"sql_profile,omitempty"`
	Test            FixtureTest     `json:"-"` // Only populated for Test nodes

	// Result data
	Error     string      `json:"error,omitempty" pretty:"label=Error,style=text-red-600,omitempty"`
	Expected  interface{} `json:"expected,omitempty" pretty:"label=Expected,omitempty"`
	Actual    interface{} `json:"actual,omitempty" pretty:"label=Actual,omitempty"`
	CELResult bool        `json:"cel_result,omitempty" pretty:"label=CEL Result,omitempty"`

	// CEL failure details
	CELExpression string         `json:"cel_expression,omitempty"`
	CELTrace      string         `json:"cel_trace,omitempty"`
	CELVars       map[string]any `json:"cel_vars,omitempty"`

	// Execution metadata
	Command string `json:"command,omitempty" pretty:"label=Command,style=text-cyan-600,omitempty"`
	CWD     string `json:"cwd,omitempty" pretty:"label=Working Dir,style=text-purple-500,omitempty"`
	Stdout  string `json:"stdout,omitempty" pretty:"label=Stdout,omitempty"`
	Stderr  string `json:"stderr,omitempty" pretty:"label=Stderr,omitempty"`
	// Log is both streams verbatim in the order they were written, with the
	// workflow commands Stdout and Stderr leave out, for a log viewer to read.
	// Empty when it would be Stdout again.
	Log      string                 `json:"log,omitempty" pretty:"hide"`
	ExitCode int                    `json:"exit_code,omitempty" pretty:"label=Exit Code,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty" pretty:"label=Metadata,omitempty"`
	Start    *time.Time             `json:"start,omitempty" pretty:"label=Start Time,omitempty"`
	Display  *DisplayOptions        `json:"-"`
	// ResolvedSource is a typed step's source lines rendered over the
	// variables its config rendered against; stampSource lands it on the
	// source snippet.
	ResolvedSource *ResolvedSource `json:"-"`

	// Children are per-item nodes produced by a runner step (one per test or
	// lint violation). The runner appends them under the step's tree node so the
	// existing stats/display pipeline rolls them up. Nil for ordinary steps.
	Children []*FixtureNode `json:"children,omitempty"`

	// Run references the engine output a runner step produced. Nil for ordinary
	// steps, which carry their evidence in Command/Stdout/Stderr.
	Run *RunArtifact `json:"run,omitempty" pretty:"hide"`

	// TimedOut marks a failed result whose test was killed by a timeout; a
	// verify node counts it in its own bucket rather than as failed.
	TimedOut bool `json:"timed_out,omitempty"`

	// Summary is a runner step's tally of every engine result, including the
	// children it elided from Children; it wins over counting Children.
	Summary *captainapi.VerifySummary `json:"summary,omitempty" pretty:"hide"`

	// Traces are the windows of the traces the fixture armed — one per
	// `traces:` entry — referenced by stream and seq, with the count and
	// summary its assertions read inline and the records left in the run's
	// trace store.
	Traces []parsers.TraceResult `json:"traces,omitempty" pretty:"hide"`
}

// RunArtifact is a runner step's engine output recorded by reference: the counts
// and top failures needed to render a verdict inline, plus the .gavel snapshot
// holding the full test tree and lint violations.
//
// The tree is deliberately not inlined. A FixtureResult is embedded in a TODO's
// verification output, which is persisted into a Captain prompt run's result_json
// and re-served on every dashboard poll — a full test tree per attempt would make
// that quadratically expensive.
//
// This struct uses only primitives on purpose: package fixtures cannot import
// testrunner/parsers, linters or snapshots, because report → linters → verify →
// todos/types → fixtures already makes those packages depend on this one.
type RunArtifact struct {
	// RunID is the .gavel/<run_id>.json file stem, the same id
	// GET /api/tests/run?runId= resolves. Path is the absolute location on the
	// host that ran the step, which is not necessarily the host rendering it.
	RunID string `json:"run_id"`
	Path  string `json:"path,omitempty"`
	Kind  string `json:"kind"` // test | lint | test+lint

	Total   int `json:"total"`
	Passed  int `json:"passed"`
	Failed  int `json:"failed"`
	Warned  int `json:"warned"`
	Skipped int `json:"skipped"`

	LintViolations int      `json:"lint_violations,omitempty"`
	Linters        []string `json:"linters,omitempty"`

	// Failures is a bounded sample of what went wrong, so a reader gets the gist
	// without fetching the snapshot. Truncated is set when it does not hold all
	// of them.
	Failures  []RunFailure `json:"failures,omitempty"`
	Truncated int          `json:"truncated,omitempty"`

	// Error explains why the run produced no results at all — the engine crashed
	// or never started. An empty artifact without Error is a genuinely empty run.
	Error string `json:"error,omitempty"`
}

// RunFailure is one failing test or lint violation from a RunArtifact.
type RunFailure struct {
	Name    string `json:"name"`
	Suite   string `json:"suite,omitempty"`
	Status  string `json:"status,omitempty"`
	Message string `json:"message,omitempty"`
}

func (f FixtureResult) Failf(format string, args ...interface{}) FixtureResult {
	if f.Start != nil {
		f.Duration = time.Since(*f.Start)
	}
	f.Status = task.StatusFAIL
	f.Error = fmt.Sprintf(format, args...)
	return f
}

func (f FixtureResult) Errorf(err error, format string, args ...interface{}) FixtureResult {
	if f.Start != nil {
		f.Duration = time.Since(*f.Start)
	}
	f.Status = task.StatusERR
	f.Error = err.Error() + ": " + fmt.Sprintf(format, args...)
	return f
}

func (f FixtureResult) Stats() Stats {
	switch f.Status {
	case task.StatusFailed, task.StatusFAIL:
		return Stats{Failed: 1, Total: 1}
	case task.StatusPASS, task.StatusSuccess:
		return Stats{Passed: 1, Total: 1}
	case task.StatusSKIP:
		return Stats{Skipped: 1, Total: 1}
	case task.StatusERR, task.StatusCancelled:
		return Stats{Error: 1, Total: 1}
	default:
		return Stats{}
	}
}

func (f FixtureResult) String() string {
	return fmt.Sprintf("%s - %s", f.Test.Name, f.Status.String())
}

func (f FixtureResult) PrettyFull() api.Textable {
	if f.hiddenPassing() {
		return clicky.Text("")
	}

	// In CI / --no-progress mode, emit a single compact line per fixture.
	// Passing fixtures are skipped entirely (they're already counted in
	// the parent Stats rollup); failing fixtures show only the error or
	// first line of stderr/stdout so the whole block fits on one line.
	if clicky.Flags.NoProgress && !f.hasExpandedDisplay() {
		return f.compactLine()
	}

	t := f.Status.Pretty().Append(" ").Add(f.Test.Pretty())

	if f.Duration > 0 {
		t = t.Space().Append(fmt.Sprintf("(%s)", f.Duration), "text-muted")
	}

	if f.CELTrace != "" {
		t = t.NewLine().Append(f.CELTrace, "font-mono text-red-500")
	} else if f.CELExpression != "" {
		t = t.Space().Append(f.CELExpression, "font-mono text-red-500")
	} else if f.Error != "" {
		t = t.Space().Append(f.Error, "text-red-600")
	}

	if len(f.CELVars) > 0 && f.showCELVars() {
		t = t.NewLine().Add(api.Collapsed{
			Label:   "variables",
			Content: clicky.Map(f.CELVars, "max-w-[100ch]"),
		})
	}

	for _, line := range f.attachedFileLines() {
		t = t.NewLine().Append("  ").Add(line)
	}

	isFailed := f.Status == task.StatusFAIL || f.Status == task.StatusERR || f.Status == task.StatusFailed

	if f.Command != "" && f.showCommand() {
		cmd := f.Command
		if f.CWD != "" {
			cmd += " (cwd: " + relativePath(f.CWD) + ")"
		}
		t = t.NewLine().Append("$ "+cmd, "text-gray-500")
	}

	if f.Stdout != "" && f.showStdout(isFailed) {
		label := "stdout"
		if isFailed {
			label = "stdout (failed)"
		}
		t = t.NewLine().Add(api.Collapsed{
			Label:   label,
			Content: prettyFixtureStdout(f.Stdout),
		})
	}
	if f.Stderr != "" && f.showStderr(isFailed) {
		t = t.NewLine().Add(api.Collapsed{
			Label:   "stderr",
			Content: clicky.Text(f.Stderr, "text-red-500 font-mono text-xs whitespace-pre-wrap"),
		})
	}

	return t
}

func (f FixtureResult) showCommand() bool {
	return f.Display == nil || f.Display.ShowCommand
}

func (f FixtureResult) showCELVars() bool {
	return f.Display == nil || f.Display.ShowCELVars
}

func (f FixtureResult) showStdout(failed bool) bool {
	if f.Display == nil {
		return true
	}
	return f.Display.ShowStdout.ShouldShow(failed)
}

func (f FixtureResult) showStderr(failed bool) bool {
	if f.Display == nil {
		return true
	}
	return f.Display.ShowStderr.ShouldShow(failed)
}

func (f FixtureResult) hasExpandedDisplay() bool {
	if f.Display == nil {
		return false
	}
	failed := isFailureStatus(f.Status)
	return (f.Command != "" && f.Display.ShowCommand) ||
		(len(f.CELVars) > 0 && f.Display.ShowCELVars) ||
		(f.Stdout != "" && f.Display.ShowStdout.ShouldShow(failed)) ||
		(f.Stderr != "" && f.Display.ShowStderr.ShouldShow(failed))
}

// compactLine renders a fixture result as a single one-line summary
// suitable for a CI step log. Passing fixtures get a short
// `✓ PASS <name> (duration)` line; failing fixtures add the first
// non-blank line of the error, stderr, stdout, or CEL expression.
// Neither case emits the `$ bash -c …` / `▶ stdout` sub-blocks that
// saturate the step log in the verbose render path.
func (f FixtureResult) compactLine() api.Text {
	isFailed := f.Status == task.StatusFAIL || f.Status == task.StatusERR || f.Status == task.StatusFailed

	// Prefix: status icon + word + fixture name (e.g. `✓ PASS MyTest`).
	t := f.Status.Pretty().Append(" ").Add(f.Test.Pretty())
	if f.Duration > 0 {
		t = t.Space().Append(fmt.Sprintf("(%s)", f.Duration), "text-muted")
	}
	if isFailed {
		// Strip ANSI and pick the first non-blank line so the failure fits on one line.
		if detail := fixtureFailureSnippet(f); detail != "" {
			t = t.Space().Append(detail, "text-red-600")
		}
	}
	for _, line := range f.attachedFileLines() {
		t = t.NewLine().Append("  ").Add(line)
	}
	return t
}

// fixtureFailureSnippet returns the first non-blank, ANSI-free line of
// the best available failure source: explicit Error, then Stderr,
// Stdout, CELTrace, CELExpression.
func fixtureFailureSnippet(f FixtureResult) string {
	for _, body := range []string{f.Error, f.Stderr, f.Stdout, f.CELTrace, f.CELExpression} {
		line := firstNonBlankFixtureLine(body)
		if line != "" {
			return line
		}
	}
	return ""
}

func firstNonBlankFixtureLine(s string) string {
	s = stripFixtureANSI(s)
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimRight(line, "\r")
		if strings.TrimSpace(line) != "" {
			return strings.TrimSpace(line)
		}
	}
	return ""
}

// Out returns the combined stderr and stdout output
func (f FixtureResult) Out() string {
	return f.Stderr + f.Stdout
}

func (f FixtureResult) IsOK() bool {
	return f.Status.Health() == task.HealthOK
}

// Visitor defines an interface for visiting fixture test results.
type Visitor interface {
	Visit(test *FixtureResult)
}

// Stats provides summary statistics for fixture test execution.
// It tracks the total number of tests and their outcomes. TimedOut is the part
// of Failed that was killed by a timeout; Warned is a soft failure counted in
// Total only.
type Stats struct {
	Total    int `json:"total,omitempty"`
	Passed   int `json:"passed,omitempty"`
	Failed   int `json:"failed,omitempty"`
	TimedOut int `json:"timed_out,omitempty"`
	Warned   int `json:"warned,omitempty"`
	Skipped  int `json:"skipped,omitempty"`
	Error    int `json:"error,omitempty"`
}

func (s Stats) Merge(o Stats) Stats {
	return Stats{
		Total:    s.Total + o.Total,
		Passed:   s.Passed + o.Passed,
		Failed:   s.Failed + o.Failed,
		TimedOut: s.TimedOut + o.TimedOut,
		Warned:   s.Warned + o.Warned,
		Skipped:  s.Skipped + o.Skipped,
		Error:    s.Error + o.Error,
	}
}

// statsFromSummary maps a runner step's tally onto Stats. A timeout is a
// failure here; running and pending tests only reach a summary when the step
// never finished, which its own failed verdict already reports.
func statsFromSummary(s captainapi.VerifySummary) Stats {
	return Stats{Total: s.Total, Passed: s.Passed, Failed: s.Failed + s.TimedOut, TimedOut: s.TimedOut, Warned: s.Warned, Skipped: s.Skipped}
}

func (s Stats) Add(result *FixtureResult) Stats {
	if result == nil {
		return s
	}
	s.Total++
	switch result.Status {
	case task.StatusFailed, task.StatusFAIL:
		s.Failed++
		if result.TimedOut {
			s.TimedOut++
		}
	case task.StatusWarning:
		s.Warned++
	case task.StatusPASS, task.StatusSuccess:
		s.Passed++
	case task.StatusSKIP:
		s.Skipped++
	case task.StatusERR, task.StatusCancelled:
		s.Error++
	}
	return s
}

// GetStats counts a node whose result carries a runner step's summary from that
// summary (its visible children are a subset of it), a leaf by its own result,
// and any other node by its children. A node whose own result failed or errored
// while those counts show no failure counts that verdict once more, so a failed
// step never reads as passed.
func (f FixtureNode) GetStats() Stats {
	own := Stats{}.Add(f.Results)
	var s Stats
	switch {
	case f.Results != nil && f.Results.Summary != nil:
		s = statsFromSummary(*f.Results.Summary)
	case len(f.Children) == 0:
		return own
	default:
		for _, child := range f.Children {
			s = s.Merge(child.GetStats())
		}
	}
	if own.HasFailures() && !s.HasFailures() {
		s = s.Merge(own)
	}
	return s
}

// UpdateStats calculates and updates the Stats field for this node
func (fn *FixtureNode) UpdateStats() {
	stats := fn.GetStats()
	fn.Stats = &stats
}

// UpdateStatsRecursive calculates Stats for every node in this subtree.
func (fn *FixtureNode) UpdateStatsRecursive() {
	if fn == nil {
		return
	}
	for _, child := range fn.Children {
		child.UpdateStatsRecursive()
	}
	fn.UpdateStats()
}

func (s Stats) IsOK() bool {
	return s.Failed == 0 && s.Error == 0
}

func (s Stats) HasFailures() bool {
	return s.Failed > 0 || s.Error > 0
}

func (f *FixtureNode) AddFileNode(path string) *FixtureNode {
	node := &FixtureNode{
		Name:   path,
		Type:   FileNode,
		Parent: f,
	}
	f.Children = append(f.Children, node)
	return node
}

// Pretty prints status, with green for passed red for failed and yellow for skipped
func (s Stats) Pretty() api.Text {

	t := api.Text{}
	if s.Passed > 0 {
		t = t.Append(strconv.Itoa(s.Passed), "text-green-500")
	}
	if s.Failed > 0 {
		if !t.IsEmpty() {
			t = t.Append("/", "text-gray-500")
		}
		t = t.Append(strconv.Itoa(s.Failed), "text-red-500")

	}
	if s.TimedOut > 0 {
		t = t.Append(fmt.Sprintf(" %d timed out", s.TimedOut), "text-red-500")
	}
	if s.Warned > 0 {
		t = t.Append(fmt.Sprintf(" %d warned", s.Warned), "text-amber-500")
	}
	if s.Skipped > 0 {
		t = t.Append(fmt.Sprintf(" %d skipped", s.Skipped), "text-yellow-500")
	}
	if s.Error > 0 {
		if !t.IsEmpty() {
			t = t.Append("/", "text-gray-500")
		}
		t = t.Append(fmt.Sprintf("%d errors", s.Error), "text-red-500")
	}
	return t
}

func (s Stats) String() string {
	if s.Total == 0 {
		return "-"
	}
	str := fmt.Sprintf("%d/%d", s.Passed, s.Failed+s.Passed)

	if s.TimedOut > 0 {
		str += fmt.Sprintf(" %d timed out", s.TimedOut)
	}

	if s.Warned > 0 {
		str += fmt.Sprintf(" %d warned", s.Warned)
	}

	if s.Skipped > 0 {
		str += fmt.Sprintf(" %d skipped", s.Skipped)
	}

	if s.Error > 0 {
		str += fmt.Sprintf(" %d error", s.Error)
	}

	return str
}

func (s *Stats) Visit(node *FixtureNode) {
	test := node.Results
	if test == nil {
		return
	}
	s.Total++

	switch test.Status {
	case task.StatusFailed, task.StatusFAIL, task.StatusERR, task.StatusCancelled:
		s.Failed++
	case task.StatusPASS, task.StatusSuccess:
		s.Passed++
	case task.StatusSKIP:
		s.Skipped++
	}
}

func (s *Stats) Health() task.Health {
	if s.Failed+s.Error > 0 {
		return task.HealthError
	}
	if s.Total == 0 || s.Skipped > 0 || s.Warned > 0 {
		return task.HealthWarning
	}
	return task.HealthOK
}

// String returns a string representation of NodeType
func (nt NodeType) String() string {
	switch nt {
	case FileNode:
		return "file"
	case SectionNode:
		return "section"
	case TestNode:
		return "test"
	case TableNode:
		return "table"
	default:
		return "unknown"
	}
}

// FixtureOrigin records where a fixture node came from in the source markdown.
type FixtureOrigin struct {
	File        string `json:"file,omitempty"`
	SectionPath string `json:"section_path,omitempty"`
	Kind        string `json:"kind,omitempty"`
	TableIndex  int    `json:"table_index,omitempty"`
	RowIndex    int    `json:"row_index,omitempty"`
	Line        int    `json:"line,omitempty"`
	// EndLine is the last source line of a test node: its YAML step, or its
	// markdown block up to the next node. Zero when the extent is unknown.
	EndLine int `json:"end_line,omitempty"`
}

// FixtureNode represents a node in the hierarchical fixture tree structure.
// Nodes can represent files, sections, or individual test cases and form a tree hierarchy.
type FixtureNode struct {
	Name     string         `json:"name" pretty:"label"` // Node name (file, section, or test)
	Type     NodeType       `json:"type" pretty:"type"`  // File, Section, or Test
	Level    int            `json:"level,omitempty"`     // Nesting level (0=file, 1=section, 2=subsection, etc.)
	Children []*FixtureNode `json:"children,omitempty" `
	Parent   *FixtureNode   `json:"-"`                 // Parent node reference
	Test     *FixtureTest   `json:"test,omitempty" `   // Only populated for Test nodes
	Results  *FixtureResult `json:"results,omitempty"` // Only populated after execution
	Stats    *Stats         `json:"stats,omitempty"`   // Aggregated statistics for sections/files
	Origin   *FixtureOrigin `json:"origin,omitempty"`  // Source markdown location for this node
	On       *Triggers      `json:"on,omitempty"`      // Events that start the file's runs; only on a file node
}

func (f FixtureNode) Pretty() api.Text {
	if f.Results != nil {
		return f.resultPretty()
	}

	s := clicky.Text("").Add(f.Type.Pretty()).Append(" ").Append(f.Name)

	if f.Stats != nil {
		s = s.Append(" (").Add(f.Stats.Pretty()).Append(")")
	}

	return s
}

// resultPretty is the node's result, followed on a failure by the source lines
// the node was written as.
func (f FixtureNode) resultPretty() api.Text {
	text := f.Results.Pretty()
	if source, ok := f.Results.Metadata["source"].(parsers.SourceSnippet); ok && isFailureStatus(f.Results.Status) {
		text = text.NewLine().Append(fmt.Sprintf("  source %s:%d-%d", source.File, source.Line, source.EndLine), "text-muted").
			NewLine().Add(source.Pretty())
	}
	return text
}

// stampSource records on every result the source lines its node was written
// as: the UI shows each step's YAML or markdown, and the terminal prints them
// under a failure (resultPretty).
func stampSource(node *FixtureNode, result *FixtureResult) {
	if node.Origin == nil {
		return
	}
	source := parsers.SourceRange{File: node.Origin.File, Line: node.Origin.Line, EndLine: node.Origin.EndLine}
	if !source.Valid() {
		return
	}
	if result.Metadata == nil {
		result.Metadata = map[string]any{}
	}
	snippet := source.Read()
	if resolved := result.ResolvedSource; resolved != nil && snippet.Error == "" {
		snippet.Resolved, snippet.ResolvedError = resolved.Text, resolved.Error
	}
	result.Metadata["source"] = snippet
}

func (f FixtureNode) GetChildren() []api.TreeNode {
	nodes := make([]api.TreeNode, len(f.Children))
	for i, child := range f.Children {
		nodes[i] = child.Tree()
	}
	return nodes
}

// ApplyDisplayOptions annotates visible result nodes with display controls and
// prunes passing result rows unless ShowPassed is enabled.
func (fn *FixtureNode) ApplyDisplayOptions(opts DisplayOptions) {
	if fn == nil {
		return
	}
	if opts.ShowStdout == "" {
		opts.ShowStdout = OutputOnFailure
	}
	if opts.ShowStderr == "" {
		opts.ShowStderr = OutputOnFailure
	}
	filtered := make([]*FixtureNode, 0, len(fn.Children))
	for _, child := range fn.Children {
		child.ApplyDisplayOptions(opts)
		if child.Results != nil {
			if !opts.ShowPassed && isPassingStatus(child.Results.Status) && !child.GetStats().HasFailures() && !child.hasAttachedFiles() {
				continue
			}
			child.Results.Display = &opts
		}
		filtered = append(filtered, child)
	}
	fn.Children = filtered
	if fn.Results != nil {
		fn.Results.Display = &opts
	}
}

// hasAttachedFiles reports whether the node or any descendant attached files.
func (fn *FixtureNode) hasAttachedFiles() bool {
	if fn.Results != nil && fn.Results.hasAttachedFiles() {
		return true
	}
	return slices.ContainsFunc(fn.Children, (*FixtureNode).hasAttachedFiles)
}

func isPassingStatus(status task.Status) bool {
	return status == task.StatusPASS || status == task.StatusSuccess
}

func isFailureStatus(status task.Status) bool {
	return status == task.StatusFAIL || status == task.StatusERR || status == task.StatusFailed
}

// FixtureTree represents the complete hierarchical structure of parsed fixtures.
// It contains root nodes for each file and aggregated statistics across all tests.
type FixtureTree struct {
	Root     []*FixtureNode   `json:"root"`
	AllTests []*FixtureResult `json:"all_tests"`
	Stats    *Stats           `json:"stats"`
}

// NewFixtureTree creates a new fixture tree
func NewFixtureTree() *FixtureTree {
	return &FixtureTree{
		Root:     make([]*FixtureNode, 0),
		AllTests: make([]*FixtureResult, 0),
		Stats:    &Stats{},
	}
}

// AddFileNode adds a file node to the tree root
func (ft *FixtureTree) AddFileNode(name, path string) *FixtureNode {
	node := &FixtureNode{
		Name: name,
		Type: FileNode,
	}
	ft.Root = append(ft.Root, node)
	return node
}

// BuildAllTestsList builds the AllTests slice from the tree structure
func (ft *FixtureTree) BuildAllTestsList() {
	ft.AllTests = make([]*FixtureResult, 0)
	for _, root := range ft.Root {
		ft.AllTests = append(ft.AllTests, root.GetAllTests()...)
	}
}

// AddChild adds a child node to this node
func (fn *FixtureNode) AddChild(child *FixtureNode) {
	child.Parent = fn
	fn.Children = append(fn.Children, child)
}

// GetSectionPath returns the full section path (e.g., "File > Section > Subsection")
func (fn *FixtureNode) GetSectionPath() string {
	if fn.Parent == nil {
		return fn.Name
	}
	if fn.Parent.Type == FileNode {
		return fn.Name
	}
	return fn.Parent.GetSectionPath() + " > " + fn.Name
}

// TreeMixin interface implementation
// Tree returns a TreeNode representation of this FixtureNode
func (fn *FixtureNode) Tree() api.TreeNode {
	return &FixtureTreeNode{fixture: fn}
}

// FixtureTreeNode is an internal TreeNode implementation for FixtureNode
type FixtureTreeNode struct {
	fixture *FixtureNode
}

func (ftn FixtureTreeNode) Pretty() api.Text {
	if ftn.fixture.Results != nil {
		return ftn.fixture.resultPretty()
	}

	// Get icon based on node type and status
	var icon string
	switch ftn.fixture.Type {
	case FileNode:
		icon = "📁"
	case SectionNode:
		icon = "📂"
	case TableNode:
		icon = "▦"
	case TestNode:
		if ftn.fixture.Results != nil {
			icon = ftn.fixture.Results.Status.Icon()
		} else {
			icon = "📄"
		}
	default:
		icon = "📄"
	}

	content := ftn.fixture.Name

	// Add icon to content
	if icon != "" {
		content = fmt.Sprintf("%s %s", icon, content)
	}

	// Add stats for section/file nodes (not individual tests)
	if ftn.fixture.Type != TestNode && ftn.fixture.Stats != nil && ftn.fixture.Stats.Total > 0 {
		content = fmt.Sprintf("%s (%d/%d passed)",
			content, ftn.fixture.Stats.Passed, ftn.fixture.Stats.Total)
	}

	// Add test details if available
	if ftn.fixture.Type == TestNode && ftn.fixture.Results != nil {
		if ftn.fixture.Results.Duration > 0 {
			content = fmt.Sprintf("%s (%s)", content, ftn.fixture.Results.Duration)
		}
	}

	// Get style
	var style string
	if ftn.fixture.Results != nil {
		style = ftn.fixture.Results.Status.Style()
	} else if ftn.fixture.Stats != nil {
		style = ftn.fixture.Stats.Health().Style()
	} else {
		// Default styles by type
		switch ftn.fixture.Type {
		case FileNode:
			style = "text-blue-600 font-bold"
		case SectionNode, TableNode:
			style = "text-blue-500"
		default:
			style = ""
		}
	}

	return api.Text{
		Content: content,
		Style:   style,
	}
}

func (ftn FixtureTreeNode) GetChildren() []api.TreeNode {
	if len(ftn.fixture.Children) == 0 {
		return nil
	}
	nodes := make([]api.TreeNode, len(ftn.fixture.Children))
	for i, child := range ftn.fixture.Children {
		nodes[i] = child.Tree()
	}
	return nodes
}

// Walk visits all nodes in the tree, calling visitor for test nodes
func (fn *FixtureNode) Walk(vistor func(f *FixtureNode)) {
	// Visit test nodes (nodes that have a Test to execute)
	if fn.Test != nil {
		vistor(fn)
	}
	// Recursively visit children
	for _, child := range fn.Children {
		child.Walk(vistor)
	}
}

// GetAllTests returns all test nodes in this subtree
func (fn *FixtureNode) GetAllTests() []*FixtureResult {
	var tests []*FixtureResult
	fn.Walk(func(f *FixtureNode) {
		if f.Type == TestNode && f.Test != nil {
			// Create a FixtureResult from the FixtureTest
			result := &FixtureResult{
				Name: f.Test.Name,
				Type: "query", // Default type for tests
				Test: *f.Test,
			}
			tests = append(tests, result)
		}
	})
	return tests
}

// PruneEmptySections removes SectionNodes that contain no tests.
// This method modifies the tree in-place, removing empty sections recursively.
// A section is considered empty if it has no TestNode descendants (Stats.Total == 0).
func (fn *FixtureNode) PruneEmptySections() {
	if fn == nil || fn.Children == nil {
		return
	}

	// First, recursively prune all children
	for _, child := range fn.Children {
		child.PruneEmptySections()
	}

	// Then filter out empty sections from this node's children
	filtered := make([]*FixtureNode, 0, len(fn.Children))
	for _, child := range fn.Children {
		// Keep if:
		// 1. It's a TestNode (actual test)
		// 2. It's a FileNode (file container)
		// 3. It's a SectionNode/TableNode with tests (calculated stats Total > 0)
		shouldKeep := child.Type == TestNode ||
			child.Type == FileNode ||
			((child.Type == SectionNode || child.Type == TableNode) && child.GetStats().Total > 0)

		if shouldKeep {
			filtered = append(filtered, child)
		}
	}

	fn.Children = filtered
}
