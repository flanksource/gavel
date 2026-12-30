package lint

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	commonsContext "github.com/flanksource/commons/context"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/baseline"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/processruntime"
	"github.com/flanksource/gavel/testrunner"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/utils"
	"github.com/flanksource/gavel/verify"
)

// Run is the headless lint pipeline: it normalizes the root argument, applies
// --failed narrowing, runs every applicable linter across each git root, and
// applies --baseline filtering. It performs no UI, triage, TODO sync, snapshot,
// summary, or AI-fix work — those stay in cmd/gavel and wrap Run.
func Run(ctx context.Context, opts Options) ([]*linters.LinterResult, error) {
	if err := opts.Configure(); err != nil {
		return nil, err
	}
	var err error
	opts, err = NormalizeRootArg(opts)
	if err != nil {
		return nil, fmt.Errorf("normalize lint root: %w", err)
	}
	if opts.WorkDir == "" {
		opts.WorkDir, _ = os.Getwd()
	}
	if opts.Context == nil {
		opts.Context = ctx
	}
	opts.Selection = opts.ChangeSelection()
	if opts.Failed != "" {
		opts, err = NarrowToFailed(opts)
		if err != nil {
			return nil, err
		}
	}

	var allResults []*linters.LinterResult
	for _, g := range GroupFilesByGitRoot(opts) {
		groupOpts := opts
		groupOpts.WorkDir = g.GitRoot
		groupOpts.Files = g.Files
		results, err := Execute(groupOpts)
		allResults = append(allResults, results...)
		if err != nil {
			return allResults, err
		}
	}

	if opts.Baseline != "" {
		baselineSnap, baselineErr := baseline.LoadSnapshot(opts.Baseline)
		if baselineErr != nil {
			return nil, fmt.Errorf("--baseline: %w", baselineErr)
		}
		baseline.FilterNewViolations(allResults, baseline.ExtractViolationKeys(baselineSnap.Lint))
	}
	return allResults, nil
}

// NarrowToFailed rewrites opts to re-run only the linters/files that had
// violations in the snapshot at opts.Failed. It clears opts.Failed so a
// subsequent Run does not narrow a second time. opts.Failed must already be a
// resolved path; the CLI resolves the `--failed` auto-sentinel before calling.
func NarrowToFailed(opts Options) (Options, error) {
	failedPath := opts.Failed
	snapshot, err := baseline.LoadSnapshot(failedPath)
	if err != nil {
		return opts, fmt.Errorf("--failed: %w", err)
	}
	results := snapshot.Lint
	if len(opts.Linters) > 0 {
		selected := map[string]bool{}
		for _, name := range opts.Linters {
			name = strings.TrimSpace(name)
			if canonical := linterAliases[name]; canonical != "" {
				name = canonical
			}
			selected[name] = true
		}
		results = slices.DeleteFunc(slices.Clone(results), func(result *linters.LinterResult) bool {
			return result == nil || !selected[result.Linter]
		})
	}
	linterNames, files := baseline.ExtractFailedLintTargets(results)
	if len(linterNames) == 0 {
		return opts, fmt.Errorf("--failed: no lint violations found in %s", failedPath)
	}
	opts.Linters = linterNames
	if len(files) > 0 {
		opts.Files = files
	}
	opts.Failed = ""
	logger.Infof("--failed: narrowed to linters=%v files=%d from %s", linterNames, len(files), failedPath)
	return opts, nil
}

// Execute runs all applicable linters and returns their results. Reusable by
// both the lint command and the test --lint flag.
func Execute(opts Options) ([]*linters.LinterResult, error) {
	if err := opts.Configure(); err != nil {
		return nil, err
	}
	_, err := ParseRuleExclusions(opts.Exclude)
	if err != nil {
		return nil, err
	}
	if err := opts.captureConfigDir(); err != nil {
		return nil, err
	}
	if opts.WorkDir == "" {
		opts.WorkDir, _ = os.Getwd()
	}

	_, err = parseTimeout(opts.Timeout)
	if err != nil {
		return nil, err
	}

	registry, err := opts.registry()
	if err != nil {
		return nil, err
	}
	requestedLinters, explicit, err := resolveRequestedLinters(registry, opts.Linters)
	if err != nil {
		return nil, err
	}
	requestedLinters = slices.DeleteFunc(requestedLinters, func(name string) bool { return slices.Contains(opts.RemoteLinters, name) })
	if err := checkPassThrough(requestedLinters, opts.PassThroughArgs); err != nil {
		return nil, err
	}
	if err := validateTags(registry, requestedLinters, opts.Tags); err != nil {
		return nil, err
	}

	opts, skip, err := opts.WithChanges()
	if err != nil || skip {
		return nil, err
	}

	group := clicky.StartGroup[*linters.LinterResult](testui.LintTaskGroupName, clickytask.WithConcurrency(1))
	defer func() {
		// A group that never got a task stays pending, so the UI would show lint running forever.
		if len(group.GetTasks()) == 0 {
			group.Cancel()
		}
	}()
	ctx := opts.runContext()
	if opts.Prepare && opts.Preparation == nil {
		opts.Preparation = prepare.NewSession(nil)
	}
	plan, err := opts.plan(ctx, registry, requestedLinters, explicit)
	if err != nil {
		return nil, err
	}
	return plan.run(ctx, group, opts)
}

