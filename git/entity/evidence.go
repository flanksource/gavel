package entity

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/flanksource/clicky/entity"
	"github.com/flanksource/gavel/git/changeset"
	"github.com/flanksource/gavel/snapshots"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/workspace"
)

type CompareOptions struct {
	Target    string `flag:"target" help:"Local target branch or remote-tracking ref to check against base"`
	Base      string `flag:"base" help:"Target commit SHA"`
	Head      string `flag:"head" help:"Candidate commit SHA"`
	Published string `flag:"published" help:"Previous published head SHA"`
	Path      string `flag:"path" help:"Restrict patch to one path"`
}

func (CompareOptions) ClickyActionFlags() {}

type HistoryOptions struct {
	Todo   string `flag:"todo" help:"TODO reference for verification iterations"`
	Head   string `flag:"head" help:"Candidate commit SHA"`
	Run    string `flag:"run" help:"Saved run ID"`
	Before string `flag:"before" help:"Page cursor"`
	Since  string `flag:"since" help:"RFC3339 start time"`
	Path   string `flag:"path" help:"Filter result files by substring"`
	Tree   string `flag:"tree" help:"Only runs on this tree"`
}

func (HistoryOptions) ClickyActionFlags() {}

type Comparison struct {
	Base, Head, Tree, MergeBase, Commits, NewCommits, Files, Patch string
	Truncated                                                      bool
}
type Evidence struct {
	Run       snapshots.RunInfo
	Match     string
	Git       *testui.SnapshotGit
	Scope     map[string]any
	Files     []string
	Changes   []*changeset.ChangeSet
	Error     string
	Results   []string
	Truncated bool
}
type History struct {
	Verifications []Verification
	Items         []Evidence
	Before        string
	Truncated     bool
}

func evidenceActions() []entity.EntityAction {
	readOnly := true
	hints := entity.MCPToolHints{Group: "Verify", ReadOnlyHint: &readOnly}
	actions := []entity.EntityAction{entity.TypedActionWithContext("compare", CompareOptions{}, compareRevision).WithShort("Read candidate commits and patch").WithMethod("GET").WithToolHints(hints)}
	for _, kind := range []string{"test", "lint", "verify"} {
		actions = append(actions, entity.TypedActionWithContext(kind+"-history", HistoryOptions{}, func(ctx context.Context, id string, o HistoryOptions) (History, error) {
			wt, err := worktreeOf(ctx, id)
			if err != nil {
				return History{}, err
			}
			return readEvidence(ctx, wt.Path, kind, o)
		}).WithShort("Read saved "+kind+" execution evidence").WithMethod("GET").WithToolHints(hints))
	}
	return actions
}

var fullRevision = regexp.MustCompile("^[0-9a-f]{40}$")

func revisionGit(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return strings.TrimSpace(string(out)), nil
}
func candidateTree(ctx context.Context, dir, sha string) (string, error) {
	if !fullRevision.MatchString(sha) {
		return "", fmt.Errorf("expected a full candidate SHA")
	}
	head, err := revisionGit(ctx, dir, "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	if head != sha {
		return "", fmt.Errorf("candidate %s differs from HEAD %s", sha, head)
	}
	return revisionGit(ctx, dir, "rev-parse", sha+"^{tree}")
}
func compareRevision(ctx context.Context, id string, o CompareOptions) (Comparison, error) {
	var r Comparison
	wt, err := worktreeOf(ctx, id)
	if err != nil {
		return r, err
	}
	if !fullRevision.MatchString(o.Base) || o.Published != "" && !fullRevision.MatchString(o.Published) {
		return r, fmt.Errorf("expected full base and published SHAs")
	}
	r.Head = o.Head
	if r.Tree, err = candidateTree(ctx, wt.Path, o.Head); err != nil {
		return r, err
	}
	git := func(args ...string) (string, error) { return revisionGit(ctx, wt.Path, args...) }
	r.Base = o.Base
	if o.Target != "" {
		actual, err := git("rev-parse", "--verify", "--end-of-options", o.Target+"^{commit}")
		if err != nil {
			return r, err
		}
		if actual != o.Base {
			return r, fmt.Errorf("target %s points to %s, expected %s", o.Target, actual, o.Base)
		}
	}
	if r.MergeBase, err = git("merge-base", o.Base, o.Head); err != nil {
		return r, err
	}
	if r.Commits, err = git("log", "--format=%H %s", o.Base+".."+o.Head); err != nil {
		return r, err
	}
	if o.Published != "" {
		if r.NewCommits, err = git("rev-list", o.Published+".."+o.Head); err != nil {
			return r, err
		}
	}
	if r.Files, err = git("diff", "--name-status", r.MergeBase, o.Head, "--"); err != nil {
		return r, err
	}
	args := []string{"--literal-pathspecs", "diff", "--no-ext-diff", "--no-textconv", r.MergeBase, o.Head, "--"}
	if o.Path != "" {
		args = append(args, o.Path)
	}
	r.Patch, err = git(args...)
	if len(r.Patch) > 32000 {
		r.Patch = r.Patch[:32000]
		r.Truncated = true
	}
	return r, err
}
func readEvidence(ctx context.Context, dir, kind string, o HistoryOptions) (History, error) {
	var page History
	tree, err := candidateTree(ctx, dir, o.Head)
	if err != nil {
		return page, err
	}
	dirs, err := workspace.Resolve(dir)
	if err != nil {
		return page, err
	}
	if o.Todo != "" {
		if kind != "verify" {
			return page, fmt.Errorf("todo requires verify-history")
		}
		err = page.verificationHistory(ctx, dir, o, tree)
		return page, err
	}
	filterKind := kind
	if kind == "verify" {
		filterKind = snapshots.RunKindFixture
	}
	opts := snapshots.ListRunsOptions{Limit: 10, Before: o.Before, Kind: filterKind, Tree: o.Tree}
	if o.Since != "" {
		if opts.Since, err = time.Parse(time.RFC3339, o.Since); err != nil {
			return page, err
		}
	}
	if o.Run != "" {
		snap, err := snapshots.LoadRun(dirs.StateRoot, o.Run)
		if err != nil {
			return page, err
		}
		info := snapshots.Summarize(*snap, o.Run+".json", "", time.Time{})
		if opts.Matches(info) && (opts.Since.IsZero() || info.Started.After(opts.Since)) {
			page.add(info, snap, kind, o, tree, dir)
		}
		return page, nil
	}
	for {
		runs, err := snapshots.ListRuns(dirs.StateRoot, opts)
		if err != nil {
			return page, err
		}
		for _, info := range runs {
			var snap *testui.Snapshot
			if o.Path != "" {
				snap, err = snapshots.LoadRun(dirs.StateRoot, info.RunID)
				if err != nil {
					return page, err
				}
			}
			page.add(info, snap, kind, o, tree, dir)
			if len(page.Items) == opts.Limit {
				page.Before = info.RunID
				return page, nil
			}
		}
		if len(runs) < opts.Limit {
			return page, nil
		}
		opts.Before = runs[len(runs)-1].RunID
	}
}

