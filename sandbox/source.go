// Source bundles give a sandbox job its repository: a git bundle of one ref from the pushed bare
// repository, or from a mirror of the GitHub repository fetched with its installation token.
package sandbox

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	commonsgit "github.com/flanksource/commons-db/git"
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
	// Token returns a token for fetching a GitHub repository from the installation recorded on
	// it, or from the server's one GitHub login when it serves without the App.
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
	bare := &commonsgit.Bare{Dir: dir}
	sha, err := bare.Resolve(ctx, ref)
	if err != nil {
		return "", fmt.Errorf("resolve %s in %s: %w", ref, repo.ID, err)
	}
	if err := bare.WriteBundle(ctx, ref, w); err != nil {
		return "", fmt.Errorf("bundle %s of %s: %w", ref, repo.ID, err)
	}
	return sha, nil
}

// updateMirror clones the GitHub repository's mirror on first use and fetches it every time. The
// installation token reaches git only through its environment, never argv or git config.
func (s *Sources) updateMirror(ctx context.Context, repo Repo) (string, error) {
	if s.Token == nil {
		return "", fmt.Errorf("no GitHub token source for %s", repo.Name)
	}
	dir := s.mirrorDir(repo)
	lock, _ := s.mirrors.LoadOrStore(dir, &sync.Mutex{})
	lock.(*sync.Mutex).Lock()
	defer lock.(*sync.Mutex).Unlock()

	remote, err := s.remote(ctx, repo, s.githubURL(repo))
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
			return "", fmt.Errorf("create the mirror directory for %s: %w", repo.Name, err)
		}
		if _, err := commonsgit.CloneMirror(ctx, dir, remote); err != nil {
			return "", fmt.Errorf("mirror %s: %w", repo.Name, err)
		}
		s.fetched.Store(dir, s.clock())
		return dir, nil
	}
	if err := (&commonsgit.Bare{Dir: dir}).FetchMirror(ctx, remote); err != nil {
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

// remote is url, repo's GitHub repository or a fork of it, authenticated with a fresh installation
// token for repo.
func (s *Sources) remote(ctx context.Context, repo Repo, url string) (*commonsgit.Repository, error) {
	token, err := s.Token(ctx, repo.InstallationID)
	if err != nil {
		return nil, fmt.Errorf("get an installation token for %s: %w", repo.Name, err)
	}
	remote, err := commonsgit.NewRepository(commonsgit.RepositoryOptions{URL: url, Auth: commonsgit.Auth{Username: "x-access-token", Password: token}})
	if err != nil {
		return nil, fmt.Errorf("read the URL of %s: %w", repo.Name, err)
	}
	return remote, nil
}
