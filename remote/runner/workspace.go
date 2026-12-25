package runner

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	"github.com/flanksource/gavel/internal/proxygrant"

	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/serve"
	"github.com/flanksource/gavel/utils"
)

// outsideGitWorkspace is the one workspace of a work dir outside any git
// work tree, which has no branch to name it after.
const outsideGitWorkspace = "default"

// detachedWorkspace is the one workspace of an origin's detached HEADs: a
// commit of its own each would strand a workspace per commit. It never
// collides with a branch's, whose name ends in a hash.
const detachedWorkspace = "detached"

// branchSlugMax leaves room in serve.WorkspaceNamePattern for "-" and the 6-hex hash.
const branchSlugMax = 93

var invalidNameChars = regexp.MustCompile(`[^a-z0-9._-]+`)

// WorkspaceKey names a stable workspace on a runner: Repo is the
// <owner>/<repo> whose shared repository holds its objects, Name the
// workspace, one per branch.
type WorkspaceKey struct {
	Repo string `json:"repo"`
	Name string `json:"name"`
}

func (k WorkspaceKey) String() string { return k.Repo + "/" + k.Name }

// WorkspaceKeyOptions resolve the workspace a local work dir syncs to.
type WorkspaceKeyOptions struct {
	Hosted  bool
	WorkDir string
	// FallbackRepo is the repository when WorkDir has no git origin: an ssh
	// runner's URL path. Empty falls back to WorkDir's directory name.
	FallbackRepo string
	// Name overrides the branch-derived name (--workspace).
	Name string
}

// ResolveWorkspaceKey keys WorkDir's workspace: its repository from the git
// origin (else FallbackRepo, else the directory name), lowercased, its name
// from the current branch (slug plus a hash of the branch), detached on a
// detached HEAD, or opts.Name.
func ResolveWorkspaceKey(ctx context.Context, opts WorkspaceKeyOptions) (WorkspaceKey, error) {
	repo, err := workspaceRepo(ctx, opts.WorkDir, opts.FallbackRepo)
	if err != nil {
		return WorkspaceKey{}, fmt.Errorf("workspace repository of %s: %w", opts.WorkDir, err)
	}
	name := opts.Name
	if name == "" {
		if name, err = branchWorkspaceName(ctx, opts.WorkDir); err != nil {
			return WorkspaceKey{}, fmt.Errorf("workspace name of %s: %w", opts.WorkDir, err)
		}
	}
	key := WorkspaceKey{Repo: repo, Name: name}
	if opts.Hosted {
		if !proxygrant.NamePattern.MatchString(name) {
			return WorkspaceKey{}, fmt.Errorf("invalid hosted workspace name %q", name)
		}
		if err := validateWorkspaceRepo(repo); err != nil {
			return WorkspaceKey{}, err
		}
		return key, nil
	}
	if err := key.Validate(); err != nil {
		return WorkspaceKey{}, err
	}
	return key, nil
}

// workspaceRepo is workDir's repository, lowercased: GitHub-style origins are
// case-insensitive, so Acme/App and acme/app share one repository on a runner.
// workspaceKeys resolves a work dir's stable workspace key on first need and
// keeps it once resolved; a failed attempt (a cancelled context, a work dir
// no repository can be named after) is retried by the next call.
type workspaceKeys struct {
	opts WorkspaceKeyOptions
	mu   sync.Mutex
	key  *WorkspaceKey
}

func (k *workspaceKeys) resolve(ctx context.Context) (WorkspaceKey, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.key != nil {
		return *k.key, nil
	}
	key, err := ResolveWorkspaceKey(ctx, k.opts)
	if err != nil {
		return WorkspaceKey{}, err
	}
	k.key = &key
	return key, nil
}

func workspaceRepo(ctx context.Context, workDir, fallback string) (string, error) {
	runner := provision.ExecRunner{}
	repo, err := provision.OriginRepo(ctx, runner, workDir)
	switch {
	case err != nil:
		return "", err
	case repo != "":
	case fallback != "":
		repo, err = fallback, provision.ValidateRepo(fallback)
	default:
		repo, err = provision.DefaultRepo(ctx, runner, workDir)
	}
	return strings.ToLower(repo), err
}

// branchWorkspaceName names the workspace of workDir's current branch.
func branchWorkspaceName(ctx context.Context, workDir string) (string, error) {
	abs, err := filepath.Abs(workDir)
	if err != nil {
		return "", err
	}
	root := utils.FindGitRoot(abs)
	if root == "" {
		return outsideGitWorkspace, nil
	}
	branch, err := exec.CommandContext(ctx, "git", "-C", root, "symbolic-ref", "--quiet", "--short", "HEAD").Output()
	if err == nil {
		return BranchWorkspaceName(strings.TrimSpace(string(branch))), nil
	}
	if exitErr := (*exec.ExitError)(nil); !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
		return "", fmt.Errorf("git symbolic-ref HEAD: %w", err)
	}
	return detachedWorkspace, nil
}

// BranchWorkspaceName is branch as a workspace name: lowercased, runs of
// characters a name cannot hold replaced by '-', trimmed to fit, then '-' and
// the first 6 hex of the branch's sha256, so two branches never collide.
func BranchWorkspaceName(branch string) string {
	sum := sha256.Sum256([]byte(branch))
	hash := hex.EncodeToString(sum[:])[:6]
	slug := strings.TrimLeft(invalidNameChars.ReplaceAllString(strings.ToLower(branch), "-"), "-._")
	slug = strings.TrimRight(slug[:min(len(slug), branchSlugMax)], "-._")
	if slug == "" {
		return hash
	}
	return slug + "-" + hash
}

// WorkspaceRequest selects a workspace on a runner (Remote.Workspace).
type WorkspaceRequest struct {
	Key WorkspaceKey
	// Job asks for a workspace of the job's own, checked out at Ref and
	// removed on release; false is Key's stable workspace.
	Job bool
	// Ref is the offload ref a job workspace checks out, already pushed.
	Ref string
	// Base is the snapshot's committed base, retained on the runner.
	Base job.SourceBase
	// Links are the linked checkouts a job workspace checks out beside its
	// src, already pushed.
	Links []LinkedSnapshot
	// Select names what a job workspace is for; nil prepares it for everything.
	Select *job.Selection
	// Alias is the main checkout's directory name, linked to src beside the
	// Links so their own ../<Alias> refs resolve; a container runner's job
	// workspace with Links needs it (an ssh runner's server names its own).
	Alias string
}

// WorkspaceInfo is one stable workspace on a runner, as an ssh runner's
// `__workspace list` prints it.
type WorkspaceInfo = serve.WorkspaceInfo
