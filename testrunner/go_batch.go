package testrunner

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	osexec "os/exec"
	"path/filepath"
	"reflect"
	goruntime "runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/anmitsu/go-shlex"
	"github.com/flanksource/clicky/exec"
	"github.com/flanksource/clicky/task"
	commonsCtx "github.com/flanksource/commons/context"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/processruntime"
	"github.com/flanksource/gavel/slots"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/testrunner/runners"
	"github.com/flanksource/gavel/traces"
	"github.com/flanksource/gavel/utils"
)

type goBatchPlan struct {
	runtime   processruntime.Options
	opts      runners.TestOptions
	key       string
	packages  []string
	ginkgo    []string
	targets   []string
	skipEmpty []string
	framework Framework
	// coverProfile, when set, is the -coverprofile the batch writes.
	coverProfile string
	admit        admission
}

// goBatchCount numbers the batches' coverage profiles under CoverDir.
var goBatchCount atomic.Int64

// unfocusedGoRun reports a run whose Go packages one ./... can name. A
// dispatched run's cannot: it would also run those that went elsewhere.
func (o *TestOrchestrator) unfocusedGoRun() bool {
	return !o.dispatched && o.wholeGoRun()
}

func (o *TestOrchestrator) wholeGoRun() bool {
	return !o.configurationScoped && len(o.StartingPaths) == 0 && (len(o.Frameworks) == 0 || o.UIRRunAll) && len(o.Ignore) == 0 &&
		!o.hasChangeSelector() && o.Failed == "" && len(o.PassThroughArgs) == 0 && o.Focus == "" && o.UIRSkippable == nil
}

// goPackageOptions is a Go-family package's options: its framework's, then
// the package's .gavel.yaml, then the UIR-proved skips.
func (o *TestOrchestrator) goPackageOptions(framework Framework, pkg string, opts runners.TestOptions) (processruntime.Options, runners.TestOptions, error) {
	runtime, configured, err := o.runtimeFor(framework, pkg)
	if err != nil {
		return runtime, opts, err
	}
	opts, err = configured.Merge(opts)
	if err != nil {
		return runtime, opts, fmt.Errorf("%s %s: %w", framework, pkg, err)
	}
	if framework == parsers.GoTest && o.scope.claims(parsers.Ginkgo, o.absolute(pkg)) {
		bootstrap, err := runners.GinkgoBootstrap(o.absolute(pkg), opts.Tags)
		if err != nil && !errors.Is(err, runners.ErrNoGinkgoBootstrap) {
			return runtime, opts, err
		}
		if bootstrap != "" {
			opts.Skip = opts.Skip.Merge(runners.FileSelection{Exact: []string{bootstrap}})
		}
	}
	if skippable := o.UIRSkippable[pkg]; framework == parsers.GoTest && len(skippable) > 0 {
		opts.Skip = opts.Skip.Merge(runners.FileSelection{Exact: skippable})
	}
	if environment, ok := o.environment(framework, pkg); ok {
		runtime = (processruntime.Options{Env: environment.Variables()}).Merge(runtime)
	}
	runtime.Slots = runtime.Slots.ForTool("go")
	return runtime, opts, nil
}

// goBatchKey groups packages that can share one go test command: the same
// options and, when the options filter tests, the same framework (go test
// and Ginkgo spell filters differently) and the same selected files.
func goBatchKey(framework Framework, pkg string, opts runners.TestOptions) (string, error) {
	opts.Packages = nil
	files, err := opts.PackageFiles(pkg, false)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(opts)
	if err != nil {
		return "", err
	}
	key := string(data)
	ginkgoExtra := slices.ContainsFunc(opts.ExtraArgs, func(arg string) bool { return strings.HasPrefix(strings.TrimLeft(arg, "-"), "ginkgo.") })
	if !opts.Focus.Empty() || !opts.Skip.Empty() || !opts.Files.Empty() || opts.LabelFilter != "" || ginkgoExtra {
		key += "|" + string(framework)
	}
	if len(files) > 0 || opts.GinkgoOnly && opts.GoRun == "" {
		key += "|" + pkg + ":" + strings.Join(files, ",")
	}
	return key, nil
}

