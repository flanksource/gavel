// Package remote offloads test frameworks and linters to a `gavel ssh serve`
// runner. protocol.go is the wire contract between the client and the
// server's `gavel-run` command.
package remote

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/gavel/snapshots"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
)

// OffloadRefPrefix holds the refs a client pushes for one run; the server
// deletes the ref once the run ends.
const OffloadRefPrefix = "refs/gavel/offload/"

// BaseRefPrefix holds the runner's advertised, reusable source commits.
const BaseRefPrefix = "refs/gavel/bases/"

// ProtocolVersion is the version of this wire contract. A client and a runner
// that speak different protocols refuse to run a job together. Version 2 adds
// the EnvPushOption on the offload push.
const ProtocolVersion = 2

// EnvPushOption prefixes the offload push's one git push option that carries
// the job's environment as compact single-line JSON: gavel.env={"K":"V"}.
// The runner's post-receive hook stores it beside the offload ref.
const EnvPushOption = "gavel.env="

// VersionCommand is the session command a runner answers with its RunnerInfo.
const VersionCommand = "gavel-version"

// RunnerInfo is a runner's reply to VersionCommand.
type RunnerInfo struct {
	Version  string `json:"version"`
	Commit   string `json:"commit"`
	Built    string `json:"built"`
	Protocol int    `json:"protocol"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
}

// ProtocolMismatch is the error for a runner and a client that speak different
// protocols. An empty clientVersion is a client that never said which it is.
func ProtocolMismatch(runner string, info RunnerInfo, clientVersion string, clientProtocol int) error {
	client := fmt.Sprintf("is %s (protocol %d)", clientVersion, clientProtocol)
	if clientVersion == "" {
		client = fmt.Sprintf("speaks protocol %d", clientProtocol)
	}
	return fmt.Errorf("runner %s runs gavel %s (protocol %d); this client %s — run: gavel remote update %s",
		runner, info.Version, info.Protocol, client, runner)
}

const (
	KindTest = "test"
	KindLint = "lint"
)

// Job is the request a client writes on the `gavel-run` session's stdin. The
// server builds the child argv from these structured fields only.
type Job struct {
	// Protocol is the client's ProtocolVersion; the server refuses another.
	Protocol     int         `json:"protocol"`
	Kind         string      `json:"kind"`
	SHA          string      `json:"sha"`
	Ref          string      `json:"ref"`
	Base         *SourceBase `json:"base,omitempty"`
	Frameworks   []string    `json:"frameworks,omitempty"`
	Linters      []string    `json:"linters,omitempty"`
	Tags         []string    `json:"tags,omitempty"`
	ChangedFiles []string    `json:"changedFiles,omitempty"`
	Timeout      string      `json:"timeout,omitempty"`
	// Paths are git-root-relative test paths or lint files, passed positionally.
	Paths []string `json:"paths,omitempty"`
	// PassThrough are the arguments after --.
	PassThrough []string `json:"passThrough,omitempty"`
	Focus       string   `json:"focus,omitempty"`     // test only
	ExtraArgs   []string `json:"extraArgs,omitempty"` // test only
	Bench       string   `json:"bench,omitempty"`     // test only
	// Failed is the snapshot JSON of the tests to re-run, resolved by the
	// client (test only); the child gets it as --failed=<file>.
	Failed json.RawMessage `json:"failed,omitempty"`
	// EnvNames are the variables the offload push's EnvPushOption carries,
	// sorted; the runner refuses a job whose stored environment differs.
	EnvNames []string `json:"envNames,omitempty"`
}

// Command is one NDJSON line the client writes on the session's stdin after the Job.
type Command struct {
	Cmd string `json:"cmd"`
}

// CmdShutdown tells the server the client has the result: it stops the child
// and ends the session with the child's exit code.
const CmdShutdown = "shutdown"

// DoctorCommand is the session command, `gavel-doctor <repo>`, that runs
// `gavel doctor` on a pushed commit. The client writes one DoctorJob on its
// stdin; the runner answers with one EventDoctor or EventError on stdout and
// streams the child's log on stderr.
const DoctorCommand = "gavel-doctor"

// DoctorJob is the request a client writes on the `gavel-doctor` session's stdin.
type DoctorJob struct {
	Protocol   int         `json:"protocol"`
	SHA        string      `json:"sha"`
	Ref        string      `json:"ref"`
	Base       *SourceBase `json:"base,omitempty"`
	Fix        bool        `json:"fix,omitempty"`
	Frameworks []string    `json:"frameworks,omitempty"`
	Linters    []string    `json:"linters,omitempty"`
	// EnvNames is Job.EnvNames.
	EnvNames []string `json:"envNames,omitempty"`
}

// Validate rejects a malformed sha or ref, or a selector that could be read as a flag.
func (j DoctorJob) Validate() error {
	if err := validateCommit(j.SHA, j.Ref); err != nil {
		return err
	}
	if err := j.Base.validate(); err != nil {
		return err
	}
	if err := validateEnvNames(j.EnvNames); err != nil {
		return err
	}
	return validateListValues(Job{Frameworks: j.Frameworks, Linters: j.Linters})
}

// validateEnvNames refuses a name a runner may not take from a client.
func validateEnvNames(names []string) error {
	for _, name := range names {
		if err := verify.ValidateRemoteEnvName(name); err != nil {
			return fmt.Errorf("job envNames: %w", err)
		}
	}
	return nil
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

// validateCommit checks a job's sha and its offload ref.
func validateCommit(sha, ref string) error {
	switch {
	case !shaPattern.MatchString(sha):
		return fmt.Errorf("job sha %q: must be a full 40 or 64 character lowercase hex object id", sha)
	case !refPattern.MatchString(ref):
		return fmt.Errorf("job ref %q: must be %s<id> with letters, digits, '_' or '-'", ref, OffloadRefPrefix)
	}
	return nil
}

// Event is one NDJSON line on the `gavel-run` or `gavel-doctor` session's stdout.
type Event struct {
	Event string `json:"event"`
	Port  int    `json:"port,omitempty"`
	Token string `json:"token,omitempty"`
	// Encoding and Data are the result event's snapshot JSON, compressed.
	Encoding string `json:"encoding,omitempty"`
	Data     []byte `json:"data,omitempty"`
	// Report is the doctor event's `gavel doctor` report JSON.
	Report json.RawMessage `json:"report,omitempty"`
	Error  string          `json:"error,omitempty"`
}

const (
	EventUI     = "ui"
	EventResult = "result"
	EventDoctor = "doctor"
	EventError  = "error"
)

// EncodingZstd is the result event's only encoding: zstd-compressed snapshot JSON.
const EncodingZstd = "zstd"

// DecodeResult decompresses a result event's snapshot.
func DecodeResult(event Event) (*testui.Snapshot, error) {
	if event.Encoding != EncodingZstd {
		return nil, fmt.Errorf("result event encoding %q: want %q", event.Encoding, EncodingZstd)
	}
	reader, err := snapshots.DecodeZstd(bytes.NewReader(event.Data))
	if err != nil {
		return nil, fmt.Errorf("decode result: %w", err)
	}
	defer reader.Close()
	var snapshot testui.Snapshot
	if err := json.NewDecoder(reader).Decode(&snapshot); err != nil {
		return nil, fmt.Errorf("decode result snapshot: %w", err)
	}
	return &snapshot, nil
}

var (
	shaPattern = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)
	refPattern = regexp.MustCompile(`^` + OffloadRefPrefix + `[A-Za-z0-9_-]+$`)
)

func (b *SourceBase) validate() error {
	if b != nil && (!shaPattern.MatchString(b.SHA) || (b.Main != "" && !shaPattern.MatchString(b.Main))) {
		return fmt.Errorf("job source base must use full lowercase commit IDs")
	}
	return nil
}

// Validate rejects a job the server must not run: an unknown kind, a
// malformed sha or ref, a selector for the other kind, or a value that could
// be read as a flag.
func (j Job) Validate() error {
	if err := j.validateKind(); err != nil {
		return err
	}
	if err := validateCommit(j.SHA, j.Ref); err != nil {
		return err
	}
	if err := j.Base.validate(); err != nil {
		return err
	}
	return j.validateSelectors()
}

func (j Job) validateKind() error {
	if j.Kind != KindTest && j.Kind != KindLint {
		return fmt.Errorf("job kind %q: must be %q or %q", j.Kind, KindTest, KindLint)
	}
	return nil
}

// validateSelectors checks everything but the commit: the selectors must fit
// the kind and no value may be read as a flag. Push options are checked with
// it, since a push names its commit through its ref updates instead.
func (j Job) validateSelectors() error {
	if err := j.validateKind(); err != nil {
		return err
	}
	switch {
	case j.Kind == KindTest && len(j.Linters) > 0:
		return fmt.Errorf("test job lists linters %v: send them as a lint job", j.Linters)
	case j.Kind == KindLint && len(j.Frameworks) > 0:
		return fmt.Errorf("lint job lists frameworks %v: send them as a test job", j.Frameworks)
	case j.Kind == KindLint && (j.Focus != "" || len(j.ExtraArgs) > 0 || j.Bench != "" || len(j.Failed) > 0):
		return fmt.Errorf("lint job sets a test selector (focus, extraArgs, bench or failed)")
	}
	return j.validateValues()
}

// validateValues checks every selector value whatever the kind: none may be
// read as a flag, split by the child, or leave the checkout.
func (j Job) validateValues() error {
	if len(j.Failed) > 0 && !json.Valid(j.Failed) {
		return fmt.Errorf("job failed: not valid JSON")
	}
	if j.Timeout != "" {
		if _, err := time.ParseDuration(j.Timeout); err != nil {
			return fmt.Errorf("job timeout %q: %w", j.Timeout, err)
		}
	}
	if err := validatePaths(j.Paths); err != nil {
		return err
	}
	if err := validateEnvNames(j.EnvNames); err != nil {
		return err
	}
	return validateListValues(j)
}

// validateListValues checks the values passed as comma-split list flags.
func validateListValues(j Job) error {
	for field, values := range map[string][]string{"frameworks": j.Frameworks, "linters": j.Linters, "tags": j.Tags, "changedFiles": j.ChangedFiles} {
		for _, value := range values {
			if value == "" || strings.HasPrefix(value, "-") || strings.Contains(value, ",") {
				return fmt.Errorf("job %s value %q: must be non-empty, may not start with '-' and may not contain ','", field, value)
			}
		}
	}
	// --extra-args=<v> cannot be read as a flag, but the child splits it on ','.
	for _, value := range j.ExtraArgs {
		if value == "" || strings.Contains(value, ",") {
			return fmt.Errorf("job extraArgs value %q: must be non-empty and may not contain ','", value)
		}
	}
	return nil
}

// validatePaths keeps every positional path a clean, relative path inside the
// checkout that cannot be read as a flag.
func validatePaths(paths []string) error {
	for _, p := range paths {
		switch {
		case p == "" || strings.HasPrefix(p, "-"):
			return fmt.Errorf("job path %q: must be non-empty and may not start with '-'", p)
		case path.IsAbs(p) || path.Clean(p) != p:
			return fmt.Errorf("job path %q: must be a clean relative path", p)
		case p == ".." || strings.HasPrefix(p, "../"):
			return fmt.Errorf("job path %q: may not leave the checkout", p)
		}
	}
	return nil
}