func (o Options) runContext() context.Context {
	if o.Context != nil {
		return o.Context
	}
	return context.Background()
}

// plan is the invocations of the requested linters, those of a dispatched run
// not yet prepared.
func (o Options) plan(ctx context.Context, registry *linters.Registry, requested []string, explicit bool) (*lintPlan, error) {
	plan := &lintPlan{options: o, progress: &lintProgress{report: o.Progress}, root: lintGitRoot(o.WorkDir), explicit: explicit, single: len(requested) == 1}
	var err error
	if plan.dispatched, err = o.dispatches(plan.root); err != nil {
		return nil, err
	}
	for _, name := range requested {
		linter, ok := registry.Get(name)
		if !ok {
			// resolveRequestedLinters already validated every name; hitting
			// this path means the registry was mutated mid-flight.
			return nil, fmt.Errorf("internal: linter %q missing from registry", name)
		}

		invocations, err := partitionInvocations(resolveLinterInvocations(linter, o), o)
		if err != nil {
			return nil, err
		}
		if len(invocations) == 0 {
			logger.V(2).Infof("Skipping %s: no project roots found", linter.Name())
			continue
		}

		if err := plan.schedule(ctx, o, linter, invocations); err != nil {
			return nil, err
		}
	}
	return plan, nil
}

type lintPlan struct {
	options          Options
	progress         *lintProgress
	root             string
	explicit, single bool
	dispatched       bool // Options.Dispatcher places the jobs
	results          []*linters.LinterResult
	jobs             []*lintJob
	elsewhere        []string // linters with a unit that ran on another machine

	mu    sync.Mutex
	tasks []clickytask.TypedTask[*linters.LinterResult]
}

type lintJob struct {
	inv    linterInvocation
	opts   linters.RunOptions
	source Options // the invocation's options, for ready
	config verify.GavelConfig
	// covers are the projects below this one it lints too, if it can run.
	covers []linterInvocation
}

// ready prepares the job's project and finds its executable. The result is nil
// unless the linter cannot run: then it has the error, or is Skipped with the
// reason.
func (j *lintJob) ready(ctx context.Context, gitRoot string) (*linters.LinterResult, error) {
	name := j.inv.linter.Name()
	if j.source.Prepare {
		environment, err := j.source.Preparation.Ensure(ctx, prepare.Target{Category: "lint", Name: name, WorkDir: j.inv.projectRoot, Root: gitRoot, Config: j.config})
		if err != nil {
			return nil, err
		}
		j.inv.environment = environment
	}
	executable, reason, err := j.inv.resolveExecutable(ctx, gitRoot, j.config, false)
	switch {
	case err != nil:
		return &linters.LinterResult{Linter: name, WorkDir: j.inv.projectRoot, Error: err.Error()}, nil
	case reason != "":
		logger.V(2).Infof("Skipping %s at %s: %s", name, j.inv.projectRoot, reason)
		return &linters.LinterResult{Linter: name, Skipped: true, Error: reason}, nil
	}
	j.opts.Executable = executable
	j.opts.Runtime = (processruntime.Options{Env: j.inv.environment.Variables()}).Merge(j.source.Runtime)
	return nil, nil
}