func addGoBatch(plans []goBatchPlan, plan goBatchPlan, framework Framework, pkg string) []goBatchPlan {
	index := slices.IndexFunc(plans, func(p goBatchPlan) bool {
		return p.key == plan.key && reflect.DeepEqual(p.runtime, plan.runtime)
	})
	if index < 0 {
		plan.framework = framework
		plans = append(plans, plan)
		index = len(plans) - 1
	}
	if !slices.Contains(plans[index].packages, pkg) {
		plans[index].packages = append(plans[index].packages, pkg)
		plans[index].targets = append(plans[index].targets, pkg)
	}
	if framework == parsers.Ginkgo && !slices.Contains(plans[index].ginkgo, pkg) {
		plans[index].ginkgo = append(plans[index].ginkgo, pkg)
	}
	return plans
}

func (o *TestOrchestrator) planGoBatches(packagesByFramework map[Framework][]string, optsByFramework map[Framework]runners.TestOptions, unfocused bool) ([]goBatchPlan, error) {
	all, _ := sortedGoPackages(packagesByFramework)
	if len(all) == 0 {
		return nil, nil
	}
	var bases []goBatchPlan
	for _, framework := range []Framework{parsers.GoTest, parsers.Ginkgo} {
		for _, pkg := range packagesByFramework[framework] {
			runtime, opts, err := o.goPackageOptions(framework, pkg, optsByFramework[framework])
			if err != nil {
				return nil, err
			}
			key, err := goBatchKey(framework, pkg, opts)
			if err != nil {
				return nil, err
			}
			bases = addGoBatch(bases, goBatchPlan{runtime: runtime, opts: opts, key: key}, framework, pkg)
		}
	}
	if unfocused && len(bases) == 1 {
		return o.planUnfocusedGoBatch(bases[0])
	}
	var plans []goBatchPlan
	for _, base := range bases {
		for _, pkg := range base.packages {
			framework, opts := parsers.GoTest, base.opts
			if slices.Contains(base.ginkgo, pkg) {
				framework = parsers.Ginkgo
				opts.GinkgoOnly = base.framework == parsers.Ginkgo && !o.WholeSuites && !o.wholeSuites[pkg]
			} else {
				opts = o.benchOptions(pkg, opts)
			}
			key, err := goBatchKey(framework, pkg, opts)
			if err != nil {
				return nil, err
			}
			plans = addGoBatch(plans, goBatchPlan{runtime: base.runtime, opts: opts, key: key, skipEmpty: o.untested}, framework, pkg)
		}
	}
	return plans, nil
}

func (o *TestOrchestrator) planUnfocusedGoBatch(base goBatchPlan) ([]goBatchPlan, error) {
	selector := "./..."
	if !o.Recursive {
		selector = "."
	}
	plans := []goBatchPlan{base}
	plans[0].targets = []string{selector}
	for _, pkg := range base.packages {
		if slices.Contains(base.ginkgo, pkg) {
			continue
		}
		opts := o.benchOptions(pkg, base.opts)
		if opts.Bench == base.opts.Bench {
			continue
		}
		plans[0].skipEmpty = append(plans[0].skipEmpty, pkg)
		key, err := goBatchKey(parsers.GoTest, pkg, opts)
		if err != nil {
			return nil, err
		}
		plans = addGoBatch(plans, goBatchPlan{runtime: base.runtime, opts: opts, key: key}, parsers.GoTest, pkg)
	}
	return plans, nil
}

// acquireGoBatchSlots takes up to one slot per test binary the batch would run
// at once (-p) and returns the -p it may use: 0 with slots disabled, else at most the
// granted count, the count of the lease this process runs under, or the plan's
// admission.
func (o *TestOrchestrator) acquireGoBatchSlots(ctx commonsCtx.Context, plan goBatchPlan) (*slots.Lease, int, error) {
	inherited, err := slots.Inherited()
	if err != nil {
		return nil, 0, err
	}
	// A pushed job's lease binds it even where slots are not configured.
	if !plan.runtime.Slots.Enabled() && inherited == 0 && !plan.admit.dispatched() {
		return nil, 0, nil
	}
	wanted, err := goBatchParallelism(plan)
	if err != nil {
		return nil, 0, err
	}
	if plan.admit.dispatched() {
		wanted = min(wanted, plan.admit.slots)
	}
	lease, err := o.acquireSlots(ctx, slots.Request{Limits: plan.runtime.Slots, WorkDir: o.WorkDir, Command: "go test " + strings.Join(plan.targets, " "), Count: wanted}, plan.admit)
	if err != nil {
		return lease, 0, err
	}
	if granted := cmp.Or(lease.Count(), inherited); granted > 0 && granted < wanted {
		logger.Infof("Downgraded go test parallelism from %d to %d to fit available slots", wanted, granted)
		return lease, granted, nil
	}
	return lease, wanted, nil
}

