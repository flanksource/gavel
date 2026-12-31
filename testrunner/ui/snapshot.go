package testui

import (
	"time"

	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/builder/client"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/git/changeset"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/sdk/status"
	"github.com/flanksource/gavel/testrunner/bench"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/traces"
)

// BuilderJob is a job of a run on a gavel-proxy builder, which
// `gavel remote attach` follows again.
type BuilderJob struct {
	Runner string `json:"runner"`
	Job    string `json:"job"`
	Kind   string `json:"kind"`
}

type SnapshotMetadata struct {
	Changes []*changeset.ChangeSet `json:"changes,omitempty"`
	Version string                 `json:"version,omitempty"`
	Started time.Time              `json:"started,omitempty"`
	Ended   time.Time              `json:"ended,omitempty"`
	Kind    string                 `json:"kind,omitempty"`
	// LintFiles are the absolute files or folders a lint run was limited to;
	// empty for a run over the whole tree (or its Changes).
	LintFiles  []string       `json:"lint_files,omitempty"`
	Sequence   int            `json:"sequence,omitempty"`
	Args       map[string]any `json:"args,omitempty"`
	PID        int            `json:"pid,omitempty"`        // gavel's own PID (the parent orchestrator)
	Command    string         `json:"command,omitempty"`    // gavel command line (argv[0] + args)
	Frameworks []string       `json:"frameworks,omitempty"` // test frameworks scheduled for the run (go test, ginkgo, …)
	ExitCode   *int           `json:"exit_code,omitempty"`  // final exit code once the run completes; nil while running
	TimedOut   bool           `json:"timed_out,omitempty"`  // true when the global --timeout fired during the run
	RunID      string         `json:"run_id,omitempty"`     // the run's trace store, .gavel/traces/<run_id>; empty when the run opened none
	// PromptOwner scopes the run's pending form prompts (/api/prompts?owner=).
	PromptOwner string `json:"prompt_owner,omitempty"`
	StateRoot   string `json:"state_root,omitempty"` // the directory whose .gavel holds the run's trace store
	// ProcessTrace names the run's process capture in its trace store; nil
	// when the run was not watched.
	ProcessTrace *traces.ProcessRefs `json:"process_trace,omitempty"`
	RemoteRuns   []RemoteRunRef      `json:"remote_runs,omitempty"`
	// AI is what the run's calls to models used in all so far, by model, those of its remote work and its reruns included.
	// Empty when it called none.
	AI []client.AIUsage `json:"ai,omitempty"`
	// BuilderJobs are the jobs the run started on gavel-proxy builders.
	BuilderJobs []BuilderJob `json:"builder_jobs,omitempty"`
	// Routes are the shards remote.router placed, on this machine and on runners.
	Routes []status.Route `json:"routes,omitempty"`
	Runner string         `json:"runner,omitempty"`
	// SavedRun is the id the run was saved under (snapshots.SavePerRun), which
	// --from-run reads; empty until it is.
	SavedRun string `json:"saved_run,omitempty"`
	// SavedRunPath is where SavedRun was written: the run snapshot's file, or
	// its blob URL when the workspace stores runs remotely. Copied briefs and
	// AI prompts cite it as the run's full results.
	SavedRunPath string `json:"saved_run_path,omitempty"`
	// Rerun is what a copied command rerunning a step of the run starts with.
	Rerun *fixtures.RerunBase `json:"rerun,omitempty"`
}

type SnapshotGit struct {
	Repo string `json:"repo,omitempty"`
	Root string `json:"root,omitempty"`
	SHA  string `json:"sha,omitempty"`
}

type SnapshotStatus struct {
	Running bool `json:"running"`
	LintRun bool `json:"lint_run,omitempty"`
	// Traces is the run's trace store as the UI reaches it; nil when the run
	// kept none.
	Traces      *TracesStatus  `json:"traces,omitempty"`
	RemoteTasks []parsers.Test `json:"remote_tasks,omitempty"`
	// RemoteWork is what the run's runners do, in the order it was given to them.
	RemoteWork []RemoteWork `json:"remote_work,omitempty"`
	ReadOnly   bool         `json:"read_only,omitempty"`
	// Records are the record stores a step's detail pane opened, by name,
	// each served read-only at RecordsMount/<store>.
	Records           map[string]RecordStore `json:"records,omitempty"`
	StopSupported     bool                   `json:"stop_supported,omitempty"`
	LintFixSupported  bool                   `json:"lint_fix_supported,omitempty"`
	TestEditSupported bool                   `json:"test_edit_supported"`
	Stopped           bool                   `json:"stopped,omitempty"`
	StopMessage       string                 `json:"stop_message,omitempty"`
}

type Snapshot struct {
	Metadata         *SnapshotMetadata              `json:"metadata,omitempty"`
	Git              *SnapshotGit                   `json:"git,omitempty"`
	Status           SnapshotStatus                 `json:"status"`
	Tests            []parsers.Test                 `json:"tests"`
	Lint             []*linters.LinterResult        `json:"lint,omitempty"`
	Bench            *bench.BenchComparison         `json:"bench,omitempty"`
	FixtureBenchmark *FixtureBenchmarkState         `json:"fixture_benchmark,omitempty"`
	Performance      *fixtures.BenchmarkPerformance `json:"performance,omitempty"`
	// LintFix is the scoped AI fix whose re-lint produced Lint, if any.
	LintFix *LintFixRecord `json:"lint_fix,omitempty"`

	// Error explains why the run produced no (or only partial) results — a
	// setup failure, a timeout, a crashed runner. Consumers treat a
	// snapshot with Error and no Tests/Lint as a crash envelope rather than
	// an empty run. LogTail carries the captured stderr tail when the
	// producer has one; gavel itself leaves it empty (it uploads gavel.log
	// alongside the results instead).
	Error   string `json:"error,omitempty"`
	LogTail string `json:"log_tail,omitempty"`
}

type FixtureBenchmarkState struct {
	Mode         string                      `json:"mode"`
	Progress     *fixtures.ExecutionSnapshot `json:"progress,omitempty"`
	Report       *fixtures.BenchmarkReport   `json:"report,omitempty"`
	ArtifactPath string                      `json:"artifact_path,omitempty"`
}

// Pretty is the root label of the tree clicky renders for serialized formats
// (html, markdown, …). GetChildren hangs the Tests/Lint sections beneath it, so
// this stays the overall roll-up while each section carries its own counts.
func (s Snapshot) Pretty() api.Text {
	if len(s.Tests) == 0 && s.Status.LintRun {
		return linters.NewSummaryView(s.Lint, 0).Pretty()
	}
	return parsers.Tests(s.Tests).Sum().Pretty()
}

func cloneSnapshotMetadata(meta *SnapshotMetadata) *SnapshotMetadata {
	if meta == nil {
		return nil
	}
	cloned := *meta
	if meta.Args != nil {
		cloned.Args = make(map[string]any, len(meta.Args))
		for k, v := range meta.Args {
			cloned.Args[k] = v
		}
	}
	if meta.Frameworks != nil {
		cloned.Frameworks = append([]string(nil), meta.Frameworks...)
	}
	if meta.ProcessTrace != nil {
		process := *meta.ProcessTrace
		cloned.ProcessTrace = &process
	}
	if meta.ExitCode != nil {
		code := *meta.ExitCode
		cloned.ExitCode = &code
	}
	return &cloned
}

func cloneSnapshotGit(git *SnapshotGit) *SnapshotGit {
	if git == nil {
		return nil
	}
	cloned := *git
	return &cloned
}