func (p *lintPlan) schedule(ctx context.Context, opts Options, linter linters.Linter, invocations []linterInvocation) error {
	anyScheduled := false
	var skipped *linters.LinterResult
	var scheduledRoots []string
	for _, inv := range invocations {
		if len(opts.Files) == 0 && isInvocationCovered(inv, scheduledRoots) {
			p.cover(inv)
			logger.V(2).Infof("Skipping %s at %s: covered by scheduled ancestor", linter.Name(), inv.projectRoot)
			continue
		}
		opts, projectCfg, exclusions, timeout, err := inv.configuration(opts)
		if err != nil {
			return err
		}
		if ok, reason := shouldSelectLinter(inv.projectRoot, projectCfg, linter, p.explicit); !ok {
			logger.V(2).Infof("Skipping %s at %s: %s", linter.Name(), inv.projectRoot, reason)
			if linter.Name() == "betterleaks" && !anyScheduled {
				p.results = append(p.results, &linters.LinterResult{
					Linter:  linter.Name(),
					Skipped: true,
					Error:   reason,
				})
			}
			continue
		}
		inv, scopes, err := scopeInvocation(inv, opts)
		if err != nil {
			return err
		}
		if inv.skip {
			logger.V(2).Infof("Skipping %s at %s: no requested file matches its includes", linter.Name(), inv.projectRoot)
			continue
		}
		job := &lintJob{inv: inv, source: opts, config: projectCfg, opts: linters.RunOptions{
			Schema: opts.Schema, RemoteSchemas: opts.RemoteSchemas, SchemaExplicit: opts.OptionFields["schema"],
			Scopes:               scopes,
			RuleExclusions:       exclusions,
			NativeRuleExclusions: exclusions.NativeFor(linter.Name(), p.single),
			WorkDir:              inv.projectRoot, ConfigDir: opts.ConfigDir,
			Files:   inv.files,
			Ignores: opts.Ignore, Generated: opts.Generated, Tags: opts.Tags,
			Fix:       opts.Fix,
			NoCache:   opts.NoCache,
			Timeout:   timeout,
			ForceJSON: true,
			ExtraArgs: opts.PassThroughArgs,
			OutputTee: opts.OutputTee,
		}}
		if !p.dispatched {
			unrunnable, err := job.ready(ctx, p.root)
			if err != nil {
				return err
			}
			if unrunnable != nil && unrunnable.Skipped {
				skipped = cmp.Or(skipped, unrunnable)
				continue
			}
			if unrunnable != nil {
				p.results = append(p.results, unrunnable)
				anyScheduled = true
				continue
			}
		}

		p.progress.scheduled()
		p.jobs = append(p.jobs, job)
		scheduledRoots = append(scheduledRoots, inv.projectRoot)
		anyScheduled = true
	}
	if !anyScheduled && skipped != nil {
		p.results = append(p.results, skipped)
	}
	return nil
}

// start adds a job to the group; parent also cancels it.
func (p *lintPlan) start(parent context.Context, group clickytask.TypedGroup[*linters.LinterResult], job *lintJob) clickytask.TypedTask[*linters.LinterResult] {
	task := group.Add(job.inv.linter.Name(), func(ctx commonsContext.Context, t *clickytask.Task) (*linters.LinterResult, error) {
		runCtx := mergeContexts(ctx, parent)
		if p.dispatched {
			return p.runReady(runCtx, t, job)
		}
		return p.lint(runCtx, t, job), nil
	})
	p.mu.Lock()
	defer p.mu.Unlock()
	p.tasks = append(p.tasks, task)
	return task
}

func (p *lintPlan) lint(ctx context.Context, t *clickytask.Task, job *lintJob) *linters.LinterResult {
	result := linters.RunLinterWithTask(ctx, t, job.inv.linter, job.opts)
	result.WorkDir = job.inv.projectRoot
	if job.inv.configDir != "" {
		linters.FilterViolationsByUserScope([]*linters.LinterResult{result}, job.inv.projectRoot, configScopes(job.inv, nil))
	}
	p.progress.finished()
	return result
}

// run returns the results of the jobs that ran here, even when dispatching the
// others failed.
func (p *lintPlan) run(ctx context.Context, group clickytask.TypedGroup[*linters.LinterResult], opts Options) ([]*linters.LinterResult, error) {
	var dispatchErr error
	if p.dispatched {
		dispatchErr = p.dispatch(ctx, group, opts.Dispatcher)
	} else {
		for _, job := range p.jobs {
			p.start(ctx, group, job)
		}
	}
	allResults := p.results
	if len(p.jobs) == 0 && len(allResults) == 0 && opts.Selection.Active() {
		logger.Infof("Change selection: no applicable lint work")
	}
	// Wait for the entire group (handles dynamically queued tasks and the
	// concurrency semaphore correctly) before harvesting individual results.
	group.WaitFor()
	if err := p.progress.done(); err != nil {
		return nil, err
	}
	for _, task := range p.tasks {
		result, err := task.GetResult()
		if err != nil && dispatchErr == nil {
			return nil, err
		}
		if result != nil {
			allResults = append(allResults, result)
		}
	}
	if p.dispatched {
		allResults = p.withoutRepeatedSkips(allResults)
	}

	scopeFiles := opts.Files
	if opts.Selection.Active() {
		scopeFiles = nil
	}
	if err := applyPostLintFilters(allResults, opts.WorkDir, scopeFiles); err != nil {
		return nil, err
	}
	return allResults, dispatchErr
}