func (o *TestOrchestrator) runGoBatch(ctx commonsCtx.Context, t *task.Task, plan goBatchPlan) (packageResult, error) {
	lease, parallel, err := o.acquireGoBatchSlots(ctx, plan)
	if err != nil {
		return packageResult{}, err
	}
	defer func() {
		if err := lease.Close(); err != nil {
			logger.Errorf("release test slots: %v", err)
		}
	}()
	if o.CoverDir != "" {
		plan.coverProfile = filepath.Join(o.CoverDir, fmt.Sprintf("batch-%d.out", goBatchCount.Add(1)))
	}
	process, err := o.buildGoBatchCommand(plan, parallel)
	if err != nil {
		return packageResult{}, err
	}
	process.WithTask(t)
	if o.OutputTee != nil {
		utils.AnnounceCommand(o.OutputTee, process.Cwd, append([]string{process.Cmd}, process.Args...))
		stderr, flush := o.goCache.tee(o.OutputTee)
		process.Stream(o.OutputTee, stderr)
		defer func() {
			if err := flush(); err != nil {
				logger.Errorf("write go test output: %v", err)
			}
		}()
	}
	t.SetName(formatRunningCommand(process.Cmd, process.Args))
	process.WithEnv(lease.Env()).WithEnv(testProcessEnv)
	o.goCache.instrument(process)
	result, err := o.executeGoBatch(ctx, process, lease, plan)
	if err != nil {
		return packageResult{}, err
	}
	suites := result.testResults
	var firstFail *parsers.Test
	if suites.All().Sum().Failed > 0 {
		firstFail = firstFailingLeaf(suites)
	}
	t.SetName(formatPackageLabel(parsers.GoTest, fmt.Sprintf("%d packages", len(plan.packages)), suites.All().Sum(), firstFail))
	t.SetDescription("")
	if firstFail != nil {
		t.Failed()
	} else {
		t.Success()
	}
	return result, nil
}

func (o *TestOrchestrator) executeGoBatch(ctx commonsCtx.Context, process *exec.Process, lease *slots.Lease, plan goBatchPlan) (packageResult, error) {
	started := time.Now()
	// --test-timeout bounds each package, not the batch: the process itself
	// is held only to the run's --timeout.
	budget := o.packageTimeout(process)
	var deadlines *goPackageDeadlines
	var deadlineKill atomic.Bool
	if budget > 0 {
		deadlines = newGoPackageDeadlines(budget, process, func() { deadlineKill.Store(true); _ = process.KillTree() })
		process.Stream(deadlines, io.Discard)
	}
	progress, err := o.newGoBatchProgress(plan)
	if err != nil {
		return packageResult{}, err
	}
	if progress != nil {
		process.Stream(progress, io.Discard)
	}
	var watch testPressureWatch
	if plan.runtime.Slots.Adaptive {
		watch = func(ctx context.Context, running func() bool) error {
			err := lease.WatchTest(ctx, running)
			if err != nil && deadlines != nil {
				deadlines.disarm()
			}
			return err
		}
	}
	runContext, cancel, supervision := o.superviseProcess(ctx, process, strings.Join(plan.targets, " "), 0, watch)
	defer cancel()
	if o.SigquitDumper != nil {
		defer o.SigquitDumper.watch(process)()
	}
	span, err := o.beginProcessSpan()
	if err != nil {
		return packageResult{}, err
	}
	result := process.WithContext(runContext).Run().Result()
	cancel()
	if err := lease.Close(); err != nil {
		return packageResult{}, err
	}
	var dumped []goTestBinary
	if deadlines != nil {
		deadlines.stop()
		dumped = deadlines.Dumped()
	}
	if supervision.TimedOut() {
		dumped = append(dumped, supervision.Dumped()...)
	}
	if result == nil {
		return packageResult{}, fmt.Errorf("go test produced no process result")
	}
	usage, err := span.usage(process.Pid())
	if err != nil {
		return packageResult{}, err
	}
	return o.collectGoBatch(goBatchExecution{
		plan: plan, result: result, interrupted: supervision.interrupted,
		command: process.Cmd + " " + strings.Join(process.Args, " "), pid: process.Pid(),
		started: started, usage: usage, budget: budget, deadlines: deadlines, dumped: dumped,
		stop: goBatchStop{Supervised: supervision.TimedOut(), DeadlineKill: deadlineKill.Load(),
			RunTimedOut: o.Context != nil && errors.Is(o.Context.Err(), context.DeadlineExceeded)},
	})
}

