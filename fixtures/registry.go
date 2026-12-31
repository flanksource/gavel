package fixtures

import (
	"context"
	"fmt"
	"maps"
	"time"

	"github.com/flanksource/captain/pkg/api"
	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/commons-db/query/profilestore"

	"github.com/flanksource/gavel/processruntime"
	"github.com/flanksource/gavel/remote/runnerapi"
)

// ChildEnv is the environment every process a fixture starts inherits: the
// fixture scope's Env (process, trace exports of file- and run-scope traces,
// setup, front matter, step exports), with the fixture's test-scope trace
// exports over every variable no step exported, the step's own `connections:`
// over all of them, and the running attempt's hook env last. Every kind that
// launches a child builds its environment here, so an armed trace observes it
// and a hook's files reach it.
func (o RunOptions) ChildEnv() (map[string]string, error) {
	if o.Scope == nil {
		return nil, fmt.Errorf("fixtures: no fixture scope to build a child environment from")
	}
	return childEnv(o.Scope, o), nil
}

// HookEnv is the running attempt's merged hook env. A kind that layers its own
// env over ChildEnv (exec's `env:`, step exports) sets it last, so hook env
// wins there too.
func (o RunOptions) HookEnv() map[string]string { return maps.Clone(o.hookEnv) }

// childEnv layers the attempt's hook env last: a CI runner's own variables
// (GITHUB_OUTPUT) must never reach a step a hook provides them for.
func childEnv(scope *StepScope, opts RunOptions) map[string]string {
	env := scope.Env.Map()
	for key, value := range opts.Traces.Env() {
		if scope.Env.Origin(key) == "" {
			env[key] = value
		}
	}
	maps.Copy(env, opts.ConnectionEnv)
	maps.Copy(env, opts.hookEnv)
	return env
}

// RunOptions provides configuration options for executing fixture tests.
// It controls execution behavior including working directory, verbosity, and caching.
type RunOptions struct {
	TestCell       string
	ProcessRuntime processruntime.Options
	Args           []string
	Context        context.Context `json:"-" yaml:"-"`
	WorkDir        string
	Verbose        bool
	NoCache        bool
	Spec           *api.Spec
	Runtime        *api.ResolveSpecOptions                               `json:"-" yaml:"-"`
	ResolveSpec    func(context.Context) (api.ResolveSpecOptions, error) `json:"-" yaml:"-"`
	Evaluator      *CELEvaluator                                         `json:"-" yaml:"-"`
	ExtraArgs      map[string]interface{}
	ExecutablePath string // Path to the current executable
	UpdateGolden   bool   // When true, mismatched @file expectations are rewritten with actual output instead of failing
	Profile        bool
	SQLProfile     bool
	Progress       func(done, total int) error `json:"-" yaml:"-"`

	// PreparedExecutable is the program staged for this step on its execution host.
	PreparedExecutable string `json:",omitempty" yaml:"-"`

	// UndeclaredTimeout is the deadline of a typed step that declares none; nil
	// leaves it to the step's context. It ends the step itself, so that the steps
	// after it still get their turn, where the task's own deadline cancels them.
	UndeclaredTimeout *time.Duration `json:"-" yaml:"-"`

	// Setup is the environment prepared for the markdown file this fixture came
	// from, or nil when that file declared no `setup:`. It lives here rather than
	// on FixtureTest because RunOptions is the runtime-environment carrier and
	// FixtureTest is serialized into results — the resolved environment holds
	// credentials.
	Setup *PreparedSetup

	// Traces are the traces armed for this fixture — nil when it traces
	// nothing. Here for the same reason as Setup: a proxy address is runtime
	// state, not part of the fixture's declaration.
	Traces *FixtureTraces `json:"-" yaml:"-"`

	// DaemonPort is the port the file's `daemon:` was started on, exposed to
	// exec fixtures as the `{{.port}}` template variable. Zero means no daemon.
	DaemonPort int

	// Changed are the workdir-relative files the change under verification
	// touched, when the caller scoped verification to them (captain's
	// `workflow.verify.scope: changed`). Nil or empty verifies the whole tree.
	//
	// Every node kind honours it: a `yaml test` step narrows to the packages
	// those files affect, a `yaml lint` step lints only them, an `ai` step names
	// them to the grader, and an exec fixture's expectation can read them as the
	// CEL variable `changed_files`. RunNode records the list under
	// Metadata["changed_files"] on every result so a verdict shows the scope it
	// was reached under.
	Changed []string
	// PreviousResults are completed fixture steps available to a later AI check.
	PreviousResults []FixtureResult

	// Scope is the fixture-scoped environment, step outputs and teardown stack
	// this node runs in: one per fixture file (Runner) or per RunNodes call.
	// RunNode given none runs the node as a fixture of its own.
	Scope *StepScope `json:"-" yaml:"-"`

	// Prompter answers `form` steps, including the form a fixture's `params:`
	// lowers to. Nil means no interactive surface: a form that must ask fails.
	Prompter Prompter `json:"-" yaml:"-"`
	// FixtureFile is the absolute path of the fixture file the node came from,
	// empty for a node run without one. Its form prompts are labelled with it.
	FixtureFile string `json:"fixtureFile,omitempty"`
	// RunID is the Owner of the prompts this run's form steps raise.
	RunID string
	// Params are values supplied up front (--param/--params, a UI start
	// request) for the fixture's `params:` form; satisfying values skip it.
	Params map[string]any `json:"-" yaml:"-"`
	// Prefill is what each form step starts from beyond its `default:`, by step
	// id: a previous run's answers. Unlike Params it never skips a form.
	Prefill FormPrefill `json:"-" yaml:"-"`
	// Resume restarts the run at Resume.FromStep, reusing the earlier steps'
	// prior results instead of running them. Nil runs every step.
	Resume *Resume `json:"resume,omitempty" yaml:"-"`
	// Connections resolves connection references ahead of gavel's layered
	// connection store, so a host (oipa-cli serve) can supply its catalog.
	Connections dbcontext.ConnectionResolver `json:"-" yaml:"-"`
	// ConnectionEnv is what the step's own `connections:` set, for its
	// processes alone: no expression or template sees it.
	ConnectionEnv map[string]string `json:"-" yaml:"-"`
	// SentConnections are the connections a remote step's host resolved, as
	// the environment of the step or of each of its foreach items.
	SentConnections []map[string]string `json:"-" yaml:"-"`
	// Profiles is the host's query-profile store, layered under the
	// fixture directory's `.profiles/` and the user's gavel profiles.
	Profiles profilestore.Store `json:"-" yaml:"-"`
	// Records names the record store query steps record into, over the
	// fixture's own `records:` (`gavel fixtures --records`); empty keeps it.
	Records string `json:"records,omitempty"`
	// RecordsRun is the run id the run's record streams are named by, shared
	// by every file of a run; empty mints one per fixture scope.
	RecordsRun string `json:"recordsRun,omitempty"`
	// FacetRuntime overrides every step's `runtime:` selector (`gavel
	// fixtures --facet-runtime`); empty keeps each step's own.
	FacetRuntime string `json:"facetRuntime,omitempty"`
	// PageExporter renders pages in the host's page runtime, for `kind: facet`
	// steps in `mode: runtime`; nil fails such a step.
	PageExporter PageExporter `json:"-" yaml:"-"`
	// Runners resolves the remote runners steps name in runsOn; nil fails
	// every remote step. A worker never receives it: it runs its steps itself.
	Runners runnerapi.Resolver `json:"-" yaml:"-"`

	// hookEnv is the running attempt's merged hook env (runHooked), set on the
	// attempt's own StepContext so concurrent foreach items never share it.
	hookEnv map[string]string
}

