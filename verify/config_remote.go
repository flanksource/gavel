package verify

import (
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// RemoteConfig offloads test frameworks and linters to `gavel ssh serve`
// runners. Runners merge per name across layers (a later layer replaces a
// runner wholesale); rules accumulate in layer order.
type RemoteConfig struct {
	Runners map[string]RemoteRunner `yaml:"runners,omitempty" json:"runners,omitempty"`
	Rules   []RemoteRule            `yaml:"rules,omitempty" json:"rules,omitempty" merge:"append"`
	// Env is the environment every runner's jobs get, on top of the runner's own.
	Env RemoteEnv `yaml:"env,omitempty" json:"env,omitempty"`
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

// ResolveEnv is the environment runner's jobs get: remote.env and the runner's
// env, the runner's set values winning. lookup and environ read the client's
// environment (os.LookupEnv and os.Environ).
func (c RemoteConfig) ResolveEnv(runner string, lookup func(string) (string, bool), environ []string) (map[string]string, error) {
	config, ok := c.Runners[runner]
	if !ok {
		return nil, fmt.Errorf("remote runner %q is not configured", runner)
	}
	env := map[string]string{}
	for _, pattern := range append(slices.Clone(c.Env.Forward), config.Env.Forward...) {
		if err := forwardEnv(env, pattern, lookup, environ); err != nil {
			return nil, fmt.Errorf("remote runner %s env.forward: %w", runner, err)
		}
	}
	set := maps.Clone(c.Env.Set)
	if set == nil {
		set = map[string]string{}
	}
	maps.Copy(set, config.Env.Set)
	for name, value := range set {
		if err := ValidateRemoteEnvName(name); err != nil {
			return nil, fmt.Errorf("remote runner %s env.set: %w", runner, err)
		}
		if _, forwarded := env[name]; forwarded {
			return nil, fmt.Errorf("remote runner %s: %s is both forwarded and set; keep it in one of env.forward or env.set", runner, name)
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