type goBatchExecution struct {
	plan        goBatchPlan
	result      *exec.ExecResult
	interrupted error
	command     string
	pid         int
	started     time.Time
	usage       traces.ProcessUsage
	budget      time.Duration
	deadlines   *goPackageDeadlines
	dumped      []goTestBinary
	stop        goBatchStop
}

func (batch goBatchExecution) packageTimedOut(importPath string) bool {
	return batch.deadlines != nil && batch.deadlines.TimedOut(importPath)
}

func (o *TestOrchestrator) collectGoBatch(batch goBatchExecution) (packageResult, error) {
	output := batch.result.Stdout
	if batch.interrupted != nil {
		// The final write can end halfway through a JSON event after a group kill.
		output = output[:strings.LastIndexByte(output, '\n')+1]
	}
	stderr, err := o.goCache.collect(output, batch.result.Stderr)
	if err != nil {
		return packageResult{}, err
	}
	batch.result.Stderr = stderr
	parsed, err := parsers.ParseGoTestBatch(strings.NewReader(output), o.WorkDir, nil)
	if err != nil {
		return packageResult{}, err
	}
	importPaths := make([]string, 0, len(parsed))
	for importPath := range parsed {
		importPaths = append(importPaths, importPath)
	}
	paths, err := resolveGoBatchPaths(o.WorkDir, batch.plan.packages, importPaths)
	if err != nil {
		return packageResult{}, err
	}

	var suites parsers.TestSuiteResults
	interruptionReported := false
	var undumped, unfinished []string
	marker := fmt.Sprintf("killed by gavel test-timeout supervisor after %s", time.Since(batch.started).Round(time.Millisecond))
	plan := batch.plan
	for importPath, pkgPath := range paths {
		packageSuites, interrupted, notRun := batch.packageSuites(parsed, importPath, pkgPath, interruptionReported)
		interruptionReported = interruptionReported || interrupted
		if (len(plan.targets) == 1 && plan.targets[0] == "./..." && !slices.Contains(plan.packages, pkgPath) || slices.Contains(plan.skipEmpty, pkgPath)) && emptyGoPackage(packageSuites) {
			continue
		}
		inFlight := o.finalizeGoBatchPackage(batch, goBatchPackage{
			importPath: importPath, path: pkgPath, notRun: notRun, sharedProcess: len(paths) > 1, marker: marker, suites: packageSuites,
		})
		if inFlight && !o.checkpointTimeoutDump(pkgPath, packageSuites, batch.dumped) {
			undumped = append(undumped, pkgPath)
		}
		suites = append(suites, packageSuites...)
		if notRun || packageSuites.All().Sum().Failed > 0 {
			unfinished = append(unfinished, pkgPath)
		}
		if o.streamer != nil {
			for _, suite := range packageSuites {
				o.streamer.CompletePackage(pkgPath, suite.Framework, parsers.TestSuiteResults{suite})
			}
		}
	}
	if batch.interrupted != nil && !interruptionReported {
		pkgPath := "."
		if len(plan.packages) > 0 {
			pkgPath = plan.packages[0]
		}
		interrupted := interruptedGoPackage(plan, pkgPath, "", batch.result, batch.interrupted, false).apply(nil)
		stampAttempts(interrupted, attemptStamp{RunKind: o.RunKind, Started: batch.started, Ended: time.Now(), PID: batch.pid, ExitCode: batch.result.ExitCode, Usage: batch.usage})
		suites = append(suites, interrupted...)
		if o.streamer != nil {
			o.streamer.CompletePackage(pkgPath, interrupted[0].Framework, interrupted)
		}
	}
	if len(undumped) > 0 {
		slices.Sort(undumped)
		logger.Warnf("%s", undumpedPackagesWarning(undumped))
	}
	if batch.result.ExitCode != 0 && suites.All().Sum().Failed == 0 {
		suites = append(suites, batch.stop.batchFailure(batch.result))
	}
	outcomes, err := batch.outcomes(output, paths, unfinished)
	return packageResult{framework: parsers.GoTest, testResults: suites, outcomes: outcomes}, err
}

