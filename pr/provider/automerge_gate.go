package provider

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
)

// AutoMergeCheck is a PR about to be set to merge by itself.
type AutoMergeCheck struct {
	// Dir is the checkout auto-merge was asked for from; empty for none.
	Dir    string
	Number int
	// PR reads the pull request at its current head; called only for a project that verifies.
	PR func() (*model.PRInfo, error)
	// Issues reads the issues the PR closes; nil when its provider names none.
	Issues func() ([]model.PRComment, error)
}

var autoMergeVerifier func(context.Context, AutoMergeCheck) error

// RegisterAutoMergeVerifier sets what a PR must pass before gavel turns on its
// auto-merge. pr/verification registers itself: it runs fixtures, whose
// pull_request step uses this package.
func RegisterAutoMergeVerifier(verify func(context.Context, AutoMergeCheck) error) {
	autoMergeVerifier = verify
}

// VerifyAutoMerge runs the registered verifier on check.
func VerifyAutoMerge(ctx context.Context, check AutoMergeCheck) error {
	if autoMergeVerifier == nil || check.Dir == "" {
		return nil
	}
	if err := autoMergeVerifier(ctx, check); err != nil {
		return fmt.Errorf("PR #%d verification: %w", check.Number, err)
	}
	return nil
}

// checkout is the client's work dir when it is a checkout of the client's
// repository, and empty otherwise: another project's fixtures say nothing
// about this repository's PRs.
func (c gitHubClient) checkout() string {
	for _, url := range remoteURLs(c.opts.WorkDir) {
		if repo, err := github.ParseRepoURL(url); err == nil && strings.EqualFold(strings.TrimSuffix(repo, ".git"), c.opts.Repo) {
			return c.opts.WorkDir
		}
	}
	return ""
}

// connectionCheckout is opts.WorkDir when it is a checkout of remote, and empty otherwise.
func connectionCheckout(ctx context.Context, opts Options, kind string, remote *git.Repository) string {
	if opts.Repo == "" {
		return opts.WorkDir
	}
	for _, url := range remoteURLs(opts.WorkDir) {
		if other, err := ConnectionKind(ctx, url); err != nil || other != kind {
			continue
		}
		if local, err := git.ParseRepoURL(url, kind); err == nil && sameRepository(local, remote.URL) {
			return opts.WorkDir
		}
	}
	return ""
}

// remoteURLs are the fetch URLs of the remotes of the repository at dir; none
// when dir is empty or in no repository.
func remoteURLs(dir string) []string {
	if dir == "" {
		return nil
	}
	out, err := exec.Command("git", "-C", dir, "config", "--get-regexp", `^remote\..*\.url$`).Output()
	if err != nil {
		return nil
	}
	var urls []string
	for line := range strings.Lines(string(out)) {
		if _, url, ok := strings.Cut(strings.TrimSpace(line), " "); ok {
			urls = append(urls, url)
		}
	}
	return urls
}
