// Commit lookups on serve's copy of a repository: the commit a branch, tag, SHA or pull request is
// at, and a file of it.
package sandbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	commonsgit "github.com/flanksource/commons-db/git"
)

// ErrUnknownRef is a ref that names no commit of the repository a run may use.
var ErrUnknownRef = errors.New("unknown ref")

// Commit is a commit of a repository, and a branch or tag of it that has the commit.
type Commit struct{ Ref, SHA string }

var (
	abbreviatedSHA = regexp.MustCompile(`^[0-9a-fA-F]{7,64}$`)
	pullHead       = regexp.MustCompile(`^(refs/)?(pull/[0-9]+/head|merge-requests/[0-9]+/head)$`)
)

// maxRepoFile bounds a file serve reads from a commit.
const maxRepoFile = 1 << 20

// Commit is the commit ref names in repo: a branch, a tag, a full ref name, a commit SHA or its
// first seven characters or more, or pull/<number>/head. A commit no branch or tag of repo has is
// refused, because a pull request from a fork would run its code with the organization's credentials.
func (s *Sources) Commit(ctx context.Context, repo Repo, ref string) (Commit, error) {
	dir, err := s.sourceDir(ctx, repo)
	if err != nil {
		return Commit{}, err
	}
	bare := &commonsgit.Bare{Dir: dir}
	name := strings.TrimPrefix(strings.TrimPrefix(ref, "refs/heads/"), "refs/tags/")
	if commonsgit.ValidateBranchName(name) == nil {
		for _, prefix := range []string{"refs/heads/", "refs/tags/"} {
			// A full name is looked up under its own prefix only.
			if strings.HasPrefix(ref, "refs/") && !strings.HasPrefix(ref, prefix) {
				continue
			}
			sha, err := bare.Resolve(ctx, prefix+name)
			if err == nil {
				return Commit{Ref: prefix + name, SHA: sha}, nil
			}
			if !errors.Is(err, commonsgit.ErrRevisionNotFound) {
				return Commit{}, err
			}
		}
	}
	revision := ref
	switch {
	case pullHead.MatchString(ref):
		revision = "refs/" + strings.TrimPrefix(ref, "refs/")
	case !abbreviatedSHA.MatchString(ref):
		return Commit{}, fmt.Errorf("%w %q: %s has no such branch or tag", ErrUnknownRef, ref, repo.label())
	}
	sha, err := bare.Resolve(ctx, revision)
	if errors.Is(err, commonsgit.ErrRevisionNotFound) {
		return Commit{}, fmt.Errorf("%w %q: %s has no such commit", ErrUnknownRef, ref, repo.label())
	}
	if err != nil {
		return Commit{}, err
	}
	out, err := repoGit(ctx, dir, "for-each-ref", "--count=1", "--contains="+sha, "--format=%(refname)", "refs/heads", "refs/tags")
	if err != nil {
		return Commit{}, fmt.Errorf("find a branch of %s with commit %s: %w", repo.label(), sha, err)
	}
	holder := strings.TrimSpace(string(out))
	if holder == "" {
		return Commit{}, fmt.Errorf("%w %q: commit %s is on no branch or tag of %s; a pull request from a fork doesn't run with this organization's credentials",
			ErrUnknownRef, ref, sha[:12], repo.label())
	}
	return Commit{Ref: holder, SHA: sha}, nil
}

// File is path at commit sha in repo's git directory as it was last brought up to date; nil when
// the commit has no such regular file.
func (s *Sources) File(ctx context.Context, repo Repo, sha, path string) ([]byte, error) {
	if !commitSHA.MatchString(sha) {
		return nil, fmt.Errorf("%q is not a commit SHA", sha)
	}
	dir := s.LocalGitDir(repo)
	// "<mode> <type> <object> <size>\t<path>"
	entry, err := repoGit(ctx, dir, "ls-tree", "--long", "--end-of-options", sha, "--", path)
	if err != nil {
		return nil, fmt.Errorf("find %s at %s in %s: %w", path, sha, repo.label(), err)
	}
	fields := strings.Fields(string(entry))
	if len(fields) < 5 || !strings.HasPrefix(fields[0], "100") {
		return nil, nil
	}
	if size, err := strconv.Atoi(fields[3]); err != nil || size > maxRepoFile {
		return nil, fmt.Errorf("%s at %s in %s is larger than %d bytes", path, sha, repo.label(), maxRepoFile)
	}
	data, err := repoGit(ctx, dir, "cat-file", "blob", fields[2])
	if err != nil {
		return nil, fmt.Errorf("read %s at %s in %s: %w", path, sha, repo.label(), err)
	}
	return data, nil
}

// repoGit reads one of serve's git directories without the host's git configuration.
func repoGit(ctx context.Context, dir string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"--git-dir", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull, "GIT_OPTIONAL_LOCKS=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}
