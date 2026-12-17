// Package prcreate opens a pull request from existing commits: it replays
// them in order onto a base ref inside the repository's own object store (no
// worktree, no checkout), pushes the result as a topic branch to the base's
// remote and opens the PR there, leaving the caller's working tree untouched.
package prcreate

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/captain/pkg/aiflags"
	"github.com/flanksource/captain/pkg/captainconfig"
	cdbgit "github.com/flanksource/commons-db/git"
	"github.com/flanksource/commons/logger"
	commitpkg "github.com/flanksource/gavel/commit"
	gavelgit "github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
)

// Deps are the external calls Create makes; tests substitute them to avoid
// GitHub and the LLM.
type Deps struct {
	Preflight       func(context.Context, provider.Options) error
	CreatePR        func(provider.Options, model.CreatePRInput) (*model.CreatePRResult, error)
	GenerateContent func(ctx context.Context, in commitpkg.PRContentInput) (commitpkg.PRContent, error)
}

// DefaultDeps wires the PR provider and AI PR content generation.
func DefaultDeps() Deps {
	return Deps{Preflight: provider.PreflightCreate, CreatePR: func(opts provider.Options, in model.CreatePRInput) (*model.CreatePRResult, error) {
		return provider.CreatePR(opts.Context, opts, in)
	}, GenerateContent: commitpkg.GeneratePRContent}
}

func (d Deps) validate() error {
	if d.CreatePR == nil {
		return errors.New("prcreate: Input.Deps.CreatePR is nil; pass prcreate.DefaultDeps()")
	}
	if d.GenerateContent == nil {
		return errors.New("prcreate: Input.Deps.GenerateContent is nil; pass prcreate.DefaultDeps()")
	}
	if d.Preflight == nil {
		return errors.New("prcreate: Input.Deps.Preflight is nil; pass prcreate.DefaultDeps()")
	}
	return nil
}

type Input struct {
	// SHAs are cherry-picked onto Base in the given order.
	SHAs []string
	// Base is the git ref to branch from. A "<remote>/<branch>" ref of a
	// configured remote (origin/main, zim/main) targets that remote: the topic
	// is pushed there and the PR opened against its <branch>. Any other ref
	// targets origin.
	Base  string
	Draft bool
	// Mainline selects the parent (1-based) when cherry-picking merge commits.
	Mainline int
	// Repo is a GitHub owner/repo or Azure repository URL; it must match the
	// base's remote, and empty resolves it.
	Repo  string
	Flags aiflags.ModelFlags
	// Saved is the Captain configuration snapshot; nil loads it from disk.
	Saved *captainconfig.Config
	Deps  Deps
}

type Result struct {
	PR          *model.CreatePRResult
	Content     commitpkg.PRContent
	TopicBranch string
	// TopicHead is the topic branch tip after all cherry-picks.
	TopicHead string
}

// ConflictError reports a commit that does not apply onto the base; Files
// are the conflicted paths. Nothing was pushed.
type ConflictError struct {
	SHA   string
	Base  string
	Files []string
	Err   error
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("cherry-pick %s onto %s conflicts in %s", e.SHA[:8], e.Base, strings.Join(e.Files, ", "))
}

func (e *ConflictError) Unwrap() error { return e.Err }

// Create replays in.SHAs onto in.Base, pushes the topic branch named by
// AI-generated PR content to the base's remote and opens the PR.
func Create(ctx context.Context, repoRoot string, in Input) (*Result, error) {
	if err := in.Deps.validate(); err != nil {
		return nil, err
	}
	target, shas, err := preflight(repoRoot, in)
	if err != nil {
		return nil, err
	}
	options := provider.Options{WorkDir: repoRoot, Repo: in.Repo, Remote: target.Remote, Context: ctx}
	if err := in.Deps.Preflight(ctx, options); err != nil {
		return nil, fmt.Errorf("PR provider preflight: %w", err)
	}
	if in.Saved == nil {
		saved, _, err := captainconfig.Load()
		if err != nil {
			return nil, fmt.Errorf("load Captain configuration: %w", err)
		}
		in.Saved = &saved
	}
	head, err := cherryPickAll(ctx, repoRoot, target, shas, in.Mainline)
	if err != nil {
		return nil, err
	}
	return publish(ctx, publishInput{RepoRoot: repoRoot, Target: target, Head: head, Picked: len(shas), Options: options, In: in})
}

func cherryPickAll(ctx context.Context, repoRoot string, target baseTarget, shas []string, mainline int) (string, error) {
	head, err := cdbgit.CherryPickLocal(ctx, cdbgit.LocalCherryPickOptions{Dir: repoRoot, Base: target.Ref, CherryPick: shas, Mainline: mainline})
	var conflict *cdbgit.CherryPickConflictError
	var empty *cdbgit.CherryPickEmptyError
	switch {
	case errors.As(err, &empty):
		return "", fmt.Errorf("commit %s is already in %s; nothing to PR", empty.Commit[:8], target.Branch)
	case errors.As(err, &conflict):
		return "", &ConflictError{SHA: conflict.Commit, Base: target.Ref, Files: conflict.Files, Err: err}
	}
	return head, err
}

type publishInput struct {
	RepoRoot string
	Target   baseTarget
	Head     string
	Picked   int
	Options  provider.Options
	In       Input
}

func publish(ctx context.Context, p publishInput) (*Result, error) {
	prIn, err := contentInput(p.RepoRoot, p.Head, p.Picked, p.In)
	if err != nil {
		return nil, err
	}
	content, err := p.In.Deps.GenerateContent(ctx, prIn)
	if err != nil {
		return nil, fmt.Errorf("generate PR content: %w", err)
	}
	topic := content.Branch + "-" + strconv.FormatInt(time.Now().UnixNano(), 36)
	if err := gavelgit.ValidateBranchName(topic); err != nil {
		return nil, fmt.Errorf("generated PR branch: %w", err)
	}
	if err := cdbgit.PushLocal(ctx, cdbgit.LocalPushOptions{Dir: p.RepoRoot, Remote: p.Target.Remote, Commit: p.Head, Branch: topic}); err != nil {
		return nil, err
	}
	created, err := p.In.Deps.CreatePR(p.Options, model.CreatePRInput{
		Title: content.Title, Body: content.Body, Head: topic, Base: p.Target.Branch, Draft: p.In.Draft,
	})
	if err != nil {
		return nil, fmt.Errorf("create PR: %w", err)
	}
	if created == nil {
		return nil, fmt.Errorf("create PR for %s: no result returned", topic)
	}
	logger.Infof("Opened PR #%d against %s/%s: %s", created.Number, p.Target.Remote, created.Base, created.URL)
	return &Result{PR: created, Content: content, TopicBranch: topic, TopicHead: p.Head}, nil
}
