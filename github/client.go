package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	nethttp "net/http"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/flanksource/commons/http"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/service"
	"github.com/flanksource/gavel/tenant"
)

type InstallationSource interface {
	InstallationTokenSource(int64) func() (string, error)
}

// ForInstallation binds the cache identity and token source to the same grant.
func (o Options) ForInstallation(source InstallationSource, id int64) Options {
	o.RepoTokenSource = nil
	o.TokenSource = source.InstallationTokenSource(id)
	o.installationID = id
	return o
}

// InstallationID identifies the grant without minting a credential.
// Zero means the options have no installation binding.
func (o Options) InstallationID() int64 {
	if o.TokenSource == nil {
		return 0
	}
	return o.installationID
}

type Options struct {
	installationID int64
	// RepoGroupName identifies the credential group across search and detail reads.
	RepoGroupName string          `json:"-"`
	Context       context.Context `json:"-"`
	WorkDir       string
	Repo          string // owner/repo
	Token         string // optional; falls back to the owning git connection, then GITHUB_TOKEN, then GH_TOKEN env
	// TokenSource, when set, is the only credential: no fallback to Token, the
	// environment or auth.json, so a hosted organization never uses the host's token.
	TokenSource func() (string, error)
	// RepoTokenSource, when set, is asked first for the token of the call's Repo: a hosted
	// organization's repository reached through its own App installation or the git connection
	// that brings it. "" leaves the call to TokenSource.
	RepoTokenSource func(repo string) (string, error)
	// Cache is the GitHub data store of the organization this client acts for;
	// nil uses the shared cache for the context's organization.
	Cache *cache.Store
	// owner is the organization a search across its repositories acts in, whose git
	// connection supplies the token.
	owner string
	// ArtifactCacheDir overrides the local Gavel cache directory for Actions archives and job logs.
	ArtifactCacheDir string `json:"-"`
}

func (o Options) context() context.Context {
	ctx := o.Context
	if ctx == nil {
		ctx = context.Background()
	}
	if id := o.InstallationID(); id > 0 {
		ctx = context.WithValue(ctx, installationKey{}, id)
	}
	return ctx
}

func (o Options) cacheStore() *cache.Store {
	if o.Cache != nil {
		return o.Cache
	}
	scope, err := tenant.FromContext(o.context())
	if err != nil {
		return nil
	}
	return cache.Shared().ForOrg(scope.OrgID)
}

// ErrNoToken is wrapped by every error Options.token() returns when no token
// was ever configured, so callers (ProbeToken, the PR dashboard) can tell
// that state (AuthStateNoToken) from other failures with errors.Is.
var ErrNoToken = errors.New("no GitHub token")

func (o Options) token() (string, error) {
	if o.RepoTokenSource != nil && o.Repo != "" {
		token, err := o.RepoTokenSource(o.Repo)
		if err != nil {
			return "", fmt.Errorf("token for %s: %w", o.Repo, err)
		}
		if token != "" {
			return token, nil
		}
	}
	if o.TokenSource != nil {
		token, err := o.TokenSource()
		if err == nil && token == "" {
			err = fmt.Errorf("%w: the token source returned an empty token", ErrNoToken)
		}
		return token, err
	}
	if o.Token != "" {
		return o.Token, nil
	}
	if token, err := o.connectionToken(); err != nil || token != "" {
		return token, err
	}
	if t := os.Getenv("GITHUB_TOKEN"); t != "" {
		return t, nil
	}
	if t := os.Getenv("GH_TOKEN"); t != "" {
		return t, nil
	}
	// Last resort: ~/.config/gavel/auth.json written by `gavel system
	// install`. This is the path used by the launchd/systemd daemon, which
	// doesn't inherit the user's shell env.
	cfg, err := service.LoadAuthConfig()
	if err != nil {
		return "", fmt.Errorf("load auth config: %w", err)
	}
	if cfg.Token != "" {
		return cfg.Token, nil
	}
	return "", fmt.Errorf("%w: set Options.Token, add a github connection with `gavel connections add`, set GITHUB_TOKEN or GH_TOKEN, or run `gavel system install` to persist one", ErrNoToken)
}

func (o Options) resolveRepo() (string, error) {
	if o.Repo != "" {
		return o.Repo, nil
	}
	cmd := exec.Command("git", "remote", "get-url", "origin")
	if o.WorkDir != "" {
		cmd.Dir = o.WorkDir
	}
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git remote get-url origin: %w", err)
	}
	return parseGitHubRepo(strings.TrimSpace(string(out)))
}

func (o Options) currentBranch() (string, error) {
	cmd := exec.Command("git", "branch", "--show-current")
	if o.WorkDir != "" {
		cmd.Dir = o.WorkDir
	}
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git branch --show-current: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

var repoPatterns = []*regexp.Regexp{
	regexp.MustCompile(`github\.com[:/]([^/]+/[^/.]+?)(?:\.git)?$`),
}

func ResolveRepoFromDir(dir string) (string, error) {
	cmd := exec.Command("git", "remote", "get-url", "origin")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git remote get-url origin in %s: %w", dir, err)
	}
	return parseGitHubRepo(strings.TrimSpace(string(out)))
}

func parseGitHubRepo(remoteURL string) (string, error) {
	for _, re := range repoPatterns {
		if m := re.FindStringSubmatch(remoteURL); len(m) >= 2 {
			return m[1], nil
		}
	}
	return "", fmt.Errorf("cannot parse GitHub owner/repo from %q", remoteURL)
}

var prURLPattern = regexp.MustCompile(`(?:https?://)?github\.com/([^/]+/[^/]+)/pull/(\d+)`)
var repoURLPattern = regexp.MustCompile(`(?:https?://)?github\.com/([^/]+/[^/]+?)(?:\.git)?(?:/|$)`)