// applyPostLintFilters runs the three post-filters every caller of Execute
// wants in the same order: user-supplied scope (drops violations outside the
// requested file set), gitignore (drops violations on gitignored paths, except
// in files named explicitly in files), then .gavel.yaml lint.ignore rules.
// workDir is used to resolve relative scope
// entries and to locate the layered .gavel.yaml; each result's own WorkDir is
// used for gitignore discovery and absolute-path relativization inside
// FilterIgnoredViolations.
func applyPostLintFilters(results []*linters.LinterResult, workDir string, files []string) error {
	if len(results) == 0 {
		return nil
	}
	for _, result := range results {
		if result == nil {
			continue
		}
		if dropped := linters.FilterViolationsByUserScope([]*linters.LinterResult{result}, workDir, resultScopes(result, workDir, files)); dropped > 0 {
			logger.Infof("Filtered %d violations outside requested paths in %s", dropped, workDir)
		}
	}
	named := make(map[string]struct{}, len(files))
	for _, file := range files {
		named[resolveLintPath(workDir, file)] = struct{}{}
	}
	filtered, err := linters.FilterViolationsByGitIgnoreInResults(results, named)
	if err != nil {
		return fmt.Errorf("filter gitignored lint violations: %w", err)
	}
	if filtered > 0 {
		logger.Infof("Filtered %d gitignored violations in %s", filtered, workDir)
	}
	if workDir == "" {
		for _, result := range results {
			linters.AssignFingerprints(result)
		}
		return nil
	}
	return FilterConfiguredViolations(results, workDir)
}

// Group is one git root and the files (relative to it) scoped to that root.
type Group struct {
	GitRoot string
	Files   []string
}

// GroupFilesByGitRoot buckets opts.Files by their enclosing git root so each
// bucket runs against a single repository. With no files, it returns a single
// group rooted at opts.WorkDir.
func GroupFilesByGitRoot(opts Options) []Group {
	if len(opts.Files) == 0 {
		return []Group{{GitRoot: opts.WorkDir}}
	}

	groups := make(map[string][]string)
	var order []string
	for _, f := range opts.Files {
		abs := resolveLintPath(opts.WorkDir, f)

		dir := abs
		if info, err := os.Stat(abs); err != nil || !info.IsDir() {
			base, _ := doublestar.SplitPattern(filepath.ToSlash(abs))
			dir = filepath.FromSlash(base)
		}

		gitRoot := utils.FindGitRoot(dir)
		if gitRoot == "" {
			gitRoot = dir
		}

		if _, ok := groups[gitRoot]; !ok {
			order = append(order, gitRoot)
		}
		// Preserve both files and directories as-passed. The linter fan-out
		// (resolveLinterInvocations) uses directory entries as project-root
		// seeds and individual files as bucketing keys.
		rel, err := filepath.Rel(gitRoot, abs)
		if err != nil {
			rel = abs
		}
		groups[gitRoot] = append(groups[gitRoot], rel)
	}

	result := make([]Group, 0, len(order))
	for _, root := range order {
		result = append(result, Group{GitRoot: root, Files: groups[root]})
	}
	return result
}

// DryRun prints the shell command each selected linter would run, without
// executing anything. It loops over every git root discovered from opts.Files
// so multi-repo inputs each print their own plan.
func DryRun(opts Options) error {
	if err := opts.Configure(); err != nil {
		return err
	}
	if _, err := ParseRuleExclusions(opts.Exclude); err != nil {
		return err
	}
	if err := opts.captureConfigDir(); err != nil {
		return err
	}
	opts.Selection = opts.ChangeSelection()
	for _, g := range GroupFilesByGitRoot(opts) {
		groupOpts := opts
		groupOpts.WorkDir = g.GitRoot
		groupOpts.Files = g.Files
		if err := dryRunGroup(groupOpts); err != nil {
			return err
		}
	}
	return nil
}

