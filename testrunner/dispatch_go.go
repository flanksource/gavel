package testrunner

import (
	"context"
	"errors"
	"fmt"
	"go/build"
	"os"
	osexec "os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/flanksource/gavel/prepare"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/testrunner/runners"
)

// SameFilesOn reports whether a build with tags takes the same files of the Go
// package in dir, its tests included, on goos and goarch as on this machine.
// Packages it imports are not compared.
func SameFilesOn(dir, goos, goarch string, tags []string) (bool, error) {
	here, there := build.Default, build.Default
	there.GOOS, there.GOARCH = goos, goarch
	here.BuildTags, there.BuildTags = tags, tags
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ours, err := here.MatchFile(dir, entry.Name())
		if err != nil {
			return false, fmt.Errorf("evaluate build constraints for %s: %w", filepath.Join(dir, entry.Name()), err)
		}
		theirs, err := there.MatchFile(dir, entry.Name())
		if err != nil {
			return false, fmt.Errorf("evaluate build constraints for %s: %w", filepath.Join(dir, entry.Name()), err)
		}
		if ours != theirs {
			return false, nil
		}
	}
	return true, nil
}

// outcomes are how the packages of a dispatched batch ended. unfinished ones
// failed, were interrupted or never started.
func (batch goBatchExecution) outcomes(output string, paths map[string]string, unfinished []string) (map[string]packageOutcome, error) {
	if !batch.plan.admit.dispatched() {
		return nil, nil
	}
	runs, err := parsers.GoPackageRuns(strings.NewReader(output))
	if err != nil {
		return nil, err
	}
	outcomes := map[string]packageOutcome{}
	for _, pkg := range paths {
		outcomes[pkg] = packageOutcome{failed: slices.Contains(unfinished, pkg)}
	}
	for _, run := range runs {
		if pkg, ok := paths[run.Package]; ok {
			outcomes[pkg] = packageOutcome{elapsed: run.Duration, cached: run.Cached, failed: run.Failed || outcomes[pkg].failed}
		}
	}
	return outcomes, nil
}

// untestedPackages are what the ./... of an undispatched run would compile
// beside the discovered packages; none if it would not use ./... It lists them
// with the runtime of the first discovered package.
func (o *TestOrchestrator) untestedPackages(ctx context.Context, packages map[Framework][]string, options map[Framework]runners.TestOptions) ([]string, error) {
	discovered, _ := sortedGoPackages(packages)
	if !o.wholeGoRun() || len(discovered) == 0 {
		return nil, nil
	}
	framework := parsers.GoTest
	if len(packages[framework]) == 0 {
		framework = parsers.Ginkgo
	}
	first := firstPackage([]Framework{framework}, packages)
	if !o.DryRun {
		if err := o.preparePackages(ctx, []Framework{framework}, first); err != nil {
			return nil, err
		}
	}
	runtime, opts, err := o.goPackageOptions(framework, first[framework][0], options[framework])
	if err != nil {
		return nil, err
	}
	args := []string{"list", "-e", "-f", "{{.Dir}}"}
	if len(opts.Tags) > 0 {
		args = append(args, "-tags="+strings.Join(opts.Tags, ","))
	}
	selector := "./..."
	if !o.Recursive {
		selector = "."
	}
	cmd := osexec.CommandContext(ctx, prepare.ResolveExecutable("go", runtime.Env["PATH"]), append(args, selector)...)
	cmd.Dir = o.absolute(".")
	cmd.Env = cmd.Environ()
	for name, value := range runtime.Env {
		cmd.Env = append(cmd.Env, name+"="+value)
	}
	output, err := cmd.Output()
	if err != nil {
		var exit *osexec.ExitError
		if errors.As(err, &exit) {
			err = fmt.Errorf("%w: %s", err, strings.TrimSpace(string(exit.Stderr)))
		}
		return nil, fmt.Errorf("list the packages of %s: %w", o.WorkDir, err)
	}
	known := map[string]bool{}
	for _, pkg := range discovered {
		known[o.absolute(pkg)] = true
	}
	var untested []string
	for dir := range strings.Lines(string(output)) {
		if dir = strings.TrimSpace(dir); dir == "" || known[dir] {
			continue
		}
		rel, err := filepath.Rel(o.absolute("."), dir)
		if err != nil {
			return nil, err
		}
		untested = append(untested, "./"+filepath.ToSlash(rel))
	}
	return untested, nil
}
