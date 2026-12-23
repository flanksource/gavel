// Source bundles give a sandbox job its repository: a git bundle of one ref from the pushed bare
// repository, or from a mirror of its remote fetched with the credentials of the installation or
// git connection it comes from.
package sandbox

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	commonsgit "github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/internal/safefs"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Repo is the repository a run checks out.
type Repo struct {
	ID     uuid.UUID
	Org    uuid.UUID
	Source string // push, github, gitlab, azure_devops or git
	// Name is owner/name for a GitHub repository, its provider's full name for a connection's.
	Name           string
	GitHubRepoID   int64
	InstallationID int64
	// ConnectionID is the git connection the repository comes from; nil for none.
	ConnectionID *uuid.UUID
	// RemoteURL is where a connection's repository is cloned from.
	RemoteURL string
	// DefaultBranch is the branch a connection's sync recorded as the repository's default.
	DefaultBranch string
}

// RepoColumns selects a repos row as a Repo.
const RepoColumns = `id, org_id AS org, source, name, COALESCE(github_repo_id, 0) AS git_hub_repo_id,
	COALESCE(installation_id, 0) AS installation_id, connection_id, COALESCE(remote_url, '') AS remote_url,
	COALESCE(default_branch, '') AS default_branch`

// GrantRepoName is the name of repository r of organization o in workspace grants.
const GrantRepoName = `lower(CASE WHEN r.source = 'push' THEN o.slug || '/' || r.name ELSE r.name END)`

// ErrRepoNotFound is a repository the organization doesn't have.
var ErrRepoNotFound = errors.New("repository not found")

// LoadRepo is org's repository id.
func LoadRepo(ctx context.Context, db *gorm.DB, org, id uuid.UUID) (Repo, error) {
	var repo Repo
	result := db.WithContext(ctx).Raw(`SELECT `+RepoColumns+` FROM repos WHERE id = ? AND org_id = ?`, id, org).Scan(&repo)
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
	// DataDir holds pushed repositories (repos/<org>/<repo>.git) and the mirrors of every other
	// (mirrors/<org>/<repo>.git).
	DataDir string
	// GitHubURL is where GitHub repositories are cloned from; empty is https://github.com.
	GitHubURL string
	// Token returns a token for fetching a GitHub repository from the installation recorded on
	// it, or from the server's one GitHub login when it serves without the App.
	Token func(ctx context.Context, installationID int64) (string, error)
	// Connection is the remote of a repository a git connection brings, with that connection's
	// credentials; nil serves no connection's repositories. A GitHub repository its installation
	// also grants is fetched with the installation's token instead.
	Connection func(ctx context.Context, repo Repo) (*commonsgit.Repository, error)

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

// updateMirror clones repo's mirror on first use and fetches it every time. The credentials reach
// git only through its environment, never argv or git config.
func (s *Sources) updateMirror(ctx context.Context, repo Repo) (string, error) {
	dir := s.mirrorDir(repo)
	lock, _ := s.mirrors.LoadOrStore(dir, &sync.Mutex{})
	lock.(*sync.Mutex).Lock()
	defer lock.(*sync.Mutex).Unlock()

	remote, err := s.remote(ctx, repo)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
			return "", fmt.Errorf("create the mirror directory for %s: %w", repo.label(), err)
		}
		if _, err := commonsgit.CloneMirror(ctx, dir, remote); err != nil {
			return "", fmt.Errorf("mirror %s: %w", repo.label(), err)
		}
		s.fetched.Store(dir, s.clock())
		return dir, nil
	}
	if err := (&commonsgit.Bare{Dir: dir}).FetchMirror(ctx, remote); err != nil {
		return "", fmt.Errorf("fetch %s: %w", repo.label(), err)
	}
	s.fetched.Store(dir, s.clock())
	return dir, nil
}

