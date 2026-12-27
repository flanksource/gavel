package main

import (
	"bufio"
	"fmt"
	"go/build"
	"go/build/constraint"
	"os"
	"path/filepath"
	"slices"
	"strings"

	gavelgit "github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/testrunner/outline"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

func nameOptions(names []string) []testui.FixtureEditOption {
	options := make([]testui.FixtureEditOption, 0, len(names))
	for _, name := range names {
		options = append(options, testui.FixtureEditOption{Value: name, Label: name})
	}
	return options
}

// refOptions lists what a step can count its changes from: local edits, staged
// files, then the repository's branches and tags, the newest first.
func refOptions(root string) ([]testui.FixtureEditOption, error) {
	refs, err := gavelgit.ListRefs(root)
	if err != nil {
		return nil, fmt.Errorf("list refs: %w", err)
	}
	options := []testui.FixtureEditOption{
		{Value: "HEAD", Label: "HEAD", Description: "Local edits only"},
		{Value: "staged", Label: "staged", Description: "Staged files only"},
	}
	for _, ref := range refs {
		options = append(options, testui.FixtureEditOption{Value: ref.Name, Label: ref.Name, Description: ref.Kind})
	}
	return options, nil
}

// Build tags the toolchain sets itself, which a step has no reason to.
var toolchainTags = []string{
	"unix", "cgo", "gc", "gccgo", "race", "msan", "asan", "ignore", "purego",
	"aix", "android", "darwin", "dragonfly", "freebsd", "illumos", "ios", "js", "linux", "netbsd", "openbsd", "plan9", "solaris", "wasip1", "windows",
	"386", "amd64", "arm", "arm64", "loong64", "mips", "mips64", "mips64le", "mipsle", "ppc64", "ppc64le", "riscv64", "s390x", "wasm",
}

// buildTagOptions offers the build tags the outlined Go tests are behind, with
// how many files each is in.
func buildTagOptions(root string, report *outline.Report) ([]testui.FixtureEditOption, error) {
	files := map[string][]string{}
	for _, test := range report.Leaves() {
		if filepath.Ext(test.File) != ".go" || files[test.File] != nil {
			continue
		}
		tags, err := fileBuildTags(filepath.Join(root, test.File))
		if err != nil {
			return nil, fmt.Errorf("read build tags: %w", err)
		}
		files[test.File] = tags
	}
	counts := map[string]int{}
	for _, tags := range files {
		for _, tag := range tags {
			counts[tag]++
		}
	}
	options := []testui.FixtureEditOption{}
	for tag, count := range counts {
		noun := "test files"
		if count == 1 {
			noun = "test file"
		}
		options = append(options, testui.FixtureEditOption{Value: tag, Label: tag, Description: fmt.Sprintf("%d %s", count, noun)})
	}
	slices.SortFunc(options, func(a, b testui.FixtureEditOption) int { return strings.Compare(a.Value, b.Value) })
	return options, nil
}

// fileBuildTags is the tags of a Go file's //go:build line, never nil.
func fileBuildTags(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close() //nolint:errcheck
	tags := []string{}
	lines := bufio.NewScanner(file)
	for lines.Scan() {
		line := strings.TrimSpace(lines.Text())
		if strings.HasPrefix(line, "package ") {
			break
		}
		if !constraint.IsGoBuild(line) {
			continue
		}
		expr, err := constraint.Parse(line)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		return constraintTags(expr, tags), nil
	}
	return tags, lines.Err()
}

func constraintTags(expr constraint.Expr, tags []string) []string {
	switch expr := expr.(type) {
	case *constraint.AndExpr:
		return constraintTags(expr.Y, constraintTags(expr.X, tags))
	case *constraint.OrExpr:
		return constraintTags(expr.Y, constraintTags(expr.X, tags))
	case *constraint.NotExpr:
		return constraintTags(expr.X, tags)
	case *constraint.TagExpr:
		own := slices.Contains(toolchainTags, expr.Tag) || slices.Contains(build.Default.ReleaseTags, expr.Tag)
		if !own && !slices.Contains(tags, expr.Tag) {
			tags = append(tags, expr.Tag)
		}
	}
	return tags
}
