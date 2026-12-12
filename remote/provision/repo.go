package provision

import (
	"context"
	"fmt"
	"net/url"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/flanksource/gavel/utils"
)

// DefaultRepo is the runner repository path for workDir: <owner>/<repo> from
// the git origin, else the git root's (or workDir's) directory name.
func DefaultRepo(ctx context.Context, runner Runner, workDir string) (string, error) {
	repo, err := OriginRepo(ctx, runner, workDir)
	if err != nil || repo != "" {
		return repo, err
	}
	abs, err := filepath.Abs(workDir)
	if err != nil {
		return "", err
	}
	if root := utils.FindGitRoot(abs); root != "" {
		return filepath.Base(root), nil
	}
	return filepath.Base(abs), nil
}

// OriginRepo is <owner>/<repo> from workDir's git origin; "" when workDir is
// outside a git work tree or its repository has no origin.
func OriginRepo(ctx context.Context, runner Runner, workDir string) (string, error) {
	abs, err := filepath.Abs(workDir)
	if err != nil {
		return "", err
	}
	root := utils.FindGitRoot(abs)
	if root == "" {
		return "", nil
	}
	remotes, err := runner.Run(ctx, Command{Name: "git", Args: []string{"-C", root, "remote"}})
	if err != nil {
		return "", err
	}
	if !slices.Contains(strings.Fields(string(remotes)), "origin") {
		return "", nil
	}
	origin, err := runner.Run(ctx, Command{Name: "git", Args: []string{"-C", root, "remote", "get-url", "origin"}})
	if err != nil {
		return "", err
	}
	return RepoFromOrigin(strings.TrimSpace(string(origin)))
}

// RepoFromOrigin returns <owner>/<repo> from an https, ssh:// or scp-style git url.
func RepoFromOrigin(origin string) (string, error) {
	repoPath := origin
	if strings.Contains(origin, "://") {
		u, err := url.Parse(origin)
		if err != nil {
			return "", fmt.Errorf("origin %q: %w", origin, err)
		}
		repoPath = u.Path
	} else if _, after, ok := strings.Cut(origin, ":"); ok {
		repoPath = after
	}
	segments := strings.Split(strings.Trim(strings.TrimSuffix(strings.TrimSpace(repoPath), ".git"), "/"), "/")
	if len(segments) > 2 {
		segments = segments[len(segments)-2:]
	}
	repo := strings.Join(segments, "/")
	if err := ValidateRepo(repo); err != nil {
		return "", fmt.Errorf("origin %q: %w", origin, err)
	}
	return repo, nil
}

var repoSegment = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._-]*$`)

// ValidateRepo accepts <repo> or <owner>/<repo>.
func ValidateRepo(repo string) error {
	segments := strings.Split(repo, "/")
	if repo == "" || len(segments) > 2 {
		return fmt.Errorf("repository path %q: must be <repo> or <owner>/<repo>", repo)
	}
	for _, segment := range segments {
		if !repoSegment.MatchString(segment) {
			return fmt.Errorf("repository path %q: segment %q must be letters, digits, '.', '_' or '-'", repo, segment)
		}
	}
	return nil
}
