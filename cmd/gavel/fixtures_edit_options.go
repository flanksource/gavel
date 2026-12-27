package main

import (
	"cmp"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/flanksource/repomap"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/telltale"
	"github.com/flanksource/gavel/testrunner/outline"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/utils"
)

// maxFixtureEditFiles bounds what a file picker lists of one repository.
const maxFixtureEditFiles = 20000

// fixtureEditorOptions lists what a field of a step can be. Test and lint steps
// run from the repository's root unless they name a directory, and the other kinds name files from the
// fixture's own folder, which req.Path is.
func fixtureEditorOptions(ctx context.Context, req testui.FixtureEditOptionsRequest) ([]testui.FixtureEditOption, error) {
	root, err := editorStepDir(req)
	if err != nil {
		return nil, err
	}
	switch req.Field {
	case "tests", "packages":
		report, err := fixtureEditorTests(ctx, root, req)
		if err != nil {
			return nil, err
		}
		if req.Field == "packages" {
			return testPackageOptions(report), nil
		}
		return testOptions(report), nil
	case "build-tags":
		report, err := fixtureEditorTests(ctx, root, req)
		if err != nil {
			return nil, err
		}
		return buildTagOptions(root, report)
	case "refs":
		return refOptions(root)
	case "hook-kinds":
		return nameOptions(fixtures.DefaultHooks.Names()), nil
	case "step-kinds":
		return nameOptions(fixtures.DefaultKinds.Names()), nil
	case "root-files":
		return fileOptions(root, "")
	case "files":
		return fileOptions(req.Path, stepText(req.Step, "kind"))
	case "agents", "operations", "captures":
		return telltaleOptions(ctx, req)
	}
	return nil, fmt.Errorf("no options for %q", req.Field)
}

// editorStepDir is where a test or lint step runs: its cwd from the fixture's
// folder, its work-dir from gavel's own, or the root of the repository.
func editorStepDir(req testui.FixtureEditOptionsRequest) (string, error) {
	root := cmp.Or(repomap.FindGitRoot(req.Path), req.Path)
	if dir := stepText(req.Step, "cwd"); dir != "" {
		dir = strings.NewReplacer("{{.GIT_ROOT_DIR}}", root, "${GIT_ROOT_DIR}", root, "$GIT_ROOT_DIR", root).Replace(dir)
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(req.Path, dir)
		}
		return editorWorkDir(dir)
	}
	if dir := stepText(req.Step, "work-dir"); dir != "" {
		return editorWorkDir(dir)
	}
	return root, nil
}