// dryRunGroup mirrors the filter logic in Execute for a single git root.
// Linters that are registered but filtered out (no matching files or not on
// PATH) are printed with a skipped reason so users see the full picture.
// Project-rooted linters print one line per discovered project root.
func dryRunGroup(opts Options) error {
	_, err := ParseRuleExclusions(opts.Exclude)
	if err != nil {
		return err
	}
	logger.Infof("🔍 Dry-run mode: showing what would be executed")
	logger.Infof("")

	if opts.WorkDir == "" {
		opts.WorkDir, _ = os.Getwd()
	}
	_, err = parseTimeout(opts.Timeout)
	if err != nil {
		return err
	}
	opts, skip, err := opts.WithChanges()
	if err != nil || skip {
		return err
	}

	registry, err := opts.registry()
	if err != nil {
		return err
	}
	requestedLinters, explicit, err := resolveRequestedLinters(registry, opts.Linters)
	if err != nil {
		return err
	}
	if err := checkPassThrough(requestedLinters, opts.PassThroughArgs); err != nil {
		return err
	}
	if err := validateTags(registry, requestedLinters, opts.Tags); err != nil {
		return err
	}

	for _, name := range requestedLinters {
		linter, ok := registry.Get(name)
		if !ok {
			testrunner.PrintDryRunSkipped("lint", name, "unknown linter")
			continue
		}

		invocations := resolveLinterInvocations(linter, opts)
		invocations, err = partitionInvocations(invocations, opts)
		if err != nil {
			return err
		}
		if len(invocations) == 0 {
			testrunner.PrintDryRunSkipped("lint", linter.Name(), "no project roots found")
			continue
		}

		_, ok = linter.(linters.DryRunner)
		if !ok && !linters.IsInProcess(linter) {
			testrunner.PrintDryRunSkipped("lint", linter.Name(), "no DryRunCommand support")
			continue
		}

		var scheduledRoots []string
		for _, inv := range invocations {
			if len(opts.Files) == 0 && isInvocationCovered(inv, scheduledRoots) {
				testrunner.PrintDryRunSkipped("lint", linter.Name()+" @ "+inv.projectRoot, "covered by scheduled ancestor")
				continue
			}
			opts, projectCfg, exclusions, timeout, err := inv.configuration(opts)
			if err != nil {
				return err
			}
			if ok, reason := shouldSelectLinter(inv.projectRoot, projectCfg, linter, explicit); !ok {
				testrunner.PrintDryRunSkipped("lint", linter.Name()+" @ "+inv.projectRoot, reason)
				continue
			}
			inv, scopes, err := scopeInvocation(inv, opts)
			if err != nil {
				return err
			}
			if inv.skip {
				testrunner.PrintDryRunSkipped("lint", linter.Name()+" @ "+inv.projectRoot, "no requested file matches its includes")
				continue
			}
			executable, reason, err := inv.resolveExecutable(opts.Context, lintGitRoot(opts.WorkDir), projectCfg, true)
			if err != nil {
				return err
			}
			if reason != "" {
				testrunner.PrintDryRunSkipped("lint", linter.Name()+" @ "+inv.projectRoot, reason)
				continue
			}

			runOpts := linters.RunOptions{Schema: opts.Schema, RemoteSchemas: opts.RemoteSchemas, SchemaExplicit: opts.OptionFields["schema"],
				Scopes:               scopes,
				RuleExclusions:       exclusions,
				NativeRuleExclusions: exclusions.NativeFor(linter.Name(), len(requestedLinters) == 1),
				WorkDir:              inv.projectRoot, ConfigDir: opts.ConfigDir,
				Executable: executable,
				Files:      inv.files,
				Ignores:    opts.Ignore, Generated: opts.Generated, Tags: opts.Tags,
				Fix:     opts.Fix,
				NoCache: opts.NoCache,
				Timeout: timeout, Runtime: opts.Runtime,
				ForceJSON: true,
				ExtraArgs: opts.PassThroughArgs,
			}
			cmdName, args, err := linters.PrepareCommand(linter, runOpts)
			if err != nil {
				return err
			}
			testrunner.PrintDryRunCommand("lint", linter.Name(), cmdName, args, inv.projectRoot)
			caller := opts.Runtime
			if timeout > 0 {
				value := timeout.String()
				caller.Timeout = &value
			}
			runtime, _, err := projectCfg.RuntimeFor("lint", linter.Name(), caller)
			if err != nil {
				return err
			}
			if summary := runtime.Summary().String(); summary != "" {
				logger.Infof("  runtime: %s", summary)
			}
			scheduledRoots = append(scheduledRoots, inv.projectRoot)
		}
	}
	return opts.preview(registry, requestedLinters, explicit)
}

// mergeContexts derives a child context that is cancelled when either parent
// fires. parent may be nil, in which case primary is returned unchanged.
func mergeContexts(primary commonsContext.Context, parent context.Context) commonsContext.Context {
	if parent == nil {
		return primary
	}
	child, cancel := context.WithCancel(primary)
	go func() {
		select {
		case <-parent.Done():
			cancel()
		case <-child.Done():
		}
	}()
	return commonsContext.NewContext(child)
}
