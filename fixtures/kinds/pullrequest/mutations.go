package pullrequest

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/pr/readiness"
)

type published struct {
	Git    readiness.Revision `json:"git"`
	Target readiness.Revision `json:"target"`
}

func (r *request) push(ctx context.Context) (published, error) {
	snapshot, err := r.snapshot(ctx)
	if err != nil {
		return published{}, err
	}
	target, err := provider.TargetOf(snapshot.PR)
	if err != nil {
		return published{}, err
	}
	branch, err := gitText(ctx, r.dir, "symbolic-ref", "--short", "HEAD")
	if err != nil {
		return published{}, err
	}
	if branch != target.Branch {
		return published{}, fmt.Errorf("checked out %q, expected PR branch %q", branch, target.Branch)
	}
	head, err := provider.Revision(ctx, r.dir, "HEAD")
	if err != nil {
		return published{}, err
	}
	if target.HeadSHA != r.HeadSHA && target.HeadSHA != head {
		return published{}, fmt.Errorf("PR source advanced from %s to %s", r.HeadSHA, target.HeadSHA)
	}
	result := published{Target: readiness.Revision{SHA: r.HeadSHA, Branch: branch, Repository: target.RepositoryURL}}
	target.LocalSHA = head
	if r.Rebase && head != target.HeadSHA {
		if err := r.verifyRebase(ctx, head, snapshot.PR.BaseRefOID); err != nil {
			return published{}, err
		}
		target.Rebase = true
	}
	sha, err := target.PushHead(ctx, r.dir)
	if err != nil {
		return published{}, err
	}
	if sha != head {
		return published{}, fmt.Errorf("local HEAD changed during push: expected %s, got %s", head, sha)
	}
	result.Git = readiness.Revision{SHA: sha, Branch: branch, Repository: target.RepositoryURL}
	return result, nil
}

func (r *request) verifyRebase(ctx context.Context, head, base string) error {
	if base == "" {
		return fmt.Errorf("rebase requires the current base SHA")
	}
	if _, err := gitText(ctx, r.dir, "merge-base", "--is-ancestor", base, head); err != nil {
		return fmt.Errorf("rebased branch does not include base %s: %w", base, err)
	}
	// An earlier commit is safe to replace only if its patch is still present.
	missing, err := gitText(ctx, r.dir, "rev-list", "--cherry-pick", "--right-only", head+"..."+r.HeadSHA)
	if err != nil {
		return err
	}
	if missing != "" {
		return fmt.Errorf("rebased branch drops or changes published commits: %s", missing)
	}
	return nil
}

type resolution struct {
	Git     readiness.Revision `json:"git"`
	Threads readiness.Threads  `json:"threads"`
}

func (r *request) selected(ctx context.Context) (*model.PRInfo, map[string]bool, error) {
	snapshot, err := r.snapshot(ctx)
	if err != nil {
		return nil, nil, err
	}
	p := snapshot.PR
	if p.State != "OPEN" || p.HeadRefOID != r.HeadSHA {
		return nil, nil, fmt.Errorf("expected an open PR at %s, got %s at %s", r.HeadSHA, p.State, p.HeadRefOID)
	}
	byID := map[string]model.PRComment{}
	for _, t := range p.ReviewThreads {
		byID[t.ThreadID] = t
	}
	resolved := map[string]bool{}
	for _, id := range r.Threads {
		t, ok := byID[id]
		if !ok || (!t.IsResolved && (!t.CanResolve || t.IsOutdated)) {
			return nil, nil, fmt.Errorf("thread %q missing, outdated or not resolvable", id)
		}
		resolved[id] = t.IsResolved
	}
	return p, resolved, nil
}

func (r *request) resolveThreads(ctx context.Context) (resolution, error) {
	p, resolved, err := r.selected(ctx)
	if err != nil {
		return resolution{}, err
	}
	result := resolution{Git: readiness.Revision{SHA: p.HeadRefOID, Branch: p.HeadRefName, Repository: p.HeadRepositoryURL},
		Threads: readiness.Threads{Selected: r.Threads, Unresolved: []string{}, Actionable: []string{}, Resolved: []string{}}}
	for _, id := range r.Threads {
		if !resolved[id] {
			if err := r.client.ResolveThread(ctx, r.number, id); err != nil {
				return resolution{}, fmt.Errorf("resolve %s after %v: %w", id, result.Threads.Resolved, err)
			}
			_, resolved, err = r.selected(ctx)
			if err != nil {
				return resolution{}, fmt.Errorf("confirm resolution of %s: %w", id, err)
			}
			if !resolved[id] {
				return resolution{}, fmt.Errorf("provider did not confirm resolution of %s", id)
			}
		}
		result.Threads.Resolved = append(result.Threads.Resolved, id)
	}
	return result, nil
}

func gitText(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	data, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, data)
	}
	return strings.TrimSpace(string(data)), nil
}
