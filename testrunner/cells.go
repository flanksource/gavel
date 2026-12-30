package testrunner

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"hash/fnv"
	"maps"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/processruntime"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/verify"
)

// cellScope narrows one cell's run to the packages and fixture files that are its own.
type cellScope struct {
	// claimed are other partitions' absolute paths, which this cell leaves to them.
	claimed        map[Framework][]string
	cell           string
	partitionPaths bool
	failures       map[Framework][]parsers.Test
	source         string
	multipleRoots  bool
	// shard counts from 1 to shards; shards below 2 is no sharding.
	shard, shards int
	draw          *shardDraw
}

// Roots run sequentially within one cell and share its shard allocation.
type shardDraw struct {
	assigned, elsewhere bool
	delegated           map[rerunPackage]bool
	// dispatched is set when RunOptions.Dispatcher ran packages elsewhere, which leaves this
	// machine's run without their results.
	dispatched bool
}

func (d *shardDraw) delegate(pkg rerunPackage) {
	if d.delegated == nil {
		d.delegated = map[rerunPackage]bool{}
	}
	d.delegated[pkg] = true
}

func (s cellScope) narrows() bool { return len(s.claimed) > 0 || s.shards > 1 }

// claims reports whether path, absolute, belongs to another partition.
func (s cellScope) claims(fw Framework, path string) bool {
	for _, claimed := range s.claimed[fw] {
		claimed = strings.TrimSuffix(strings.TrimSuffix(filepath.ToSlash(claimed), "/..."), "/")
		if packageIgnored(filepath.ToSlash(path), []string{claimed}) {
			return true
		}
	}
	return false
}

// takes returns the items of this shard. Sorted items are dealt out in turn, so shards differ in
// size by at most one; the deal starts at a shard root picks, so a repository of many one-package
// roots doesn't give them all to the first shard.
func (s cellScope) takes(root string, items []string) []string {
	if s.shards < 2 {
		return items
	}
	hash := fnv.New32a()
	_, _ = hash.Write([]byte(filepath.ToSlash(root)))
	start := int(uint64(hash.Sum32()) % uint64(s.shards))
	sorted := slices.Sorted(slices.Values(items))
	var taken []string
	for i, item := range sorted {
		if (start+i)%s.shards == s.shard-1 {
			taken = append(taken, item)
		}
	}
	return taken
}

// parseShard reads --shard's "2/3".
func parseShard(value string) (shard, shards int, err error) {
	left, right, ok := strings.Cut(value, "/")
	if ok {
		shard, err = strconv.Atoi(left)
		if err == nil {
			shards, err = strconv.Atoi(right)
		}
	}
	if !ok || err != nil || shards < 1 || shard < 1 || shard > shards {
		return 0, 0, fmt.Errorf("--shard %q: want <shard>/<shards>, such as 2/3", value)
	}
	return shard, shards, nil
}

func runSuite(opts RunOptions) (any, error) {
	if opts.Failed != "" {
		var err error
		opts.scope.failures, opts.scope.source, err = failedTestsByFramework(opts.Dirs.StateRoot, opts.Failed)
		if err != nil {
			return nil, err
		}
	}
	if opts.Shard != "" {
		shard, shards, err := parseShard(opts.Shard)
		if err != nil {
			return nil, err
		}
		opts.scope.shard, opts.scope.shards = shard, shards
	}
	cells, err := opts.cells()
	if err != nil {
		return nil, err
	}
	switch {
	case opts.Cell != "":
		// A run of one cell is that cell's machine: its results aren't put under a node, since
		// whoever runs the cells labels them.
		result, err := runCell(opts.forCell(cells[0]))
		if tests, ok := result.([]parsers.Test); ok && opts.Rerun.WorkDir == "" {
			for i := range tests {
				tests[i].Cell = opts.Cell
			}
		}
		return result, err
	case len(cells) > 0:
		return runCells(opts, cells)
	default:
		return runCell(opts)
	}
}

func runCell(opts RunOptions) (any, error) {
	draw := &shardDraw{}
	opts.scope.draw = draw
	if opts.Failed != "" && opts.scope.cell != "" {
		opts.scope.failures = opts.scope.failuresForCell()
		if len(opts.scope.failures) == 0 {
			return nil, fmt.Errorf("--failed: no failures recorded in cell %s", opts.scope.cell)
		}
	}
	result, err := runPaths(opts)
	if err == nil && opts.Failed != "" && !opts.DryRun {
		tests, _ := result.([]parsers.Test)
		err = opts.checkRerun(tests)
	}
	allowEmpty := opts.DryRun || opts.hasChangeSelector() || opts.UIRAllowEmpty || opts.ExactPackages || draw.dispatched || (draw.elsewhere && !draw.assigned)
	return requireExecutedTests(result, err, allowEmpty)
}

