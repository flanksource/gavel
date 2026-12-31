// Package lint contains the reusable lint orchestration used by the gavel CLI
// and by other packages (e.g. fixtures/types) that need to run linters
// programmatically. It owns linter discovery, executable resolution, execution
// fan-out across project roots, and the post-run filter cascade. CLI-only
// concerns (cobra wiring, the --ui dashboard, interactive triage,
// snapshot persistence, and the AI-fix loop) stay in cmd/gavel and call into
// this package.
package lint

import (
	"context"
	"fmt"
	"io"
	"strings"

	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/git/changeset"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/processruntime"
	"github.com/flanksource/gavel/remote/router"
	"github.com/flanksource/gavel/workspace"
)

type Options struct {
	ConfigDir    string                 `flag:"-" yaml:"-" json:"-"`
	Dirs         workspace.Dirs         `flag:"-" yaml:"-" json:"-"`
	Runtime      processruntime.Options `flag:"-" yaml:"runtime,omitempty" json:"runtime,omitempty"`
	Linters      []string               `flag:"linters" yaml:"linters,omitempty" help:"Only run the named linters (comma-separated or repeated). Empty = run every detected linter. Unknown names hard-fail."`
	Ignore       []string               `flag:"ignore" yaml:"ignore,omitempty" help:"Glob patterns to exclude from linting"`
	Generated    *bool                  `flag:"-" yaml:"generated,omitempty" json:"generated,omitempty"`
	Tags         []string               `flag:"tags" yaml:"tags,omitempty" json:"tags,omitempty" help:"Go build tags for golangci-lint and UIR (comma-separated or repeated)"`
	Exclude      []string               `flag:"exclude" yaml:"exclude,omitempty" help:"Exclude rule IDs or * patterns, optionally source:rule (repeat or comma-separate); disable native rules where supported"`
	Triage       bool                   `flag:"triage" yaml:"triage,omitempty" help:"Interactive mode to select violation types to ignore"`
	Fix          bool                   `flag:"fix" yaml:"fix,omitempty" help:"Apply native auto-fixes where the selected linter supports them"`
	NoCache      bool                   `flag:"no-lint-cache" yaml:"no-lint-cache,omitempty" help:"Make every caching linter re-check its inputs and overwrite its cached results"`
	Timeout      string                 `flag:"timeout" yaml:"timeout,omitempty" help:"Timeout per linter; overrides runtime.timeout (default 5m)"`
	WorkDir      string                 `flag:"work-dir" yaml:"work-dir,omitempty" help:"Working directory"`
	Changed      bool                   `flag:"changed" yaml:"changed,omitempty" help:"Lint local staged/unstaged/untracked files, or the runner changeset in CI"`
	Since        string                 `flag:"since" yaml:"since,omitempty" help:"Select changes since a ref's merge-base plus local edits; HEAD = local edits, staged = staged files"`
	ChangedFiles []string               `flag:"changed-files" yaml:"changed-files,omitempty" help:"Explicit changed files, unioned with --changed or --since when supplied"`
	UI           bool                   `flag:"ui" yaml:"ui,omitempty" help:"Launch browser UI to view violations"`
	Addr         string                 `flag:"addr" yaml:"addr,omitempty" help:"Interface to bind --ui HTTP server. Defaults to 0.0.0.0 (all interfaces); set localhost to restrict to this machine." default:"0.0.0.0"`
	UIListenerFD int                    `flag:"ui-listener-fd" yaml:"-" json:"-" help:"Serve --ui on this inherited listening socket fd instead of binding --addr (internal: set by gavel ssh serve)"`
	ResultFD     int                    `flag:"result-fd" hidden:"true" yaml:"-" json:"-" help:"Internal (set by gavel ssh serve): write the finished run as a zstd snapshot to this fd"`
	UsageFD      int                    `flag:"usage-fd" hidden:"true" yaml:"-" json:"-" help:"Internal (set by gavel ssh serve): write what the run's models used to this fd, as it changes"`
	UIToken      string                 `flag:"ui-token" yaml:"-" json:"-" help:"Require this token (Authorization: Bearer, ?token= or cookie) on every --ui request; defaults to $GAVEL_UI_TOKEN"`
	NoRemote     bool                   `flag:"no-remote" yaml:"-" json:"-" help:"Run every framework and linter locally, ignoring remote rules in .gavel.yaml"`
	Prepare      bool                   `flag:"prepare" yaml:"-" json:"-" help:"Prepare the selected lint invocations; remote runners enable this automatically"`
	Preparation  *prepare.Session       `flag:"-" yaml:"-" json:"-"`
	Remote       string                 `flag:"remote" yaml:"-" json:"-" help:"Offload every selected framework/linter to this named remote runner"`
	DryRun       bool                   `flag:"dry-run" yaml:"dry-run,omitempty" help:"Print the linter commands that would run without executing them"`
	Baseline     string                 `flag:"baseline" yaml:"baseline,omitempty" help:"Path to previous results JSON; only report NEW violations not in baseline"`
	Failed       string                 `flag:"failed" yaml:"failed,omitempty" help:"Path to previous results JSON; re-run only linters/files that had violations"`
	PR           string                 `flag:"pr" yaml:"-" help:"PR reference (12, #12, owner/repo#12, or a PR URL); re-run only the linters/files that had violations in that PR's gavel CI artifacts"`
	Summary      bool                   `flag:"summary" yaml:"summary,omitempty" help:"Collapse output: group by linter -> rule, show count and the first --summary-limit locations"`
	SummaryLimit int                    `flag:"summary-limit" yaml:"summary-limit,omitempty" help:"Max example locations shown per rule in --summary mode" default:"5"`
	// Ref is CLI-only: the command checks it out into WorkDir before the run starts.
	Ref   string   `flag:"ref" yaml:"-" json:"-" help:"Lint this git ref (a branch, tag, commit or pull/12/head) in a temporary checkout instead of the working tree; a ref missing here is fetched from origin"`
	Files []string `args:"true" yaml:"files,omitempty"`
	// PassThroughArgs are the CLI arguments after --, appended to the single
	// selected linter's native command.
	PassThroughArgs []string        `flag:"-" json:"-" yaml:"-"`
	OutputTee       io.Writer       `json:"-" yaml:"-"`
	Context         context.Context `json:"-" yaml:"-"`
	// Progress, when set, is told done of total linter runs each time one
	// finishes (total grows while runs are still being scheduled), and once
	// more when all have finished. Its first error fails the run.
	Progress func(done, total int) error `flag:"-" json:"-" yaml:"-"`
	// Registry, when set, is the full set of linters a run may select from in
	// place of DefaultRegistry; an embedder registers its in-process linters
	// on DefaultRegistry's result and passes it here.
	Registry *linters.Registry `flag:"-" json:"-" yaml:"-"`

	AIFix         bool `flag:"ai-fix" yaml:"ai-fix,omitempty" help:"Use lint.fix from Gavel config to repair violations and re-lint until clean; --model/--budget override it"`
	AIFixMaxIters int  `flag:"ai-fix-max-iterations" yaml:"ai-fix-max-iterations,omitempty" help:"Max AI→re-lint cycles" default:"3"`
	Yes           bool `flag:"yes" short:"y" yaml:"yes,omitempty" help:"Assume yes: auto-AI-fix lint violations (implies --ai-fix). Does not enable --triage."`

	// Embedded: contributes --model, --backend, --api-key, --no-cache,
	// --budget, --debug, --max-tokens, --temperature, --permission-mode,
	// --edit, --allowed-tools, --disallowed-tools, --mcp, --hooks,
	// --skills, --skill-dir, --user, --project, --memory, --bare.
	// Explicit flags override lint.fix; Captain supplies any remaining runtime
	// defaults.
	captaincli.AIRuntimeOptions
	Selection     *changeset.Selection `flag:"-" json:"-" yaml:"-"`
	OptionFields  map[string]bool      `json:"-" yaml:"-" flag:"-"`
	Schema        string               `flag:"schema" json:"schema,omitempty" yaml:"schema,omitempty" help:"For the JSON/YAML linter, use this JSON Schema path or HTTP(S) URL instead of auto-selecting a schema"`
	RemoteSchemas bool                 `flag:"remote-schemas" json:"remote-schemas,omitempty" yaml:"remote-schemas,omitempty" help:"Allow HTTP(S) schemas and references declared by input files"`
	// RemoteLinters run on a remote runner for this run; the local run drops them.
	RemoteLinters []string `flag:"-" json:"-" yaml:"-"`
	// Dispatcher places the linters on this machine and others; the results are
	// only those of the linters that ran here. It needs Dirs.GitRoot. In-process
	// and fixing linters, and those of another repository, run here without it.
	// Here linters run one at a time, so this machine has room for one shard.
	Dispatcher router.Dispatcher `flag:"-" json:"-" yaml:"-"`
}