// editorWorkDir is where a step's work-dir is for a run the editor starts:
// relative to the folder gavel runs in.
func editorWorkDir(dir string) (string, error) {
	if strings.Contains(dir, "{{") || strings.Contains(dir, "$") {
		return "", fmt.Errorf("the working directory %s is only known when the fixture runs", dir)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if info, err := os.Stat(abs); err != nil || !info.IsDir() {
		return "", fmt.Errorf("the working directory %s is not a folder", abs)
	}
	return abs, nil
}

func stepText(step map[string]any, key string) string {
	text, _ := step[key].(string)
	return text
}

func stepList(step map[string]any, key string) []string {
	items, _ := step[key].([]any)
	list := make([]string, 0, len(items))
	for _, item := range items {
		if text, ok := item.(string); ok && text != "" {
			list = append(list, text)
		}
	}
	return list
}

// fixtureEditorTests outlines the tests of the step's frameworks, under its
// paths when its tests are wanted.
func fixtureEditorTests(ctx context.Context, root string, req testui.FixtureEditOptionsRequest) (*outline.Report, error) {
	opts := outline.Options{Context: ctx, WorkDir: root, StateRoot: root}
	if req.Field != "packages" {
		for _, item := range stepList(req.Step, "paths") {
			opts.Paths = append(opts.Paths, cmp.Or(strings.TrimSuffix(strings.TrimSuffix(item, "..."), "/"), "."))
		}
	}
	names := stepList(req.Step, "framework")
	if len(names) == 0 {
		names = []string{"go", "ginkgo", "jest", "vitest", "playwright"}
	}
	for _, name := range names {
		framework, err := outline.ParseFramework(name)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(opts.Frameworks, framework) {
			opts.Frameworks = append(opts.Frameworks, framework)
		}
	}
	report, err := outline.Build(opts)
	if err != nil {
		return nil, fmt.Errorf("list tests: %w", err)
	}
	return report, nil
}

// testOptions offers each test as the pattern that focuses it alone. A Go
// test's is anchored; the others match a name with its suites before it.
func testOptions(report *outline.Report) []testui.FixtureEditOption {
	options := []testui.FixtureEditOption{}
	seen := map[string]bool{}
	for _, test := range report.Leaves() {
		if test.Dynamic {
			continue
		}
		name := strings.Join(append(slices.Clone(test.Suite), test.Name), " ")
		pattern := regexp.QuoteMeta(name)
		if test.Framework == parsers.GoTest {
			pattern = "^" + regexp.QuoteMeta(test.Name) + "$"
		}
		if seen[pattern] {
			continue
		}
		seen[pattern] = true
		options = append(options, testui.FixtureEditOption{Value: pattern, Label: name, Description: test.File})
	}
	return options
}

// testPackageOptions offers each folder holding tests, with how many it has.
func testPackageOptions(report *outline.Report) []testui.FixtureEditOption {
	counts := map[string]int{}
	for _, test := range report.Leaves() {
		counts[path.Dir(filepath.ToSlash(test.File))]++
	}
	options := []testui.FixtureEditOption{}
	for dir, count := range counts {
		label := "./" + strings.TrimPrefix(dir, "./")
		if dir == "." {
			label = "."
		}
		noun := "tests"
		if count == 1 {
			noun = "test"
		}
		options = append(options, testui.FixtureEditOption{Value: label, Label: label, Description: fmt.Sprintf("%d %s", count, noun)})
	}
	slices.SortFunc(options, func(a, b testui.FixtureEditOption) int { return strings.Compare(a.Value, b.Value) })
	return options
}

// The files each kind of step can name.
var kindFiles = map[string][]string{
	"facet":      {".tsx", ".mdx", ".jsx"},
	"form":       {".tsx", ".mdx"},
	"playwright": {".ts", ".js", ".mjs", ".mts"},
}

// fileOptions lists the files under dir that git does not ignore, placed in
// their folders.
func fileOptions(dir, kind string) ([]testui.FixtureEditOption, error) {
	options := []testui.FixtureEditOption{}
	err := utils.WalkGitIgnoredBounded(dir, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		if wanted := kindFiles[kind]; wanted != nil && !slices.Contains(wanted, filepath.Ext(file)) {
			return nil
		}
		rel, err := filepath.Rel(dir, file)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		options = append(options, testui.FixtureEditOption{Value: rel, Label: rel, Tree: strings.Split(rel, "/")})
		if len(options) >= maxFixtureEditFiles {
			return fs.SkipAll
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("list files under %s: %w", dir, err)
	}
	return options, nil
}

// telltaleOptions asks the step's Telltale server, or TELLTALE_URL's.
func telltaleOptions(ctx context.Context, req testui.FixtureEditOptionsRequest) ([]testui.FixtureEditOption, error) {
	lookup := telltale.Lookup{Server: cmp.Or(stepText(req.Step, "server"), req.Env["TELLTALE_URL"], os.Getenv("TELLTALE_URL")), Token: stepText(req.Step, "token")}
	if strings.Contains(lookup.Server, "{{") || strings.Contains(lookup.Server, "$") {
		return nil, fmt.Errorf("the server %s is only known when the fixture runs", lookup.Server)
	}
	options := []testui.FixtureEditOption{}
	switch req.Field {
	case "agents":
		agents, err := lookup.Agents(ctx)
		for _, agent := range agents {
			options = append(options, testui.FixtureEditOption{Value: agent.ID, Label: agent.ID, Description: strings.TrimSpace(agent.Service + " " + agent.Version)})
		}
		return options, err
	case "operations":
		operations, err := lookup.Operations(ctx, stepText(req.Step, "agent"))
		for _, operation := range operations {
			description := cmp.Or(operation.Title, operation.Description)
			if operation.Mutates {
				description += " (changes the process)"
			}
			options = append(options, testui.FixtureEditOption{Value: operation.Name, Label: operation.Name, Description: strings.TrimSpace(description), Schema: operation.ParamsSchema})
		}
		return options, err
	default:
		captures, err := lookup.Captures(ctx)
		for _, capture := range captures {
			options = append(options, testui.FixtureEditOption{Value: capture.Name, Label: capture.Name, Description: capture.Summary})
		}
		return options, err
	}
}