// OutputMode controls when captured command output is shown in rendered
// fixture results.
type OutputMode string

const (
	OutputNever     OutputMode = "Never"
	OutputOnFailure OutputMode = "OnFailure"
	OutputAlways    OutputMode = "Always"
)

func (o OutputMode) ShouldShow(failed bool) bool {
	switch o {
	case OutputAlways, "true":
		return true
	case OutputNever, "false":
		return false
	default:
		return failed
	}
}

func ParseOutputMode(value string) OutputMode {
	switch value {
	case "", "OnFailure", "onfailure", "on-failure":
		return OutputOnFailure
	case "Always", "always", "true":
		return OutputAlways
	case "Never", "never", "false":
		return OutputNever
	default:
		return OutputMode(value)
	}
}

// DisplayOptions controls which fixture results and captured fields are
// included in human-facing command output.
type DisplayOptions struct {
	ShowPassed  bool
	ShowCommand bool
	ShowCELVars bool
	ShowStdout  OutputMode
	ShowStderr  OutputMode
}

// DisplayOptionsForVerbosity layers fixture-specific display affordances on
// top of the global logging verbosity count.
func DisplayOptionsForVerbosity(level int, base DisplayOptions, stdoutExplicit, stderrExplicit bool) DisplayOptions {
	if base.ShowStdout == "" {
		base.ShowStdout = OutputOnFailure
	}
	if base.ShowStderr == "" {
		base.ShowStderr = OutputOnFailure
	}
	if level >= 1 {
		base.ShowPassed = true
	}
	if level >= 2 {
		base.ShowCommand = true
	}
	if level >= 3 {
		base.ShowCELVars = true
		if !stdoutExplicit {
			base.ShowStdout = OutputAlways
		}
		if !stderrExplicit {
			base.ShowStderr = OutputAlways
		}
	}
	return base
}

// FixtureGroup represents a logical grouping of fixture tests with summary statistics.
type FixtureGroup struct {
	Name     string
	Children []FixtureResult `json:"children" pretty:"type:tree"`
	Tests    []FixtureNode   `json:"tests"`
	Summary  Stats           `json:"summary"`
}