// mirrorDir is where repo's mirror is.
func (s *Sources) mirrorDir(repo Repo) string {
	return filepath.Join(s.DataDir, "mirrors", repo.Org.String(), repo.ID.String()+".git")
}

// githubIDMirror is a mirror named by its GitHub repository id rather than by its repository.
var githubIDMirror = regexp.MustCompile(`^[0-9]+\.git$`)

// RemoveGitHubIDMirrors deletes the mirrors named by GitHub repository id that came before
// mirrors were kept under their repository; each is mirrored again on first use.
func (s *Sources) RemoveGitHubIDMirrors() error {
	root := filepath.Join(s.DataDir, "mirrors")
	orgs, err := os.ReadDir(root)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("list the mirrors: %w", err)
	}
	for _, org := range orgs {
		if !org.IsDir() {
			continue
		}
		mirrors, err := os.ReadDir(filepath.Join(root, org.Name()))
		if err != nil {
			return fmt.Errorf("list the mirrors of %s: %w", org.Name(), err)
		}
		for _, mirror := range mirrors {
			if !mirror.IsDir() || !githubIDMirror.MatchString(mirror.Name()) {
				continue
			}
			dir := filepath.Join(root, org.Name(), mirror.Name())
			if err := safefs.SafeRemove(dir, safefs.RemoveContext{AllowedRoot: root}); err != nil {
				return fmt.Errorf("remove the mirror %s: %w", dir, err)
			}
		}
	}
	return nil
}

// githubURL is where a GitHub repository its installation grants is cloned from and pushed to.
func (s *Sources) githubURL(repo Repo) string {
	base := strings.TrimRight(s.GitHubURL, "/")
	if base == "" {
		base = "https://github.com"
	}
	return base + "/" + repo.Name + ".git"
}

// remote is repo's remote. A GitHub repository its installation grants, or that nothing but the
// server's GitHub login serves, is reached with that token; any other through its connection.
func (s *Sources) remote(ctx context.Context, repo Repo) (*commonsgit.Repository, error) {
	switch {
	case repo.Source == "github" && (repo.InstallationID != 0 || repo.ConnectionID == nil):
		return s.githubRemote(ctx, repo)
	case repo.ConnectionID == nil:
		return nil, fmt.Errorf("repository %s comes from no git connection any more; add one that brings it", repo.label())
	case s.Connection == nil:
		return nil, fmt.Errorf("repository %s comes from a git connection, which this server doesn't serve", repo.label())
	}
	return s.Connection(ctx, repo)
}

// githubRemote is a GitHub repository's remote with a fresh token for it.
func (s *Sources) githubRemote(ctx context.Context, repo Repo) (*commonsgit.Repository, error) {
	if s.Token == nil {
		return nil, fmt.Errorf("no GitHub token source for %s", repo.Name)
	}
	token, err := s.Token(ctx, repo.InstallationID)
	if err != nil {
		return nil, fmt.Errorf("get an installation token for %s: %w", repo.Name, err)
	}
	remote, err := commonsgit.NewRepository(commonsgit.RepositoryOptions{URL: s.githubURL(repo), Auth: commonsgit.Auth{Username: "x-access-token", Password: token}})
	if err != nil {
		return nil, fmt.Errorf("read the URL of %s: %w", repo.Name, err)
	}
	return remote, nil
}

// forkRemote is repo's remote at url, the repository a pull request's source branch is in, with
// repo's credentials: they are scoped to the remote's host, which a fork on that host shares.
func (s *Sources) forkRemote(ctx context.Context, repo Repo, url string) (*commonsgit.Repository, error) {
	remote, err := s.remote(ctx, repo)
	if err != nil {
		return nil, err
	}
	parsed, err := commonsgit.ParseRepoURL(url, remote.URL.Provider)
	if err != nil {
		return nil, fmt.Errorf("read the URL of %s's pull request source %s: %w", repo.label(), commonsgit.Redact(url), err)
	}
	fork := *remote
	fork.URL = parsed
	return &fork, nil
}