func (batch goBatchExecution) packageSuites(parsed map[string]parsers.TestSuiteResults, importPath, pkgPath string, reported bool) (parsers.TestSuiteResults, bool, bool) {
	notRunReason := batch.stop.notRunReason()
	packageSuites, exists := parsed[importPath]
	packageInterrupted := batch.interrupted != nil &&
		(!exists || slices.ContainsFunc(packageSuites, func(suite parsers.TestResults) bool { return suite.Incomplete })) &&
		!batch.packageTimedOut(importPath)
	notRun := !packageInterrupted && !exists && notRunReason != ""
	switch {
	case packageInterrupted:
		packageSuites = interruptedGoPackage(batch.plan, pkgPath, importPath, batch.result, batch.interrupted, reported).apply(packageSuites)
	case notRun:
		packageSuites = notRunSuites(importPath, notRunReason)
	case !exists:
		packageSuites = parsers.TestSuiteResults{{Framework: parsers.GoTest, ExitCode: batch.result.ExitCode, Stderr: batch.result.Stderr, Tests: parsers.Tests{{
			Name: "Go test execution", Package: importPath, Failed: true, Message: "go test emitted no results for this package",
			Stdout: parsers.GoTestOutputText(batch.result.Stdout)}}}}
	}
	if slices.Contains(batch.plan.ginkgo, pkgPath) && !notRun && !packageInterrupted {
		hasReport := false
		for _, suite := range packageSuites {
			hasReport = hasReport || suite.Framework == parsers.Ginkgo
		}
		if !hasReport && packageSuites.All().Sum().Failed == 0 {
			packageSuites = append(packageSuites, parsers.TestResults{
				Framework: parsers.Ginkgo, ExitCode: 1,
				Tests: parsers.Tests{{Name: "Ginkgo metadata", Package: importPath, Framework: parsers.Ginkgo, Failed: true,
					Message: fmt.Sprintf("package %s passed without Ginkgo metadata", pkgPath)}},
			})
		}
	}
	return packageSuites, packageInterrupted, notRun
}

type goBatchPackage struct {
	importPath    string
	path          string
	notRun        bool
	sharedProcess bool
	marker        string
	suites        parsers.TestSuiteResults
}

func (o *TestOrchestrator) finalizeGoBatchPackage(batch goBatchExecution, pkg goBatchPackage) bool {
	for i := range pkg.suites {
		pkg.suites[i].Command = batch.command
		for j := range pkg.suites[i].Tests {
			pkg.suites[i].Tests[j].PackagePath = pkg.path
			pkg.suites[i].Tests[j].Command = pkg.suites[i].Command
		}
	}
	// Only a package go test was in when the kill came is timed out; one
	// that finished keeps its results, one never started is not run.
	inFlight := false
	switch {
	case batch.packageTimedOut(pkg.importPath):
		inFlight = true
		if message := fmt.Sprintf("exceeded its --test-timeout %s", batch.budget); !markGoPackageTimedOut(pkg.suites, message) {
			addPackageTimeout(pkg.suites, pkg.importPath, message)
		}
	case batch.stop.Supervised && !pkg.notRun:
		_, ran := binaryOf(o.WorkDir, pkg.path, batch.dumped)
		inFlight = cutShort(pkg.suites, pkg.importPath, pkg.marker, ran)
	}
	dedupeGinkgoBootstraps(pkg.suites)
	for i := range pkg.suites {
		stampAttempts(parsers.TestSuiteResults{pkg.suites[i]}, attemptStamp{
			RunKind: o.RunKind, Started: batch.started, Ended: time.Now(), PID: batch.pid,
			ExitCode: pkg.suites[i].ExitCode, Usage: batch.usage, SharedProcess: pkg.sharedProcess,
		})
	}
	return inFlight
}