// cells are the cells of .gavel.yaml this run is made of; nil runs the suite once, whole.
//
// A run of the whole repository covers every matrix combination and partition. One narrowed to
// paths or to earlier failures repeats only those tests, in each combination. Shards exist to
// spread a suite over machines, so only a run of one cell (--cell) or --shard takes them.
func (opts RunOptions) cells() ([]verify.TestCell, error) {
	if opts.NoMatrix && opts.Cell != "" {
		return nil, fmt.Errorf("--cell runs one cell of the matrix that --no-matrix turns off; pass one of them")
	}
	if opts.Shard != "" && opts.Cell != "" {
		return nil, fmt.Errorf("--cell names its own shard; drop --shard")
	}
	name := cmp.Or(opts.Rerun.Cell, opts.Cell)
	// A fixture resumed from one of its steps runs in the cell it ran in.
	fixturesOnly := opts.FixturesOnly && (opts.FixtureResume == nil || name == "")
	if opts.NoMatrix || fixturesOnly || opts.FixtureRunner != nil || opts.CoverDir != "" || opts.UIRSkippable != nil {
		if opts.Cell != "" {
			return nil, fmt.Errorf("--cell can't be combined with a fixture-only run, coverage or --uir-export")
		}
		return nil, nil
	}
	// A rerun can be in a nested module, whose own .gavel.yaml may not have the run's cells.
	config, err := verify.LoadGavelConfig(cmp.Or(opts.Rerun.WorkDir, opts.WorkDir))
	if err != nil {
		return nil, err
	}
	local := config.Test
	local.Shards = 0
	local.Partitions = slices.Clone(local.Partitions)
	for i := range local.Partitions {
		local.Partitions[i].Shards = 0
	}
	if name != "" {
		if opts.Rerun.Cell != "" {
			cells, err := localCellIndex(local)
			if err != nil {
				return nil, err
			}
			if cell, ok := cells[name]; ok {
				if opts.rerunsChosenTests() {
					cell = settingsOf(cell)
				}
				return []verify.TestCell{cell}, nil
			}
		}
		cell, err := config.Test.Cell(name)
		if opts.rerunsChosenTests() {
			cell = settingsOf(cell)
		}
		return []verify.TestCell{cell}, err
	}
	if opts.Failed != "" {
		if cells, err := opts.failedCells(local, config.Test); err != nil || len(cells) > 0 {
			return cells, err
		}
	}
	if opts.narrowed() {
		local.Partitions = nil
	}
	return local.Cells()
}

// narrowed reports a run of chosen tests, or of a directory below the repository, which partitions
// of the whole repository can't split.
func (opts RunOptions) narrowed() bool {
	if opts.rerunsChosenTests() || opts.OptionFields["paths"] || opts.Failed != "" || opts.PR != "" || len(opts.Frameworks) > 0 && opts.OptionFields["framework"] {
		return true
	}
	return opts.Dirs.GitRoot != "" && filepath.Clean(opts.WorkDir) != filepath.Clean(opts.Dirs.GitRoot)
}

// RerunSource is where chosen tests are rerun from.
type RerunSource struct {
	// WorkDir is the work dir of the run that had the tests; "" is a run that is no rerun.
	WorkDir string
	// Cell names the cell of that run whose node the tests are below, and their results go back to.
	Cell string
}

// rerunsChosenTests reports a rerun of the packages or the fixture file it names.
func (opts RunOptions) rerunsChosenTests() bool {
	return opts.Rerun.WorkDir != "" && (len(opts.StartingPaths) > 0 || opts.FixtureResume != nil)
}

// settingsOf is cell without its share of the suite: the environment, frameworks and tags that
// tests already chosen from it run with.
func settingsOf(cell verify.TestCell) verify.TestCell {
	cell.Shard, cell.Shards, cell.Claimed = 0, 0, nil
	if cell.Partition != nil {
		partition := *cell.Partition
		partition.Paths = nil
		cell.Partition = &partition
	}
	return cell
}

// forCell is the run of one cell.
func (opts RunOptions) forCell(cell verify.TestCell) RunOptions {
	opts.OptionFields = maps.Clone(opts.OptionFields)
	if opts.OptionFields == nil {
		opts.OptionFields = map[string]bool{}
	}
	opts.scope.claimed = cell.Claimed
	opts.scope.cell = cell.Name
	if cell.Shards > 0 {
		opts.scope.shard, opts.scope.shards = cell.Shard, cell.Shards
	}
	if env := cell.Env(); len(env) > 0 {
		opts.Runtime = opts.Runtime.Merge(processruntime.Options{Env: env})
		// The run cache knows a package by its content, not by the environment it passed in.
		opts.Cache = false
	}
	if partition := cell.Partition; partition != nil {
		if len(partition.Paths) > 0 {
			opts.scope.partitionPaths = true
			opts.StartingPaths, opts.OptionFields["paths"] = partition.Paths, true
		}
		if len(partition.Frameworks) > 0 {
			opts.Frameworks, opts.OptionFields["framework"] = partition.Frameworks, true
		}
		if len(partition.Tags) > 0 {
			opts.Tags, opts.OptionFields["tags"] = append(slices.Clone(opts.Tags), partition.Tags...), true
		}
	}
	return opts
}