func (p *History) add(info snapshots.RunInfo, s *testui.Snapshot, kind string, o HistoryOptions, tree, dir string) {
	e := Evidence{Run: info, Match: "unknown"}
	if rev := info.Revision; rev != nil && rev.Root == dir {
		e.Match = snapshots.Attribution(rev.Start, rev.End, o.Head, tree)
	}
	e.Run.Revision = nil
	if s == nil {
		p.Items = append(p.Items, e)
		return
	}
	e.Git = s.Git
	e.Error = s.Error
	if s.Metadata != nil {
		e.Scope = s.Metadata.Args
		e.Files = s.Metadata.LintFiles
		e.Changes = s.Metadata.Changes
	}
	limit := 30
	if o.Run != "" {
		limit = 300
	}
	add := func(line string) {
		if !strings.Contains(line, o.Path) {
			return
		}
		if len(e.Results) >= limit {
			e.Truncated = true
			return
		}
		if len(line) > 1024 {
			line = line[:1024]
			e.Truncated = true
		}
		e.Results = append(e.Results, line)
	}
	if kind == "lint" {
		for _, l := range s.Lint {
			if l == nil {
				continue
			}
			add(fmt.Sprintf("%s %s %v success=%t skipped=%t timeout=%t cached=%t violations=%d baseline=%d error=%s", l.Linter, l.Command, l.Args, l.Success, l.Skipped, l.TimedOut, l.Cache != nil && l.Cache.Hit, len(l.Violations), len(l.BaselineViolations), l.Error))
			for _, v := range l.Violations {
				add(fmt.Sprintf("%s %s:%d", l.Linter, v.File, v.Line))
			}
			for _, v := range l.BaselineViolations {
				add(fmt.Sprintf("%s baseline %s:%d", l.Linter, v.File, v.Line))
			}
			for _, v := range l.Ignored {
				add(fmt.Sprintf("%s ignored %s:%d", l.Linter, v.Violation.File, v.Violation.Line))
			}
			for _, v := range l.Dismissed {
				add(fmt.Sprintf("%s dismissed %s:%d", l.Linter, v.File, v.Line))
			}
		}
	} else {
		var walk func([]parsers.Test)
		walk = func(tests []parsers.Test) {
			for _, t := range tests {
				if len(t.Children) > 0 {
					walk(t.Children)
					continue
				}
				detail, _ := t.Detail.(map[string]any)
				add(fmt.Sprintf("%s %s %s passed=%t failed=%t skipped=%t cached=%t aborted=%t inherited=%t baselineFailed=%t", t.File, t.FullName(), t.Command, t.Passed, t.Failed, t.Skipped, t.Cached, t.Aborted, t.Inherited || detail["reused"] != nil, t.BaselineFailed))
			}
		}
		walk(s.Tests)
	}
	if o.Path == "" || len(e.Results) > 0 {
		p.Items = append(p.Items, e)
	}
}