func interruptedGoPackage(plan goBatchPlan, pkgPath, importPath string, result *exec.ExecResult, cause error, reported bool) interruptedPackage {
	framework := parsers.GoTest
	if slices.Contains(plan.ginkgo, pkgPath) {
		framework = parsers.Ginkgo
	}
	if reported {
		result = &exec.ExecResult{ExitCode: result.ExitCode, Command: result.Command}
	}
	return interruptedPackage{framework: framework, path: pkgPath, importPath: importPath, result: result, cause: cause}
}

func emptyGoPackage(suites parsers.TestSuiteResults) bool {
	if len(suites) != 1 || suites[0].Framework != parsers.GoTest || len(suites[0].Tests) != 1 {
		return false
	}
	return emptyGoResult(suites[0].Tests[0])
}

func emptyGoResult(test parsers.Test) bool {
	return test.Skipped && (test.Name == "No test files" || test.Name == "No tests to run")
}

func resolveGoBatchPaths(workDir string, packages, importPaths []string) (map[string]string, error) {
	prefix, prefixErr := goImportPrefix(workDir)
	rels := make(map[string]string, len(packages))
	for _, pkg := range packages {
		rel := filepath.Clean(pkg)
		if filepath.IsAbs(rel) {
			var err error
			rel, err = filepath.Rel(workDir, rel)
			if err != nil {
				return nil, fmt.Errorf("resolve package %s: %w", pkg, err)
			}
		}
		if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("package %s is outside workdir %s", pkg, workDir)
		}
		rels[pkg] = filepath.ToSlash(rel)
	}
	paths := make(map[string]string, len(packages))
	used := map[string]bool{}
	for _, importPath := range importPaths {
		var matches []string
		longest := 0
		for _, pkg := range packages {
			rel := rels[pkg]
			if used[pkg] {
				continue
			}
			if rel == "." && importPath == prefix || rel != "." && (importPath == prefix+"/"+rel || prefixErr != nil && strings.HasSuffix(importPath, "/"+rel)) {
				if len(rel) > longest {
					matches = nil
					longest = len(rel)
				}
				if len(rel) == longest {
					matches = append(matches, pkg)
				}
			}
		}
		if len(matches) > 1 {
			return nil, fmt.Errorf("ambiguous go test package %s matches %v", importPath, matches)
		}
		if len(matches) == 1 {
			paths[importPath] = matches[0]
			used[matches[0]] = true
		}
	}
	var remainingImports, remainingPackages []string
	for _, importPath := range importPaths {
		if _, ok := paths[importPath]; !ok {
			remainingImports = append(remainingImports, importPath)
		}
	}
	for _, pkg := range packages {
		if !used[pkg] {
			remainingPackages = append(remainingPackages, pkg)
		}
	}
	if prefixErr != nil && len(remainingImports) == 1 && len(remainingPackages) == 1 {
		paths[remainingImports[0]] = remainingPackages[0]
		return paths, nil
	}
	if len(remainingImports) > 0 {
		if prefixErr != nil {
			return nil, prefixErr
		}
		for _, importPath := range remainingImports {
			rel, ok := strings.CutPrefix(importPath, prefix+"/")
			if !ok || rel == "" || filepath.Clean(rel) != rel || strings.HasPrefix(rel, "..") {
				// A dependency outside the module only reaches here when its
				// build failed without go test naming the package it broke.
				paths[importPath] = "build-failure:" + importPath
			} else {
				// A module package nobody requested is one ./... matched or a
				// dependency whose build failed (a go:embed of an unbuilt dir).
				paths[importPath] = "./" + rel
			}
		}
	}
	for _, pkg := range remainingPackages {
		paths["gavel-unreported:"+pkg] = pkg
	}
	return paths, nil
}

func goImportPrefix(workDir string) (string, error) {
	root, err := filepath.Abs(workDir)
	if err != nil {
		return "", err
	}
	for dir := root; ; dir = filepath.Dir(dir) {
		if module, ok := parsers.GoModuleName(dir); ok {
			rel, err := filepath.Rel(dir, root)
			if err != nil {
				return "", err
			}
			if rel == "." {
				return module, nil
			}
			return module + "/" + filepath.ToSlash(rel), nil
		}
		if filepath.Dir(dir) == dir {
			return "", fmt.Errorf("cannot map go test packages: no go.mod above %s", workDir)
		}
	}
}

