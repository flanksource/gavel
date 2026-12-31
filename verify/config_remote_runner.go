package verify

import (
	"errors"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

const defaultRunnerRoot = "/workspace"

var runnerKinds = []string{RunnerSSH, RunnerHTTPS, RunnerDocker, RunnerKubernetes, RunnerProxy}

// kinds are the runtimes set on r, in declaration order.
func (r RemoteRunner) kinds() []string {
	var kinds []string
	for i, set := range []bool{r.SSH != nil, r.HTTPS != nil, r.Docker != nil, r.Kubernetes != nil, r.Proxy != nil} {
		if set {
			kinds = append(kinds, runnerKinds[i])
		}
	}
	return kinds
}

// Kind is ssh, https, docker, kubernetes or proxy; empty for a runner that does not
// set exactly one, which Validate refuses.
func (r RemoteRunner) Kind() string {
	if kinds := r.kinds(); len(kinds) == 1 {
		return kinds[0]
	}
	return ""
}

// CanExec reports whether gavel runs commands on the runner, which fixture
// steps need: every kind but https, whose push is the run.
func (r RemoteRunner) CanExec() bool { return r.Kind() != RunnerHTTPS }

// URL is an ssh or https runner's url; empty for the other kinds.
func (r RemoteRunner) URL() string {
	switch {
	case r.Proxy != nil:
		return r.Proxy.URL
	case r.SSH != nil:
		return r.SSH.URL
	case r.HTTPS != nil:
		return r.HTTPS.URL
	}
	return ""
}

// Root is the remote root directory.
func (r RemoteRunner) Root() string {
	if r.WorkDir == "" {
		return defaultRunnerRoot
	}
	return r.WorkDir
}

// SyncMode is the configured sync mode, auto when unset.
func (r RemoteRunner) SyncMode() string {
	if r.Sync.Mode == "" {
		return SyncAuto
	}
	return r.Sync.Mode
}

// DownPaths are the source-relative paths pulled back after each step:
// .gavel/ when sync.down is unset, nothing when it is an explicit [].
func (r RemoteRunner) DownPaths() []string {
	if r.Sync.Down == nil {
		return []string{".gavel/"}
	}
	return r.Sync.Down
}

// Validate refuses a runner gavel cannot reach, start or sync.
func (r RemoteRunner) Validate() error {
	switch kinds := r.kinds(); len(kinds) {
	case 0:
		return errors.New("set one of ssh, https, docker, kubernetes or proxy")
	case 1:
	default:
		return fmt.Errorf("set exactly one of ssh, https, docker, kubernetes or proxy, not %s", strings.Join(kinds, " and "))
	}
	if err := r.validateKind(); err != nil {
		return err
	}
	if !slices.Contains([]string{SyncAuto, SyncGit, SyncRsync}, r.SyncMode()) {
		return fmt.Errorf("sync.mode %q: want auto, git or rsync", r.Sync.Mode)
	}
	if !path.IsAbs(r.Root()) {
		return fmt.Errorf("workdir %q must be an absolute path", r.WorkDir)
	}
	for _, down := range r.Sync.Down {
		if err := ValidateDownPattern(down); err != nil {
			return err
		}
	}
	for name := range r.Env.Set {
		if err := ValidateRemoteEnvName(name); err != nil {
			return fmt.Errorf("env.set: %w", err)
		}
	}
	return nil
}

func (r RemoteRunner) validateKind() error {
	switch {
	case r.Proxy != nil:
		if r.WorkDir != "" || r.Sync.Mode == SyncRsync || r.Sync.Exclude != nil {
			return errors.New("proxy manages its own workspace and syncs Git snapshots")
		}
		if r.Proxy.Proxy || r.Proxy.API != "" || r.Proxy.Dashboard != "" {
			return errors.New("proxy, api and dashboard are only for ssh runners, a hosted workspace runner has none of them")
		}
		if r.Proxy.Workspace != "" {
			if err := ValidateRunnerName(r.Proxy.Workspace); err != nil {
				return err
			}
		}
		_, _, repo, err := r.Proxy.Parse()
		if err != nil {
			return err
		}
		if !strings.HasPrefix(r.Proxy.URL, "ssh://ws@") || !strings.Contains(repo, "/") {
			return errors.New("proxy.url must be ssh://ws@host:port/owner/repo")
		}
		return nil
	case r.SSH != nil:
		if r.WorkDir != "" {
			return errors.New("workdir: an ssh runner manages its own workspaces")
		}
		if r.Sync.Mode == SyncRsync {
			return errors.New("sync.mode rsync: ssh runners sync with git")
		}
		if r.Sync.Exclude != nil {
			return errors.New("sync.exclude: ssh runners sync a git snapshot of the workspace, which honours .gitignore and takes no rsync excludes")
		}
		if _, _, _, err := r.SSH.Parse(); err != nil {
			return err
		}
		return r.SSH.validateBuilder()
	case r.HTTPS != nil:
		if r.WorkDir != "" || r.Sync.Mode != "" || r.Sync.Exclude != nil || r.Sync.Down != nil {
			return errors.New("sync and workdir: an https runner runs the pushed commit, so it has neither")
		}
		return r.HTTPS.Validate()
	case r.Docker != nil:
		if r.Docker.Image == "" {
			return errors.New("docker.image is required")
		}
		if !slices.Contains([]string{"", "docker", "podman"}, r.Docker.Binary) {
			return fmt.Errorf("docker.binary %q: want docker or podman", r.Docker.Binary)
		}
		return nil
	}
	if r.Kubernetes.Image == "" {
		return errors.New("kubernetes.image is required")
	}
	if r.Kubernetes.Context != "" && r.Kubernetes.Connection != "" {
		return errors.New("kubernetes: set one of context and connection, not both")
	}
	if err := r.Kubernetes.validateResources(); err != nil {
		return err
	}
	return r.Kubernetes.validateTools()
}

const defaultSSHPort = 22

// Parse splits the runner URL (ssh://host[:port][/<repo> or /<owner>/<repo>])
// into its host, port and repository path. The path is optional: a
// checkout's git origin names the repository, and the path is used only for
// a checkout without one.
func (s SSHRunner) Parse() (host string, port int, repoPath string, err error) {
	u, err := url.Parse(s.URL)
	if err != nil {
		return "", 0, "", fmt.Errorf("remote runner url %q: %w", s.URL, err)
	}
	if u.Scheme != "ssh" {
		return "", 0, "", fmt.Errorf("remote runner url %q: scheme must be ssh, got %q", s.URL, u.Scheme)
	}
	if u.Hostname() == "" {
		return "", 0, "", fmt.Errorf("remote runner url %q: missing host", s.URL)
	}
	port = defaultSSHPort
	if raw := u.Port(); raw != "" {
		if port, err = strconv.Atoi(raw); err != nil || port < 1 || port > 65535 {
			return "", 0, "", fmt.Errorf("remote runner url %q: invalid port %q", s.URL, raw)
		}
	}
	repoPath = strings.Trim(u.Path, "/")
	segments := strings.Split(repoPath, "/")
	if repoPath != "" && (len(segments) > 2 || strings.Contains(repoPath, "//")) {
		return "", 0, "", fmt.Errorf("remote runner url %q: repository path must be <repo> or <owner>/<repo>", s.URL)
	}
	return u.Hostname(), port, repoPath, nil
}

// Validate refuses an https runner url without the https scheme or a host.
func (h HTTPSRunner) Validate() error {
	u, err := url.Parse(h.URL)
	if err != nil {
		return fmt.Errorf("remote runner url %q: %w", h.URL, err)
	}
	if u.Scheme != "https" {
		return fmt.Errorf("remote runner url %q: scheme must be https, got %q", h.URL, u.Scheme)
	}
	if u.Hostname() == "" {
		return fmt.Errorf("remote runner url %q: missing host", h.URL)
	}
	return nil
}

// ValidateDownPattern refuses a sync.down entry that is not a path or
// doublestar glob inside the source directory.
func ValidateDownPattern(down string) error {
	if clean := path.Clean(down); down == "" || path.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, "../") {
		return fmt.Errorf("sync.down %q must be a path inside the source directory", down)
	}
	if !doublestar.ValidatePattern(down) {
		return fmt.Errorf("sync.down %q is not a valid glob", down)
	}
	return nil
}

var runnerNamePattern = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)

// ValidateRunnerName refuses a runner name that cannot name a container or
// pod: lowercase letters, digits and '-', at most 50 characters.
func ValidateRunnerName(name string) error {
	if !runnerNamePattern.MatchString(name) || len(name) > 50 {
		return fmt.Errorf("remote runner %q: a name is lowercase letters, digits and '-', at most 50 characters", name)
	}
	return nil
}
