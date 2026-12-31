// Package job is the wire contract of one offloaded `gavel test|lint` run and
// its execution on the runner: a client sends a Job, the runner runs the
// child `gavel test|lint` in the synced source and answers with NDJSON Events.
package job

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/flanksource/gavel/builder/client"
	"github.com/flanksource/gavel/snapshots"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
)

// ProtocolVersion is the version of this wire contract. A client and a runner
// that speak different protocols refuse to run a job together. Version 4
// preserves test cells, shards and implicit framework assignments.
const ProtocolVersion = 4

const (
	KindTest = "test"
	KindLint = "lint"
)

// SourceBase identifies the committed history shared by subsequent pushes.
type SourceBase struct {
	SHA  string `json:"sha"`
	Main string `json:"main,omitempty"`
}

// Job is the request a client sends a runner. The runner builds the child
// argv from these structured fields only.
type Job struct {
	// Protocol is the client's ProtocolVersion; the runner refuses another.
	Protocol int    `json:"protocol"`
	Kind     string `json:"kind"`
	// SHA, Ref and Base name the pushed commit of a job that travels by git
	// push (https runners); a job run in an already synced source leaves them empty.
	SHA          string      `json:"sha,omitempty"`
	Ref          string      `json:"ref,omitempty"`
	Base         *SourceBase `json:"base,omitempty"`
	Frameworks   []string    `json:"frameworks,omitempty"`
	Linters      []string    `json:"linters,omitempty"`
	Tags         []string    `json:"tags,omitempty"`
	ChangedFiles []string    `json:"changedFiles,omitempty"`
	Timeout      string      `json:"timeout,omitempty"`
	// Paths are git-root-relative test paths or lint files, passed positionally.
	Paths []string `json:"paths,omitempty"`
	// Packages makes Paths the test packages themselves, tested whether or not
	// they have tests, rather than trees to discover packages in (test only).
	Packages bool `json:"packages,omitempty"`
	// WholeSuites runs every test of a Ginkgo package, not only its RunSpecs
	// bootstrap (test only).
	WholeSuites bool `json:"wholeSuites,omitempty"`
	// PassThrough are the arguments after --.
	PassThrough []string `json:"passThrough,omitempty"`
	Focus       string   `json:"focus,omitempty"`     // test only
	ExtraArgs   []string `json:"extraArgs,omitempty"` // test only
	Bench       string   `json:"bench,omitempty"`     // test only
	Cell        string   `json:"cell,omitempty"`
	Shard       string   `json:"shard,omitempty"`
	NoMatrix    bool     `json:"noMatrix,omitempty"`
	// NoRecurse tests only Paths, not the packages below them (test only).
	NoRecurse          bool `json:"noRecurse,omitempty"`
	AssignedFrameworks bool `json:"assignedFrameworks,omitempty"`
	// Failed is the snapshot JSON of the tests to re-run, resolved by the
	// client (test only); the child gets it as --failed=<file>.
	Failed json.RawMessage `json:"failed,omitempty"`
	// Slots is how many of the runner's slots the router chose for the job. The
	// runner takes up to that many without waiting and answers EventBusy when
	// none is free; 0 lets the child take and wait for slots of its own.
	Slots int `json:"slots,omitempty"`
	// Prepared is set for a job that runs in a copy of a workspace, home
	// directory included, that was prepared before (prepare.HomeLease).
	Prepared bool `json:"prepared,omitempty"`
	// Env is the child's environment on top of the runner's own
	// (verify.RemoteConfig.ResolveEnv).
	Env map[string]string `json:"env,omitempty"`
	// EnvNames are the variables an https push carries in its push option
	// instead of Env, so their values never land in a pushed commit.
	EnvNames []string `json:"envNames,omitempty"`
	// ReportUsage asks for EventUsage. Only a client that reads it may: an older one fails on an event it does not
	// know, while an older runner ignores the field.
	ReportUsage bool `json:"reportUsage,omitempty"`
}

// Command is one NDJSON line the client writes after the Job.
type Command struct {
	Cmd string `json:"cmd"`
}

// CmdShutdown tells the runner the client has the result: it stops the child
// and ends the job with the child's exit code.
const CmdShutdown = "shutdown"

// Event is one NDJSON line a runner answers a job with.
type Event struct {
	Event string `json:"event"`
	Port  int    `json:"port,omitempty"`
	Token string `json:"token,omitempty"`
	// Encoding and Data are the result event's snapshot JSON, compressed.
	Encoding string `json:"encoding,omitempty"`
	Data     []byte `json:"data,omitempty"`
	// Report is the doctor event's `gavel doctor` report JSON.
	Report json.RawMessage `json:"report,omitempty"`
	// AI is what the run's AI steps used in all so far, by model, in the usage event.
	AI    []client.AIUsage `json:"ai,omitempty"`
	Error string           `json:"error,omitempty"`
}

const (
	EventUI     = "ui"
	EventResult = "result"
	EventError  = "error"
	// EventUsage replaces the totals of earlier ones. It is sent after they change, for a job with ReportUsage.
	EventUsage = "usage"
	// EventBusy ends a job with Slots set that found none free: nothing ran.
	EventBusy = "busy"
)

// ErrBusy is a job its runner turned away with EventBusy.
var ErrBusy = errors.New("the runner has no free slot")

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