func (o Options) Pretty() api.Text {
	t := clicky.Text("")
	if o.WorkDir != "" {
		t = t.Append("WorkDir: ", "text-muted").Append(o.WorkDir, "text-blue-500").Space()
	}
	if len(o.Linters) > 0 {
		t = t.Append("Linters: ", "text-muted").Append(strings.Join(o.Linters, ","), "text-blue-500").Space()
	}
	if len(o.Exclude) > 0 {
		t = t.Append("Exclude: ", "text-muted").Append(strings.Join(o.Exclude, ","), "text-blue-500").Space()
	}
	if o.Fix {
		t = t.Append("Fix: on", "text-green-500").Space()
	}
	if o.AIFix {
		label := "AIFix: on"
		if o.Model != "" {
			label = fmt.Sprintf("AIFix: %s", o.Model)
		}
		t = t.Append(label, "text-green-500").Space()
	}
	if o.Timeout != "" {
		t = t.Append("Timeout: ", "text-muted").Append(o.Timeout, "text-blue-500").Space()
	}
	if len(o.Files) > 0 {
		t = t.Append("Files: ", "text-muted").Append(clicky.CompactList(o.Files), "text-blue-500")
	}
	return t
}

func (o Options) Help() api.Textable {
	return clicky.Text(`Run linters on the project.

Gavel detects linters from project files and configuration. Pass files or
directories to scope findings. Select one linter by subcommand, or one or more
with --linters. Arguments after -- require a single linter that accepts them.
--failed and --pr select linters and files using saved findings.

Examples:
  gavel lint github                   # repository PR health and security alerts (explicit only)
  gavel lint github -- --stale-after 720h --repo acme/service
  gavel lint
  gavel lint jscpd
  gavel lint --linters jscpd,eslint
  gavel lint react-doctor
  gavel lint uir                     # SQL rules from .uir.yaml
  gavel lint uir --exclude 'small-*'
  gavel lint json config.yaml --schema schema.json
  gavel lint yaml config.yaml --schema schema.json  # YAML alias; errors include numbered source excerpts
  gavel lint --exclude 'ruff:F401,eslint:no-debugger'
  gavel lint secrets                 # alias for betterleaks
  gavel lint --linters=golangci-lint
  gavel lint --linters=golangci-lint,ruff
  gavel lint --fix
  gavel lint --triage
  gavel lint --failed=.gavel/previous.json # re-run linters and files with saved violations
  gavel lint --pr 12                 # re-run the linters that flagged PR #12 in CI
  gavel lint -y                      # auto-AI-fix violations (implies --ai-fix)
  gavel lint ./pkg`)
}
