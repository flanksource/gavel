// Source bundles give a sandbox job its repository: a git bundle of one ref from the pushed bare
// repository, or from a mirror of the GitHub repository fetched with its installation token.
package sandbox

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/flanksource/gavel/internal/safefs"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Repo is the repository a run checks out.
type Repo struct {
	ID     uuid.UUID
	Org    uuid.UUID
	Source string // push or github
	// Name is owner/name for a GitHub repository.
	Name           string
	GitHubRepoID   int64
	InstallationID int64
}

// ErrRepoNotFound is a repository the organization doesn't have.
var ErrRepoNotFound = errors.New("repository not found")

// LoadRepo is org's repository id.
func LoadRepo(ctx context.Context, db *gorm.DB, org, id uuid.UUID) (Repo, error) {
	var repo Repo
	result := db.WithContext(ctx).Raw(`SELECT id, org_id AS org, source, name, COALESCE(github_repo_id, 0) AS git_hub_repo_id, COALESCE(installation_id, 0) AS installation_id
		FROM repos WHERE id = ? AND org_id = ?`, id, org).Scan(&repo)
	if result.Error != nil {
		return Repo{}, fmt.Errorf("read repository %s: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		return Repo{}, fmt.Errorf("%w: organization %s has no repository %s", ErrRepoNotFound, org, id)
	}
	return repo, nil
}

// Sources bundles repositories for sandbox jobs.
type Sources struct {
	// DataDir holds pushed repositories (repos/<org>/<repo>.git) and GitHub mirrors
	// (mirrors/<org>/<github repo id>.git).
	DataDir string
	// GitHubURL is where GitHub repositories are cloned from; empty is https://github.com.
	GitHubURL string
	// Token returns an installation token for fetching a GitHub repository.
	Token func(ctx context.Context, installationID int64) (string, error)

	mirrors   sync.Map // mirror path → *sync.Mutex
	fetched   sync.Map // mirror path → time.Time it was last cloned or fetched
	checkouts sync.Map // workspace path → *sync.Mutex
	now       func() time.Time
}

// clock is the current time: now's, or the wall clock's when now is unset.
func (s *Sources) clock() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

// Bundle writes a git bundle of ref in repo to w and returns the commit ref names.
func (s *Sources) Bundle(ctx context.Context, repo Repo, ref string, w io.Writer) (string, error) {
	if strings.HasPrefix(ref, "-") {
		return "", fmt.Errorf("ref %q can't start with \"-\"", ref)
	}
	dir, err := s.sourceDir(ctx, repo)
	if err != nil {
		return "", err
	}
	sha, err := runGit(ctx, nil, "-C", dir, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("resolve %s in %s: %w", ref, repo.ID, err)
	}
	if _, err := runGit(ctx, w, "-C", dir, "bundle", "create", "-", ref); err != nil {
		return "", fmt.Errorf("bundle %s of %s: %w", ref, repo.ID, err)
	}
	return strings.TrimSpace(sha), nil
}

// updateMirror clones the GitHub repository's mirror on first use and fetches it every time. The
// installation token is passed as a header for that command only, never written to git config.
func (s *Sources) updateMirror(ctx context.Context, repo Repo) (string, error) {
	if s.Token == nil {
		return "", fmt.Errorf("no GitHub token source for %s", repo.Name)
	}
	dir := s.mirrorDir(repo)
	lock, _ := s.mirrors.LoadOrStore(dir, &sync.Mutex{})
	lock.(*sync.Mutex).Lock()
	defer lock.(*sync.Mutex).Unlock()

	header, err := s.authHeader(ctx, repo)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
			return "", fmt.Errorf("create the mirror directory for %s: %w", repo.Name, err)
		}
		if err := cloneWhole(ctx, dir, "-c", header, "clone", "--quiet", "--mirror", s.githubURL(repo)); err != nil {
			return "", fmt.Errorf("mirror %s: %w", repo.Name, err)
		}
		s.fetched.Store(dir, s.clock())
		return dir, nil
	}
	if _, err := runGit(ctx, nil, "-c", header, "-C", dir, "fetch", "--quiet", "--prune", "origin"); err != nil {
		return "", fmt.Errorf("fetch %s: %w", repo.Name, err)
	}
	s.fetched.Store(dir, s.clock())
	return dir, nil
}

// mirrorDir is where repo's GitHub mirror is.
func (s *Sources) mirrorDir(repo Repo) string {
	return filepath.Join(s.DataDir, "mirrors", repo.Org.String(), strconv.FormatInt(repo.GitHubRepoID, 10)+".git")
}

// githubURL is where repo is cloned from and pushed to.
func (s *Sources) githubURL(repo Repo) string {
	base := strings.TrimRight(s.GitHubURL, "/")
	if base == "" {
		base = "https://github.com"
	}
	return base + "/" + repo.Name + ".git"
}

// authHeader is the git -c setting that authenticates one command to GitHub with a fresh
// installation token for repo.
func (s *Sources) authHeader(ctx context.Context, repo Repo) (string, error) {
	token, err := s.Token(ctx, repo.InstallationID)
	if err != nil {
		return "", fmt.Errorf("get an installation token for %s: %w", repo.Name, err)
	}
	return "http.extraHeader=Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte("x-access-token:"+token)), nil
}

// runGit runs git, writing its output to stdout when set, or returning it otherwise. A failure
// carries git's stderr, which never holds the token: it is only in a -c argument.
// cloneWhole runs the git clone args name into dir by way of a directory beside it, which moves
// into place once the clone completes: a clone cut off partway, as a cancelled request cuts it,
// never leaves dir half made.
func cloneWhole(ctx context.Context, dir string, args ...string) error {
	clone, err := os.MkdirTemp(filepath.Dir(dir), filepath.Base(dir)+".clone-")
	if err != nil {
		return err
	}
	defer safefs.SafeRemove(clone, safefs.RemoveContext{AllowedRoot: filepath.Dir(dir), Protected: []string{dir}}) //nolint:errcheck
	if _, err := runGit(ctx, nil, append(args, clone)...); err != nil {
		return err
	}
	return os.Rename(clone, dir)
}

func runGit(ctx context.Context, stdout io.Writer, args ...string) (string, error) {
	return runGitEnv(ctx, nil, stdout, args...)
}

// runGitEnv is runGit with env added to git's environment.
func runGitEnv(ctx context.Context, env []string, stdout io.Writer, args ...string) (string, error) {
	cmd := gitCommand(ctx, env, args...)
	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	if stdout != nil {
		cmd.Stdout = stdout
	}
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if message := strings.TrimSpace(stderr.String()); message != "" {
			return "", fmt.Errorf("%w: %s", err, message)
		}
		return "", err
	}
	return out.String(), nil
}

// gitStopGrace is how long a git stopped by its context has to remove its lock files and exit
// before it is killed.
const gitStopGrace = 10 * time.Second

// gitCommand is the git serve runs with args, never prompting, with env added to its environment.
// Only a killed git leaves lock files behind, so one whose context ends is asked to stop, and
// killed only if it hasn't within gitStopGrace. The maintenance a git starts after writing
// finishes before it returns, rather than in the background holding locks of its own.
func gitCommand(ctx context.Context, env []string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "gc.autoDetach=false", "-c", "maintenance.autoDetach=false"}, args...)...)
	cmd.Env = append(append(os.Environ(), "GIT_TERMINAL_PROMPT=0"), env...)
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = gitStopGrace
	return cmd
}