// cellParallelism is how many cells run at once: each already runs up to four packages at a time.
func cellParallelism(configured int) int {
	if configured > 0 {
		return configured
	}
	return max(1, runtime.NumCPU()/4)
}

// runCells runs every cell and returns one node per cell. A cell that can't run, or whose shard
// drew no packages, doesn't stop the others.
func (opts RunOptions) ownsFramework(fw Framework) bool {
	return !slices.Contains(opts.RemoteFrameworks, string(fw)) &&
		(len(opts.AssignedFrameworks) == 0 || slices.Contains(opts.AssignedFrameworks, string(fw)))
}

func (opts RunOptions) assignedCells(cells []verify.TestCell) ([]verify.TestCell, error) {
	if len(opts.RemoteFrameworks)+len(opts.AssignedFrameworks) == 0 {
		return cells, nil
	}
	var assigned []verify.TestCell
	for _, cell := range cells {
		if cell.Partition != nil && len(cell.Partition.Frameworks) > 0 {
			part := *cell.Partition
			part.Frameworks = nil
			for _, name := range cell.Partition.Frameworks {
				fw, err := parsers.ParseFramework(name)
				if err != nil {
					return nil, err
				}
				if opts.ownsFramework(fw) {
					part.Frameworks = append(part.Frameworks, name)
				}
			}
			if len(part.Frameworks) == 0 {
				continue
			}
			cell.Partition = &part
		}
		assigned = append(assigned, cell)
	}
	return assigned, nil
}

func runCells(base RunOptions, cells []verify.TestCell) (any, error) {
	cells, err := base.assignedCells(cells)
	if err != nil {
		return nil, err
	}
	config, err := verify.LoadGavelConfig(base.WorkDir)
	if err != nil {
		return nil, err
	}
	ctx := base.Context
	if ctx == nil {
		ctx = context.Background()
	}
	parallel := cellParallelism(config.Test.Parallel)
	logger.Infof("Running %d test cells, %d at a time", len(cells), min(parallel, len(cells)))

	var mu sync.Mutex
	nodes := make([]*parsers.Test, len(cells))
	errs := make([]error, len(cells))
	merged := func() []parsers.Test {
		var tree []parsers.Test
		for _, node := range nodes {
			if node != nil {
				tree = append(tree, *node)
			}
		}
		return tree
	}
	slot := make(chan struct{}, parallel)
	var wg sync.WaitGroup
	for i, cell := range cells {
		wg.Go(func() {
			select {
			case slot <- struct{}{}:
				defer func() { <-slot }()
			case <-ctx.Done():
				errs[i] = fmt.Errorf("test cell %s: %w", cell.Name, ctx.Err())
				return
			}
			opts := base.forCell(cell)
			var summary parsers.TestSummary
			var results []parsers.Test
			if base.SummaryOut != nil {
				opts.SummaryOut = &summary
			}
			if base.ResultsOut != nil {
				opts.ResultsOut = &results
			}
			var relayed sync.WaitGroup
			opts.Updates = nil
			if base.Updates != nil {
				updates := make(chan []parsers.Test, 16)
				opts.Updates = updates
				relayed.Go(func() {
					for tests := range updates {
						mu.Lock()
						nodes[i] = new(cellNode(cell.Name, tests))
						sendTestUpdate(base.Updates, merged())
						mu.Unlock()
					}
				})
			}
			result, err := runCell(opts)
			if opts.Updates != nil {
				close(opts.Updates)
				relayed.Wait()
			}
			mu.Lock()
			defer mu.Unlock()
			if base.SummaryOut != nil {
				*base.SummaryOut = base.SummaryOut.Add(summary)
			}
			if base.ResultsOut != nil {
				*base.ResultsOut = append(*base.ResultsOut, results...)
			}
			if tests, ok := result.([]parsers.Test); ok && len(tests) > 0 {
				nodes[i] = new(cellNode(cell.Name, tests))
			}
			if err != nil {
				errs[i] = fmt.Errorf("test cell %s: %w", cell.Name, err)
			}
			sendTestUpdate(base.Updates, merged())
		})
	}
	wg.Wait()
	return merged(), errors.Join(errs...)
}