// Validate rejects a job a runner must not run: an unknown kind, a selector
// for the other kind, a value that could be read as a flag, or an environment
// name a runner may not take from a client. The pushed commit (SHA, Ref,
// Base) is the push transport's to check.
func (j Job) Validate() error {
	if j.Kind != KindTest && j.Kind != KindLint {
		return fmt.Errorf("job kind %q: must be %q or %q", j.Kind, KindTest, KindLint)
	}
	switch {
	case j.Kind == KindTest && len(j.Linters) > 0:
		return fmt.Errorf("test job lists linters %v: send them as a lint job", j.Linters)
	case j.Kind == KindLint && len(j.Frameworks) > 0:
		return fmt.Errorf("lint job lists frameworks %v: send them as a test job", j.Frameworks)
	case j.Kind == KindLint && (j.Focus != "" || len(j.ExtraArgs) > 0 || j.Bench != "" || len(j.Failed) > 0 || j.Cell != "" || j.Shard != "" || j.NoMatrix || j.NoRecurse || j.AssignedFrameworks || j.Packages || j.WholeSuites):
		return fmt.Errorf("lint job sets a test selector")
	case j.Packages && len(j.Paths) == 0:
		return fmt.Errorf("job packages: lists none in paths")
	case j.Cell != "" && (j.NoMatrix || j.Shard != ""):
		return fmt.Errorf("job cell conflicts with shard or noMatrix")
	}
	return j.ValidateValues()
}

// ValidateValues checks every selector value whatever the kind: none may be
// read as a flag, split by the child, or leave the checkout.
func (j Job) ValidateValues() error {
	if j.Slots < 0 {
		return fmt.Errorf("job slots %d: must not be negative", j.Slots)
	}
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
	if err := ValidateEnvNames(j.EnvNames); err != nil {
		return err
	}
	for name := range j.Env {
		if err := verify.ValidateRemoteEnvName(name); err != nil {
			return fmt.Errorf("job env: %w", err)
		}
	}
	return ValidateListValues(map[string][]string{"frameworks": j.Frameworks, "linters": j.Linters, "tags": j.Tags,
		"changedFiles": j.ChangedFiles}, j.ExtraArgs)
}

// ValidateEnvNames refuses a name a runner may not take from a client.
func ValidateEnvNames(names []string) error {
	for _, name := range names {
		if err := verify.ValidateRemoteEnvName(name); err != nil {
			return fmt.Errorf("job envNames: %w", err)
		}
	}
	return nil
}

// ValidateListValues checks the values passed as comma-split list flags, by
// field, and the --extra-args values.
func ValidateListValues(lists map[string][]string, extraArgs []string) error {
	for field, values := range lists {
		for _, value := range values {
			if value == "" || strings.HasPrefix(value, "-") || strings.Contains(value, ",") {
				return fmt.Errorf("job %s value %q: must be non-empty, may not start with '-' and may not contain ','", field, value)
			}
		}
	}
	// --extra-args=<v> cannot be read as a flag, but the child splits it on ','.
	for _, value := range extraArgs {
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

// ChildArgs is the `gavel test|lint` argv for a job run in src. The child
// writes its result to fd 4 and keeps its UI up until it is stopped. Every
// value uses the --flag=value form so none can be read as a separate flag;
// paths are validated not to start with '-', and pass-through follows --.
func ChildArgs(gavelPath string, j Job, src, failed string) []string {
	args := []string{gavelPath, j.Kind,
		"--work-dir", src, "--no-remote",
		"--ui", "--ui-listener-fd", fmt.Sprint(UIListenerFD), "--result-fd", fmt.Sprint(ResultFD),
		"--no-progress", "--prepare",
	}
	if j.ReportUsage {
		args = append(args, "--usage-fd", fmt.Sprint(UsageFD))
	}
	if j.Kind == KindTest {
		args = append(args, "--skip-hooks")
	}
	args = append(args, SelectorArgs(j)...)
	if failed != "" {
		args = append(args, "--failed="+failed)
	}
	args = append(args, j.Paths...)
	if len(j.PassThrough) > 0 {
		args = append(append(args, "--"), j.PassThrough...)
	}
	return args
}

// SelectorArgs are a validated job's selectors as --flag=value arguments.
func SelectorArgs(j Job) []string {
	var args []string
	add := func(flag string, values ...string) {
		for _, value := range values {
			if value != "" {
				args = append(args, "--"+flag+"="+value)
			}
		}
	}
	if j.AssignedFrameworks {
		add("assigned-framework", j.Frameworks...)
	} else {
		add("framework", j.Frameworks...)
	}
	add("cell", j.Cell)
	add("shard", j.Shard)
	if j.NoMatrix {
		args = append(args, "--no-matrix")
	}
	if j.NoRecurse {
		args = append(args, "--recursive=false")
	}
	if j.Packages {
		args = append(args, "--exact-packages")
	}
	if j.WholeSuites {
		args = append(args, "--whole-suites")
	}
	add("linters", j.Linters...)
	add("tags", j.Tags...)
	add("changed-files", j.ChangedFiles...)
	add("timeout", j.Timeout)
	add("focus", j.Focus)
	add("extra-args", j.ExtraArgs...)
	add("bench", j.Bench)
	return args
}
