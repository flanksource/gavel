// Package remote offloads test frameworks and linters to remote runners.
// protocol.go is the runner-level contract: the version handshake, the
// offload refs a push uses, the https push's environment option and the
// `gavel-doctor` session. The job itself is remote/job's.
package remote

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"

	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/verify"
)

// OffloadRefPrefix holds the refs a client pushes for one run; the server
// deletes the ref once the run ends.
const OffloadRefPrefix = "refs/gavel/offload/"

// BaseRefPrefix holds the runner's advertised, reusable source commits.
const BaseRefPrefix = "refs/gavel/bases/"

// EnvPushOption prefixes the https offload push's one git push option that
// carries the job's environment as compact single-line JSON:
// gavel.env={"K":"V"}. The job file in the pushed commit lists only the names
// (job.Job.EnvNames), so no value lands in a commit.
const EnvPushOption = "gavel.env="

// VersionCommand is the session command a runner answers with its RunnerInfo.
const VersionCommand = "gavel-version"

// RunnerInfo is a runner's reply to VersionCommand. Protocol is its
// job.ProtocolVersion.
type RunnerInfo struct {
	WorkspaceSSH bool   `json:"workspaceSSH,omitempty"`
	Version      string `json:"version"`
	Commit       string `json:"commit"`
	Built        string `json:"built"`
	Protocol     int    `json:"protocol"`
	OS           string `json:"os"`
	Arch         string `json:"arch"`
	// Proxy is set when the runner is a gavel-proxy builder's ssh listener, which forwards its work to it.
	Proxy *ProxyInfo `json:"proxy,omitempty"`
}

// ProxyInfo is the gavel-proxy builder behind an ssh listener.
type ProxyInfo struct {
	// APIPort is where the builder's HTTPS API listens on the same host, 0 without one.
	APIPort int `json:"apiPort,omitempty"`
	// Kubernetes is whether a cluster runs the builder, so that its image and not gavel updates it.
	Kubernetes bool `json:"kubernetes,omitempty"`
}

// UpdateAdvice is what brings the gavel of the runner called name up to date.
func (i RunnerInfo) UpdateAdvice(name string) string {
	if i.Proxy != nil && i.Proxy.Kubernetes {
		return "upgrade the gavel-proxy Helm chart on its cluster"
	}
	return "run gavel remote update " + name
}

// ProtocolMismatch is the error for a runner and a client that speak different
// protocols. An empty clientVersion is a client that never said which it is.
func ProtocolMismatch(runner string, info RunnerInfo, clientVersion string, clientProtocol int) error {
	client := fmt.Sprintf("is %s (protocol %d)", clientVersion, clientProtocol)
	if clientVersion == "" {
		client = fmt.Sprintf("speaks protocol %d", clientProtocol)
	}
	return fmt.Errorf("runner %s runs gavel %s (protocol %d); this client %s — %s",
		runner, info.Version, info.Protocol, client, info.UpdateAdvice(runner))
}

// DoctorCommand is the session command, `gavel-doctor <repo>`, that runs
// `gavel doctor` on a pushed commit. The client writes one DoctorJob on its
// stdin; the runner answers with one EventDoctor or job.EventError on stdout
// and streams the child's log on stderr.
const DoctorCommand = "gavel-doctor"

// EventDoctor is the `gavel-doctor` session's report event (job.Event.Report).
const EventDoctor = "doctor"

// DoctorJob is the request a client writes on the `gavel-doctor` session's stdin.
type DoctorJob struct {
	Protocol   int             `json:"protocol"`
	SHA        string          `json:"sha"`
	Ref        string          `json:"ref"`
	Base       *job.SourceBase `json:"base,omitempty"`
	Fix        bool            `json:"fix,omitempty"`
	Frameworks []string        `json:"frameworks,omitempty"`
	Linters    []string        `json:"linters,omitempty"`
	// Env is the doctor's environment on top of the runner's own.
	Env map[string]string `json:"env,omitempty"`
}

// Validate rejects a malformed sha or ref, an environment name a runner may
// not take, or a selector that could be read as a flag.
func (j DoctorJob) Validate() error {
	if err := ValidateCommit(j.SHA, j.Ref, j.Base); err != nil {
		return err
	}
	if err := job.ValidateEnvNames(slices.Sorted(maps.Keys(j.Env))); err != nil {
		return err
	}
	return job.ValidateListValues(map[string][]string{"frameworks": j.Frameworks, "linters": j.Linters}, nil)
}

// EncodeEnv is the EnvPushOption for env: compact, single-line JSON with
// sorted keys. It returns the sorted names the job lists as EnvNames.
func EncodeEnv(env map[string]string) (option string, names []string, err error) {
	for name := range env {
		if err := verify.ValidateRemoteEnvName(name); err != nil {
			return "", nil, err
		}
		names = append(names, name)
	}
	slices.Sort(names)
	data, err := json.Marshal(env)
	if err != nil {
		return "", nil, fmt.Errorf("encode job env: %w", err)
	}
	return EnvPushOption + string(data), names, nil
}

// DecodeEnv reads an EnvPushOption value (without its prefix) as KEY=VALUE
// pairs, refusing any name not in want, a missing one, or a reserved one.
func DecodeEnv(data []byte, want []string) ([]string, error) {
	var env map[string]string
	if err := json.Unmarshal(data, &env); err != nil {
		return nil, fmt.Errorf("decode job env: %w", err)
	}
	got := slices.Sorted(maps.Keys(env))
	if !slices.Equal(got, slices.Sorted(slices.Values(want))) {
		return nil, fmt.Errorf("job env carries %v; the job lists %v", got, want)
	}
	pairs := make([]string, 0, len(got))
	for _, name := range got {
		if err := verify.ValidateRemoteEnvName(name); err != nil {
			return nil, err
		}
		pairs = append(pairs, name+"="+env[name])
	}
	return pairs, nil
}

var (
	shaPattern = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)
	refPattern = regexp.MustCompile(`^` + OffloadRefPrefix + `[A-Za-z0-9_-]+$`)
)

// ValidateCommit checks a pushed job's sha, its offload ref and its source base.
func ValidateCommit(sha, ref string, base *job.SourceBase) error {
	switch {
	case !shaPattern.MatchString(sha):
		return fmt.Errorf("job sha %q: must be a full 40 or 64 character lowercase hex object id", sha)
	case !refPattern.MatchString(ref):
		return fmt.Errorf("job ref %q: must be %s<id> with letters, digits, '_' or '-'", ref, OffloadRefPrefix)
	case base != nil && (!shaPattern.MatchString(base.SHA) || (base.Main != "" && !shaPattern.MatchString(base.Main))):
		return fmt.Errorf("job source base must use full lowercase commit IDs")
	}
	return nil
}

// ValidatePushedJob checks a job that travels by git push: its commit and the job itself.
func ValidatePushedJob(j job.Job) error {
	if err := ValidateCommit(j.SHA, j.Ref, j.Base); err != nil {
		return err
	}
	return j.Validate()
}