// cellNode puts a cell's tests under one node named after it, whose status rolls theirs up.
func cellNode(name string, tests []parsers.Test) parsers.Test {
	node := wrapExecutionRootTree("", "", tests)
	node.Name, node.Cell, node.WorkDir = name, name, ""
	return node
}

// ownPackages drops the packages other cells run. failedElsewhere reports a --failed run that this
// cell has none of the failed packages of.
func (o *TestOrchestrator) ownPackages(packagesByFramework map[Framework][]string) (failedElsewhere bool, err error) {
	if !o.scope.narrows() {
		if o.scope.draw != nil {
			for _, pkgs := range packagesByFramework {
				if len(pkgs) > 0 {
					o.scope.draw.assigned = true
					break
				}
			}
		}
		return false, nil
	}
	root, err := o.scopeRoot()
	if err != nil {
		return false, err
	}
	all := maps.Clone(packagesByFramework)
	// Dealt out over all frameworks at once: a package with Go and Ginkgo tests runs as one.
	unclaimed := map[string]bool{}
	for fw, packages := range packagesByFramework {
		for _, pkg := range packages {
			if !o.scope.claims(fw, o.absolute(pkg)) {
				unclaimed[pkg] = true
			}
		}
	}
	taken := o.scope.takes(root+"\x00packages", slices.Collect(maps.Keys(unclaimed)))
	if len(taken) < len(unclaimed) && o.scope.draw != nil {
		o.scope.draw.elsewhere = true
	}
	for framework, packages := range packagesByFramework {
		own := slices.DeleteFunc(slices.Clone(packages), func(pkg string) bool {
			return !slices.Contains(taken, pkg) || o.scope.claims(framework, o.absolute(pkg))
		})
		if o.Failed != "" && o.scope.draw != nil {
			for _, pkg := range packages {
				if !slices.Contains(own, pkg) {
					o.scope.draw.delegate(o.rerunPackage(framework, o.WorkDir, pkg))
				}
			}
		}
		if len(own) != len(packages) {
			// The batch must name its packages rather than test ./...
			o.configurationScoped = true
			logger.Infof("[%s] %d of %d packages are this cell's", framework, len(own), len(packages))
		}
		if packagesByFramework[framework] = own; len(own) == 0 {
			delete(packagesByFramework, framework)
		}
	}
	away, err := o.failedElsewhere(all, packagesByFramework)
	if !away && len(taken) > 0 && o.scope.draw != nil {
		o.scope.draw.assigned = true
	}
	return away, err
}

// failedElsewhere reports a --failed run of a cell that owns none of the packages that failed. all
// are the packages of every cell, which must have one of them, and own this cell's.
func (o *TestOrchestrator) failedElsewhere(all, own map[Framework][]string) (bool, error) {
	if o.Failed == "" {
		return false, nil
	}
	failed, _, err := o.filterFailedPackages(all, o.remoteFrameworks)
	if err != nil {
		return false, err
	}
	for framework, packages := range failed {
		if slices.ContainsFunc(packages, func(pkg string) bool { return slices.Contains(own[framework], pkg) }) {
			return false, nil
		}
	}
	return true, nil
}

// ownFixtures drops the fixture files other cells run. declares reports whether a file has fixtures
// at all: a discovery glob also matches markdown without any, which leaves another shard no tests.
func (o *TestOrchestrator) ownFixtures(files []string, declares func(file string) bool) ([]string, error) {
	if !o.scope.narrows() {
		return files, nil
	}
	root, err := o.scopeRoot()
	if err != nil {
		return nil, err
	}
	unclaimed := slices.DeleteFunc(slices.Clone(files), func(file string) bool { return o.scope.claims(parsers.Fixture, o.absolute(file)) })
	taken := o.scope.takes(root+"\x00fixtures", unclaimed)
	if o.scope.shards > 1 && o.scope.draw != nil {
		for _, file := range unclaimed {
			if declares(file) {
				if slices.Contains(taken, file) {
					o.scope.draw.assigned = true
				} else {
					o.scope.draw.elsewhere = true
				}
			}
		}
	}
	return taken, nil
}

// scopeRoot names the orchestrator's work dir the same way on every machine: relative to the run's.
func (o *TestOrchestrator) scopeRoot() (string, error) {
	base := o.runtimeConfigDir
	if base == "" {
		return "", nil
	}
	root, err := filepath.Rel(base, o.absolute("."))
	if err != nil {
		return "", fmt.Errorf("name the shard's root %s: %w", o.WorkDir, err)
	}
	return root, nil
}

func (o *TestOrchestrator) absolute(path string) string {
	if !filepath.IsAbs(path) {
		path = filepath.Join(o.WorkDir, path)
	}
	if absolute, err := filepath.Abs(path); err == nil {
		return absolute
	}
	return path
}
