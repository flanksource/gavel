package verify

import (
	"errors"
	"fmt"
	"maps"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

// RemoteConfig offloads test frameworks and linters to `gavel ssh serve`
// runners. Runners merge per name across layers (a later layer replaces a
// runner wholesale); rules accumulate in layer order.
type RemoteConfig struct {
	Runners map[string]RemoteRunner `yaml:"runners,omitempty" json:"runners,omitempty"`
	Rules   []RemoteRule            `yaml:"rules,omitempty" json:"rules,omitempty" merge:"append"`
	// Env is the environment every runner's jobs get, on top of the runner's own.
	Env RemoteEnv `yaml:"env,omitempty" json:"env,omitempty"`
	// Targets are long-lived docker containers or kubernetes pods fixture steps
	// run on. A later layer naming a target replaces it wholesale.
	Targets map[string]RemoteTarget `yaml:"targets,omitempty" json:"targets,omitempty"`
}

// Sync modes for RemoteTargetSync.Mode.
const (
	SyncAuto  = "auto"
	SyncGit   = "git"
	SyncRsync = "rsync"
)

// RemoteTarget is one long-lived gavel container or pod. Exactly one of Docker
// or Kubernetes is set.
type RemoteTarget struct {
	Docker     *DockerTarget     `yaml:"docker,omitempty" json:"docker,omitempty"`
	Kubernetes *KubernetesTarget `yaml:"kubernetes,omitempty" json:"kubernetes,omitempty"`
	// WorkDir is the remote root; the workspace syncs to <workdir>/src.
	WorkDir string           `yaml:"workdir,omitempty" json:"workdir,omitempty"`
	Sync    RemoteTargetSync `yaml:"sync,omitempty" json:"sync,omitempty"`
	// Env is this target's environment, added to remote.env.
	Env RemoteEnv `yaml:"env,omitempty" json:"env,omitempty"`
}

// DockerTarget runs the target as a docker or podman container.
type DockerTarget struct {
	Image   string   `yaml:"image" json:"image"`
	Binary  string   `yaml:"binary,omitempty" json:"binary,omitempty"` // docker (default) or podman
	Network string   `yaml:"network,omitempty" json:"network,omitempty"`
	Volumes []string `yaml:"volumes,omitempty" json:"volumes,omitempty"`
}

// KubernetesTarget runs the target as a bare pod.
type KubernetesTarget struct {
	// Connection is a connection:// ref to a kubernetes connection; empty uses
	// the local kubeconfig.
	Connection string `yaml:"connection,omitempty" json:"connection,omitempty"`
	// Context is a context of the local kubeconfig; empty is its current
	// context. It cannot be set together with Connection.
	Context        string            `yaml:"context,omitempty" json:"context,omitempty"`
	Namespace      string            `yaml:"namespace,omitempty" json:"namespace,omitempty"`
	Image          string            `yaml:"image" json:"image"`
	ServiceAccount string            `yaml:"serviceAccount,omitempty" json:"serviceAccount,omitempty"`
	Resources      TargetResources   `yaml:"resources,omitempty" json:"resources,omitempty"`
	NodeSelector   map[string]string `yaml:"nodeSelector,omitempty" json:"nodeSelector,omitempty"`
}

// TargetResources are a pod's requests, used as its limits too.
type TargetResources struct {
	CPU    string `yaml:"cpu,omitempty" json:"cpu,omitempty"`
	Memory string `yaml:"memory,omitempty" json:"memory,omitempty"`
}

// RemoteTargetSync chooses how the workspace reaches the target and which
// paths come back after each step.
type RemoteTargetSync struct {
	Mode    string   `yaml:"mode,omitempty" json:"mode,omitempty"`       // auto (default), git or rsync
	Exclude []string `yaml:"exclude,omitempty" json:"exclude,omitempty"` // rsync only, on top of .gitignore
	Down    []string `yaml:"down,omitempty" json:"down,omitempty"`       // default [.gavel/]
}

const defaultTargetRoot = "/workspace"

// Root is the remote root directory.
func (t RemoteTarget) Root() string {
	if t.WorkDir == "" {
		return defaultTargetRoot
	}
	return t.WorkDir
}

// SourceDir is where the workspace syncs to.
func (t RemoteTarget) SourceDir() string { return path.Join(t.Root(), "src") }

// SyncMode is the configured sync mode, auto when unset.
func (t RemoteTarget) SyncMode() string {
	if t.Sync.Mode == "" {
		return SyncAuto
	}
	return t.Sync.Mode
}

// DownPaths are the source-relative paths pulled back after each step:
// .gavel/ when sync.down is unset, nothing when it is an explicit [].
func (t RemoteTarget) DownPaths() []string {
	if t.Sync.Down == nil {
		return []string{".gavel/"}
	}
	return t.Sync.Down
}

// Validate refuses a target gavel cannot start or sync.
func (t RemoteTarget) Validate() error {
	if (t.Docker == nil) == (t.Kubernetes == nil) {
		return errors.New("set exactly one of docker or kubernetes")
	}
	if err := t.validateRuntime(); err != nil {
		return err
	}
	if !slices.Contains([]string{SyncAuto, SyncGit, SyncRsync}, t.SyncMode()) {
		return fmt.Errorf("sync.mode %q: want auto, git or rsync", t.Sync.Mode)
	}
	if !path.IsAbs(t.Root()) {
		return fmt.Errorf("workdir %q must be an absolute path", t.WorkDir)
	}
	for _, down := range t.Sync.Down {
		if err := ValidateDownPattern(down); err != nil {
			return err
		}
	}
	for name := range t.Env.Set {
		if err := ValidateRemoteEnvName(name); err != nil {
			return fmt.Errorf("env.set: %w", err)
		}
	}
	return nil
}

func (t RemoteTarget) validateRuntime() error {
	if t.Docker != nil {
		if t.Docker.Image == "" {
			return errors.New("docker.image is required")
		}
		if !slices.Contains([]string{"", "docker", "podman"}, t.Docker.Binary) {
			return fmt.Errorf("docker.binary %q: want docker or podman", t.Docker.Binary)
		}
		return nil
	}
	if t.Kubernetes.Image == "" {
		return errors.New("kubernetes.image is required")
	}
	if t.Kubernetes.Context != "" && t.Kubernetes.Connection != "" {
		return errors.New("kubernetes: set one of context and connection, not both")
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

var targetNamePattern = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)

// ValidateTargetName refuses a target name that cannot name a container or
// pod: lowercase letters, digits and '-', at most 50 characters.
func ValidateTargetName(name string) error {
	if !targetNamePattern.MatchString(name) || len(name) > 50 {
		return fmt.Errorf("remote target %q: a name is lowercase letters, digits and '-', at most 50 characters", name)
	}
	return nil
}

// RemoteRunner is one `gavel ssh serve` endpoint.
type RemoteRunner struct {
	URL        string `yaml:"url" json:"url"`                                   // ssh:// or https:// runner repository URL
	Identity   string `yaml:"identity,omitempty" json:"identity,omitempty"`     // private key path; default ssh-agent
	KnownHosts string `yaml:"knownHosts,omitempty" json:"knownHosts,omitempty"` // default ~/.ssh/known_hosts
	UIHost     string `yaml:"uiHost,omitempty" json:"uiHost,omitempty"`         // host for the remote UI URL; default the ssh host
	// Env is this runner's environment, added to remote.env.
	Env RemoteEnv `yaml:"env,omitempty" json:"env,omitempty"`
}

// RemoteEnv is the environment an offloaded job runs with. It travels to the
// runner as one compact JSON push option on the offload push.
type RemoteEnv struct {
	// Forward names the client environment variables copied to the runner. A
	// name ending in '*' forwards every variable with that prefix; an exact
	// name must be set on the client.
	Forward []string `yaml:"forward,omitempty" json:"forward,omitempty" merge:"append,unique"`
	// Set gives variables literal values on the runner. A name may not be both
	// forwarded and set.
	Set map[string]string `yaml:"set,omitempty" json:"set,omitempty"`
}

// ResolveEnv is the environment a runner's jobs or a target's steps get:
// remote.env and own, own's set values winning. scope names the runner or
// target in errors ("remote runner builder"). lookup and environ read the
// client's environment (os.LookupEnv and os.Environ).
func (c RemoteConfig) ResolveEnv(scope string, own RemoteEnv, lookup func(string) (string, bool), environ []string) (map[string]string, error) {
	env := map[string]string{}
	for _, pattern := range append(slices.Clone(c.Env.Forward), own.Forward...) {
		if err := forwardEnv(env, pattern, lookup, environ); err != nil {
			return nil, fmt.Errorf("%s env.forward: %w", scope, err)
		}
	}
	set := maps.Clone(c.Env.Set)
	if set == nil {
		set = map[string]string{}
	}
	maps.Copy(set, own.Set)
	for name, value := range set {
		if err := ValidateRemoteEnvName(name); err != nil {
			return nil, fmt.Errorf("%s env.set: %w", scope, err)
		}
		if _, forwarded := env[name]; forwarded {
			return nil, fmt.Errorf("%s: %s is both forwarded and set; keep it in one of env.forward or env.set", scope, name)
		}
		env[name] = value
	}
	if len(env) == 0 {
		return nil, nil
	}
	return env, nil
}

// forwardEnv copies the client variables pattern names into env.
func forwardEnv(env map[string]string, pattern string, lookup func(string) (string, bool), environ []string) error {
	prefix, glob := strings.CutSuffix(pattern, "*")
	if !glob {
		if err := ValidateRemoteEnvName(pattern); err != nil {
			return err
		}
		value, ok := lookup(pattern)
		if !ok {
			return fmt.Errorf("%s is not set in this environment", pattern)
		}
		env[pattern] = value
		return nil
	}
	if !envNamePattern.MatchString(prefix) {
		return fmt.Errorf("pattern %q: must be a variable name or a name prefix followed by '*'", pattern)
	}
	for _, entry := range environ {
		name, value, _ := strings.Cut(entry, "=")
		if !strings.HasPrefix(name, prefix) || ValidateRemoteEnvName(name) != nil {
			continue
		}
		env[name] = value
	}
	return nil
}

var envNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// reservedRemoteEnv are the variables a runner keeps its own values for: its
// toolchain lookup, identity, git plumbing and the remote UI token. A name
// ending in '*' reserves the prefix.
var reservedRemoteEnv = []string{"PATH", "HOME", "XDG_CACHE_HOME", "USER", "SHELL", "CI", "GAVEL_SLOT_HELD", "GAVEL_UI_TOKEN", "GAVEL_PUSH_*", "GAVEL_HTTP_PUSH_*", "GAVEL_RESULT_FILE", "LD_*", "DYLD_*", "GIT_*", "SSH_*"}

// ValidateRemoteEnvName refuses a name that is not a plain variable name or
// that a runner reserves.
func ValidateRemoteEnvName(name string) error {
	if !envNamePattern.MatchString(name) {
		return fmt.Errorf("env name %q: must match %s", name, envNamePattern)
	}
	for _, reserved := range reservedRemoteEnv {
		if prefix, glob := strings.CutSuffix(reserved, "*"); name == reserved || glob && strings.HasPrefix(name, prefix) {
			return fmt.Errorf("env name %q is reserved by the runner (%s)", name, reserved)
		}
	}
	return nil
}

// RemoteRule assigns the frameworks and linters it lists to Runner when its
// paths and when conditions pass. The first matching rule wins.
type RemoteRule struct {
	Name       string   `yaml:"name,omitempty" json:"name,omitempty"`
	Runner     string   `yaml:"runner" json:"runner"`
	Frameworks []string `yaml:"frameworks,omitempty" json:"frameworks,omitempty"`
	Linters    []string `yaml:"linters,omitempty" json:"linters,omitempty"`
	Paths      []string `yaml:"paths,omitempty" json:"paths,omitempty"`
	When       string   `yaml:"when,omitempty" json:"when,omitempty"`
}

const defaultSSHPort = 22

// Parse splits the runner URL (ssh://host[:port]/<repo> or
// ssh://host[:port]/<owner>/<repo>) into its host, port and repository path.
func (r RemoteRunner) Parse() (host string, port int, repoPath string, err error) {
	u, err := url.Parse(r.URL)
	if err != nil {
		return "", 0, "", fmt.Errorf("remote runner url %q: %w", r.URL, err)
	}
	if u.Scheme != "ssh" {
		return "", 0, "", fmt.Errorf("remote runner url %q: scheme must be ssh, got %q", r.URL, u.Scheme)
	}
	if u.Hostname() == "" {
		return "", 0, "", fmt.Errorf("remote runner url %q: missing host", r.URL)
	}
	port = defaultSSHPort
	if raw := u.Port(); raw != "" {
		if port, err = strconv.Atoi(raw); err != nil || port < 1 || port > 65535 {
			return "", 0, "", fmt.Errorf("remote runner url %q: invalid port %q", r.URL, raw)
		}
	}
	repoPath = strings.Trim(u.Path, "/")
	segments := strings.Split(repoPath, "/")
	if repoPath == "" || len(segments) > 2 || strings.Contains(repoPath, "//") {
		return "", 0, "", fmt.Errorf("remote runner url %q: repository path must be <repo> or <owner>/<repo>", r.URL)
	}
	return u.Hostname(), port, repoPath, nil
}
