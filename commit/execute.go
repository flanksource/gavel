package commit

import (
	"cmp"
	"context"
	"fmt"

	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/verify"
)

// WithGavelConfig fills the configuration-derived fields of o from cfg, the
// .gavel.yaml layers of the directory the commit runs in. MaxCommits falls back
// to commit.maxCommits only when grouping (CommitAll) is requested, so a
// configured default never forces grouping onto a plain commit; Run applies the
// hardcoded default when both are unset.
func (o Options) WithGavelConfig(cfg verify.GavelConfig) Options {
	o.Stage = cmp.Or(o.Stage, cfg.Commit.Stage)
	o.MergeType = cmp.Or(o.MergeType, cfg.Commit.MergeType, "rebase")
	if cfg.Commit.AddMetadata != nil {
		o.AddMetadata = *cfg.Commit.AddMetadata
	}
	if o.MaxCommits == 0 && o.CommitAll {
		o.MaxCommits = cfg.Commit.MaxCommits
	}
	o.Config, o.AI, o.PR, o.Status = cfg.Commit, cfg.AI, cfg.PR, cfg.Status
	return o
}

// Execute validates o, snapshots the AI configuration and runs the commit. It
// is the commit runtime every caller shares — the CLI, the dashboard's
// project actions and the worktree entity — so each returns the same errors
// (lint findings, nothing staged, a rejected push) as errors.
func Execute(ctx context.Context, o Options) (*Result, error) {
	if !o.Push && (o.Title != "" || o.Body != "") {
		return nil, fmt.Errorf("--title and --body title the PR a push opens: pass them with -p")
	}
	if o.Body != "" && o.Title == "" {
		return nil, fmt.Errorf("--body needs --title: a generated PR writes its own body")
	}
	if o.Push && o.AutoMerge {
		if _, err := github.MergeMethodFor(o.MergeType); err != nil {
			return nil, err
		}
	}
	if err := o.LoadAIConfig(); err != nil {
		return nil, err
	}
	return Run(ctx, o)
}
