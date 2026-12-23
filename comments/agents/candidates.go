package agents

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/captain/pkg/api"
	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/gavel/comments"
	"github.com/flanksource/gavel/git"
	"github.com/flanksource/gavel/utils"
	"github.com/flanksource/gavel/verify"
)

// recentSessions is how long ago a session that has ended was last active and
// can still be handed a thread.
const recentSessions = 7 * 24 * time.Hour

// candidate is a session of a scope's project a thread can be delivered to:
// live, or recent and resumable.
type candidate struct {
	comments.AgentSession
	Branch        string `json:"branch,omitempty"`
	InitialPrompt string `json:"initialPrompt,omitempty"`
}

// candidates are the live and recent sessions working in the project directory
// of scope or any worktree of its repository, live ones first and then by last
// use. AI routing runs, which work in the project too, are not candidates.
func (d delivery) candidates(ctx context.Context, tenant, scope string) ([]candidate, error) {
	dir, err := d.Workdir(ctx, comments.Target{ScopeURI: scope})
	if err != nil {
		return nil, err
	}
	roots, err := projectRoots(dir)
	if err != nil {
		return nil, err
	}
	live, err := d.Bridge.Live(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing live agent sessions: %w", err)
	}
	live = slices.DeleteFunc(live, func(record captaincli.SessionRecord) bool { return record.Live == nil })
	since := time.Now().Add(-recentSessions)
	recent, err := d.Bridge.Recent(ctx, since)
	if err != nil {
		return nil, fmt.Errorf("listing recent agent sessions: %w", err)
	}
	managed, err := d.Groups.ManagedSessions(ctx, tenant, scope)
	if err != nil {
		return nil, fmt.Errorf("listing the managed sessions of %s: %w", scope, err)
	}
	managedByID := map[string]comments.ManagedSession{}
	for _, session := range managed {
		managedByID[session.ID] = session
	}
	found, seen := []candidate{}, map[string]bool{}
	add := func(c candidate) {
		if !seen[c.ID] && withinAny(roots, c.CWD) {
			seen[c.ID] = true
			found = append(found, c)
		}
	}
	for _, record := range slices.Concat(live, recent) {
		m, isManaged := managedByID[record.ID]
		if isRoutingRun(record) || record.Live == nil && !isManaged && !resumable(record) {
			continue
		}
		session := agentSession(record)
		if isManaged {
			session = managedLiveSession(session, m)
		}
		if record.Live == nil {
			session.Status, session.Resumable = "ended", true
		}
		add(candidate{AgentSession: session, Branch: record.GitBranch, InitialPrompt: record.InitialPrompt})
	}
	for _, session := range managed {
		if ended := endedSession(session); ended.LastUsedAt.After(since) {
			add(candidate{AgentSession: ended})
		}
	}
	slices.SortStableFunc(found, func(a, b candidate) int {
		if a.Resumable != b.Resumable {
			if b.Resumable {
				return -1
			}
			return 1
		}
		return b.LastUsedAt.Compare(a.LastUsedAt)
	})
	return found, nil
}

// resumable is whether captain can resume an ended session gavel did not
// launch: it needs the runtime, and the model to resume it on.
func resumable(record captaincli.SessionRecord) bool {
	return (record.Source == "claude" || record.Source == "codex") && record.Model != ""
}

// recentSession is the ended session id of the thread's project as a managed
// one, so it can be resumed: in its own directory and on its own model, neither
// of which captain infers, with target's prompt. Nil when it is no candidate.
func (d delivery) recentSession(ctx context.Context, thread comments.Comment, target comments.DeliverTarget) (*comments.ManagedSession, error) {
	found, err := d.candidates(ctx, thread.TenantID, thread.Target.ScopeURI)
	if errors.Is(err, comments.ErrNoWorkdir) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(found, func(c candidate) bool { return c.ID == target.SessionID && c.Resumable })
	if i < 0 {
		return nil, nil
	}
	session := found[i]
	options, err := decodeRunOptions(target.RunOptions)
	if err != nil {
		return nil, err
	}
	spec := api.Spec{}
	if options.Spec != nil {
		spec = *options.Spec
	}
	spec.Model = api.Model{Name: session.Model, Mode: api.ModeAgent}
	options.Spec = &spec
	encoded, err := json.Marshal(options)
	if err != nil {
		return nil, fmt.Errorf("encode the run options of session %s: %w", session.ID, err)
	}
	return &comments.ManagedSession{
		ID: session.ID, ScopeURI: thread.Target.ScopeURI, Prompt: verify.CommentAgent{Prompt: target.Prompt}.PromptOrDefault(), RunOptions: encoded,
		Label: session.Title, CWD: session.CWD, Source: session.Source, Model: session.Model, StartedAt: session.StartedAt,
	}, nil
}

// projectRoots are dir and, when it is in a git repository, every worktree of it.
func projectRoots(dir string) ([]string, error) {
	roots := []string{dir}
	if utils.FindGitRoot(dir) != "" {
		worktrees, err := git.ListWorktrees(dir)
		if err != nil {
			return nil, fmt.Errorf("listing the worktrees of %s: %w", dir, err)
		}
		for _, worktree := range worktrees {
			if !worktree.Prunable {
				roots = append(roots, worktree.Path)
			}
		}
	}
	resolved := make([]string, 0, len(roots))
	for _, root := range roots {
		path, err := filepath.EvalSymlinks(root)
		if errors.Is(err, os.ErrNotExist) && root != dir {
			continue // a worktree removed since it was listed
		}
		if err != nil {
			return nil, fmt.Errorf("resolve project directory %s: %w", root, err)
		}
		resolved = append(resolved, path)
	}
	return resolved, nil
}

// withinAny is whether cwd still exists and is one of roots or beneath one.
func withinAny(roots []string, cwd string) bool {
	resolved, err := filepath.EvalSymlinks(cwd)
	return cwd != "" && err == nil && slices.ContainsFunc(roots, func(root string) bool { return inside(root, resolved) })
}

// inside is whether child is parent or beneath it.
func inside(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