func ParsePRURL(url string) (repo string, prNumber int, err error) {
	if m := prURLPattern.FindStringSubmatch(url); len(m) >= 3 {
		n, _ := strconv.Atoi(m[2])
		return m[1], n, nil
	}
	return "", 0, fmt.Errorf("cannot parse PR URL: %q", url)
}

func ParseRepoURL(url string) (string, error) {
	if m := repoURLPattern.FindStringSubmatch(url); len(m) >= 2 {
		return m[1], nil
	}
	return "", fmt.Errorf("cannot parse repo URL: %q", url)
}

func newClient(token string) *http.Client {
	return http.NewClient().
		// limited replaces the transport Use is handed, which does not verify
		// certificates.
		Use(func(nethttp.RoundTripper) nethttp.RoundTripper { return limited }).
		BaseURL("https://api.github.com").
		Header("Authorization", "Bearer "+token).
		Header("Accept", "application/vnd.github+json")
}

type RateLimit struct {
	Limit     int    `json:"limit"`
	Remaining int    `json:"remaining"`
	Used      int    `json:"used"`
	Reset     int64  `json:"reset"`
	Resource  string `json:"resource"`
	// Class is the group of requests this budget stops, and BlockedUntil when
	// GitHub accepts them again.
	Class        string `json:"class,omitempty"`
	BlockedUntil int64  `json:"blockedUntil,omitempty"`
}

func ParseRateLimit(header nethttp.Header) *RateLimit {
	remaining := header.Get("X-RateLimit-Remaining")
	if remaining == "" {
		return nil
	}
	rl := &RateLimit{Resource: header.Get("X-RateLimit-Resource")}
	rl.Remaining, _ = strconv.Atoi(remaining)
	rl.Limit, _ = strconv.Atoi(header.Get("X-RateLimit-Limit"))
	rl.Used, _ = strconv.Atoi(header.Get("X-RateLimit-Used"))
	rl.Reset, _ = strconv.ParseInt(header.Get("X-RateLimit-Reset"), 10, 64)
	return rl
}

func FetchAndAttachLogs(opts Options, run *model.WorkflowRun, tailLines int) {
	for i := range run.Jobs {
		job := &run.Jobs[i]
		if !model.NeedsJobLogs(job.Conclusion) {
			continue
		}
		if err := FetchJobLogs(opts, job, tailLines); err != nil {
			logger.Warnf("failed to fetch logs for job %d (%s): %v", job.DatabaseID, job.Name, err)
		}
	}
}

func tailString(s string, maxLines int) string {
	if maxLines <= 0 {
		return s
	}
	lines := strings.Split(s, "\n")
	if len(lines) <= maxLines {
		return s
	}
	return strings.Join(lines[len(lines)-maxLines:], "\n")
}

func ParsePRJSON(data []byte) (*model.PRInfo, error) {
	var pr model.PRInfo
	if err := json.Unmarshal(data, &pr); err != nil {
		return nil, fmt.Errorf("parse PR JSON: %w", err)
	}
	return &pr, nil
}

func ParseRunJSON(data []byte) (*model.WorkflowRun, error) {
	var run model.WorkflowRun
	if err := json.Unmarshal(data, &run); err != nil {
		return nil, fmt.Errorf("parse run JSON: %w", err)
	}
	return &run, nil
}

var runIDRegexp = regexp.MustCompile(`/actions/runs/(\d+)`)

func ExtractRunID(detailsURL string) (int64, error) {
	matches := runIDRegexp.FindStringSubmatch(detailsURL)
	if len(matches) < 2 {
		return 0, fmt.Errorf("no run ID found in URL: %s", detailsURL)
	}
	return strconv.ParseInt(matches[1], 10, 64)
}

var jobIDRegexp = regexp.MustCompile(`/actions/runs/\d+/(?:attempts/\d+/)?job/(\d+)`)

func ExtractJobID(detailsURL string) (int64, error) {
	matches := jobIDRegexp.FindStringSubmatch(detailsURL)
	if len(matches) < 2 {
		return 0, fmt.Errorf("no job ID found in URL: %s", detailsURL)
	}
	return strconv.ParseInt(matches[1], 10, 64)
}

var runURLPattern = regexp.MustCompile(`^(?:https?://)?github\.com/([^/]+/[^/]+)/actions/runs/(\d+)(?:/attempts/\d+)?(?:/job/(\d+))?/?(?:[?#].*)?$`)

// ParseRunURL parses a GitHub Actions run or job URL, e.g.
// https://github.com/owner/repo/actions/runs/123/job/456. jobID is 0 for a
// run URL without a job.
func ParseRunURL(url string) (repo string, runID, jobID int64, err error) {
	m := runURLPattern.FindStringSubmatch(strings.TrimSpace(url))
	if len(m) < 4 {
		return "", 0, 0, fmt.Errorf("cannot parse Actions run URL: %q", url)
	}
	runID, err = strconv.ParseInt(m[2], 10, 64)
	if err != nil {
		return "", 0, 0, fmt.Errorf("invalid run ID in %q: %w", url, err)
	}
	if runID <= 0 {
		return "", 0, 0, fmt.Errorf("invalid run ID in %q: expected a positive integer", url)
	}
	if m[3] != "" {
		if jobID, err = strconv.ParseInt(m[3], 10, 64); err != nil {
			return "", 0, 0, fmt.Errorf("invalid job ID in %q: %w", url, err)
		}
		if jobID <= 0 {
			return "", 0, 0, fmt.Errorf("invalid job ID in %q: expected a positive integer", url)
		}
	}
	return m[1], runID, jobID, nil
}