// goBatchParallelism is how many test binaries a batch wants to run at once:
// explicit -p overrides GOFLAGS, which overrides defaultGoParallelism.
func goBatchParallelism(plan goBatchPlan) (int, error) {
	if plan.opts.Parallel > 0 {
		return plan.opts.Parallel, nil
	}
	flags, ok := plan.runtime.Env["GOFLAGS"]
	if !ok {
		flags = os.Getenv("GOFLAGS")
	}
	if flags == "" {
		cmd := osexec.Command(prepare.ResolveExecutable("go", plan.runtime.Env["PATH"]), "env", "GOFLAGS")
		cmd.Dir = plan.opts.Cwd
		cmd.Env = cmd.Environ()
		for name, value := range plan.runtime.Env {
			cmd.Env = append(cmd.Env, name+"="+value)
		}
		output, err := cmd.Output()
		if err != nil {
			return 0, fmt.Errorf("go env GOFLAGS: %w", err)
		}
		flags = strings.TrimSpace(string(output))
	}
	args, err := shlex.Split(flags, true)
	if err != nil {
		return 0, fmt.Errorf("parse GOFLAGS: %w", err)
	}
	parallel, _ := defaultGoParallelism(plan.runtime.Env)
	for _, arg := range args {
		name, value, _ := strings.Cut(arg, "=")
		if name != "-p" && name != "--p" {
			continue
		}
		parallel, err = strconv.Atoi(value)
		if err != nil || parallel < 1 {
			return 0, fmt.Errorf("GOFLAGS %s: expected a positive number", arg)
		}
	}
	return parallel, nil
}

// goProcessMemory is the memory allowed for each compiler, linker or test binary go test runs at once.
// Large packages need this much to compile or link.
const goProcessMemory = 4 << 30

// containerMemory is replaced in specs.
var containerMemory = slots.ContainerMemory

// defaultGoParallelism is Go's default -p, GOMAXPROCS, which follows a container's CPU limit but not its
// memory limit. limited is set when fewer processes than that fit in the container's memory.
func defaultGoParallelism(env map[string]string) (parallel int, limited bool) {
	parallel = goruntime.GOMAXPROCS(0)
	if n, err := strconv.Atoi(env["GOMAXPROCS"]); err == nil && n > 0 {
		parallel = n
	}
	memory, err := containerMemory()
	if err != nil {
		logger.Warnf("Running %d Go processes at once, as the container's memory limit cannot be read: %v", parallel, err)
		return parallel, false
	}
	if fit := max(1, int(memory/goProcessMemory)); memory > 0 && fit < parallel {
		return fit, true
	}
	return parallel, false
}

// buildGoBatchCommand runs the batch with -p=parallel when parallel is
// positive, replacing the batch's own -p. Otherwise it sets -p only when Go's
// default would not fit the container's memory.
func (o *TestOrchestrator) buildGoBatchCommand(plan goBatchPlan, parallel int) (*exec.Process, error) {
	timeout, err := runtimeTimeout(plan.runtime)
	if err != nil {
		return nil, err
	}
	if parallel == 0 {
		if _, limited := defaultGoParallelism(plan.runtime.Env); limited {
			if parallel, err = goBatchParallelism(plan); err != nil {
				return nil, err
			}
		}
	}
	opts := plan.opts.ForPackages(plan.targets...)
	opts.Timeout = subprocessTimeoutFor(timeout)
	opts.CoverProfile = plan.coverProfile
	if parallel > 0 {
		opts.Parallel = parallel
	}
	process, err := runners.GoTestCommand(opts, plan.ginkgo)
	if err != nil {
		return nil, err
	}
	process.Cmd = prepare.ResolveExecutable(process.Cmd, plan.runtime.Env["PATH"])
	if err := plan.runtime.Apply(process); err != nil {
		return nil, err
	}
	process.WithTimeout(timeout)
	return process, nil
}

func sortedGoPackages(packages map[Framework][]string) (all, ginkgo []string) {
	seen := map[string]bool{}
	for _, fw := range []Framework{parsers.GoTest, parsers.Ginkgo} {
		for _, pkg := range packages[fw] {
			if !seen[pkg] {
				seen[pkg] = true
				all = append(all, pkg)
			}
			if fw == parsers.Ginkgo {
				ginkgo = append(ginkgo, pkg)
			}
		}
	}
	sort.Strings(all)
	sort.Strings(ginkgo)
	return all, ginkgo
}
