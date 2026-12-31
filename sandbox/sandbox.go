// Package sandbox runs gavel jobs in isolated Kubernetes Jobs or containers for hosted mode.
// Jobs never receive database or GitHub credentials; they report back through the run API.
package sandbox

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"k8s.io/apimachinery/pkg/api/resource"
)

// Job is one sandboxed run.
type Job struct {
	RunID   uuid.UUID
	Scope   tenant.Scope
	Image   string
	Command []string // e.g. ["gavel","runner","exec","--run","<id>"]
	// Env holds non-secret settings: GAVEL_SERVER, GAVEL_RUN_ID, GAVEL_DB=off, CI=1.
	Env map[string]string
	// SecretEnv holds credentials, GAVEL_RUN_TOKEN and model API keys, which never appear on a
	// command line or in a pod spec.
	SecretEnv map[string]string
	// Credentials are the organization's model keys substrate's egress gateway injects into the
	// job's requests; other executors ignore them.
	Credentials []substrate.Credential
	Limits      Limits
	// Source is the repository the job's commit is in, for an executor that brings the source
	// into the job itself; nil leaves the job to download it.
	Source *JobSource
	// Template is the substrate template the job's environment is created from, its
	// organization's; empty is the executor's own. Other executors ignore it.
	Template string
	// Environment, when set, is the sticky sandbox's substrate environment the job runs in, which
	// is kept running after it, in place of one created for the job. Other executors ignore it.
	Environment string
	// OnEnvironmentEvent receives what happens to the job's substrate environment, from its
	// creation to its deletion, as captain reports it. Other executors don't call it.
	OnEnvironmentEvent func(promptrun.EnvironmentEvent)
	// BeforeEnvironment, when set, is called with the UID of the actor created for the job, before
	// it first resumes. An error ends the job. Other executors don't call it.
	BeforeEnvironment func(ctx context.Context, actorUID string) error
	// calls keeps what each of the job's calls to serve was answered, so a job taken over that
	// replays a call, such as posting its results, is answered as it was rather than serve acting
	// again. Without one, each call is answered as it comes. Other executors ignore it.
	calls answeredCalls
}

// JobSource is the repository on serve a job's commit is in.
type JobSource struct {
	GitDir string
	// Commit names the job's commit in GitDir: its SHA, or else its ref.
	Commit string
}

// Limits bounds a job. CPU and Memory are Kubernetes quantities ("2", "500m", "4Gi").
type Limits struct {
	CPU     string
	Memory  string
	Timeout time.Duration
}

// DefaultLimits apply to whatever a job leaves unset.
var DefaultLimits = Limits{CPU: "2", Memory: "4Gi", Timeout: 60 * time.Minute}

// withDefaults fills unset limits from DefaultLimits.
func (l Limits) withDefaults() Limits {
	if l.CPU == "" {
		l.CPU = DefaultLimits.CPU
	}
	if l.Memory == "" {
		l.Memory = DefaultLimits.Memory
	}
	if l.Timeout == 0 {
		l.Timeout = DefaultLimits.Timeout
	}
	return l
}

// Result is how a job ended.
type Result struct {
	ExitCode int
}

// Handle follows a submitted job.
type Handle interface {
	// Logs follows the job's output until it exits.
	Logs(ctx context.Context) (io.ReadCloser, error)
	Wait(ctx context.Context) (Result, error)
	Cancel(ctx context.Context) error
	// Ref names the job in its backend: a Kubernetes Job name or a container name.
	Ref() string
}

// Provisioned is a Handle whose job waits, after it is submitted, for its environment to be
// created and to start. Started is closed once the job runs there; a job that ends first never
// ran. A Handle that isn't one runs its job once it is submitted.
type Provisioned interface {
	Started() <-chan struct{}
}

// Detachable is a Handle whose job runs on in its environment when let go: Detach leaves it running
// for a serve to take over, and its Wait then returns promptrun.ErrDetached.
type Detachable interface {
	Detach(ctx context.Context) error
}

// TakesOver is an executor that takes over a job a serve before this one detached from, in the
// environment its attachment names, handing over the job's messages from its start, the first seen
// of them as replayed.
type TakesOver interface {
	TakeOver(ctx context.Context, job Job, attachment json.RawMessage, seen int) (Handle, error)
}

// Executor submits jobs to a backend.
type Executor interface {
	Submit(ctx context.Context, job Job) (Handle, error)
	Name() string
}

// Sweeper is an executor that can delete what runs left behind when serve died before their end.
type Sweeper interface {
	// Sweep deletes the environments of runs created more than lifetime ago, which no live run
	// can be, and returns their names.
	Sweep(ctx context.Context, lifetime time.Duration) ([]string, error)
}

// JobName is the backend name of run's job, and of the environment an agent run runs in on substrate.
func JobName(run uuid.UUID) string {
	return jobPrefix + run.String()
}

// jobPrefix starts every run's job name.
const jobPrefix = "gavel-run-"

// RunOfJob is the run whose job is named name; false when name isn't one JobName gives.
func RunOfJob(name string) (uuid.UUID, bool) {
	raw, found := strings.CutPrefix(name, jobPrefix)
	if !found {
		return uuid.UUID{}, false
	}
	run, err := uuid.Parse(raw)
	return run, err == nil
}

// SubstrateActor is the SPIFFE ID substrate's egress gateway reports for run's environment in
// atespace, the actor named after the run.
func SubstrateActor(atespace string, run uuid.UUID) string {
	return substrate.SPIFFEID(atespace, JobName(run))
}

// sortedEnv lists env as KEY=VALUE, sorted, rejecting a name that would split differently.
func sortedEnv(env map[string]string) ([]string, error) {
	pairs := make([]string, 0, len(env))
	for key, value := range env {
		if key == "" || strings.ContainsAny(key, "=\n\x00") {
			return nil, fmt.Errorf("sandbox job has an invalid environment variable name %q", key)
		}
		if strings.ContainsAny(value, "\n\x00") {
			return nil, fmt.Errorf("sandbox job's environment variable %s has a newline or NUL in its value", key)
		}
		pairs = append(pairs, key+"="+value)
	}
	sort.Strings(pairs)
	return pairs, nil
}

// sortedKeys lists env's names in order.
func sortedKeys(env map[string]string) []string {
	keys := make([]string, 0, len(env))
	for key := range env {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

// cpuCores is a Kubernetes CPU quantity as a number of cores.
func cpuCores(quantity string) (string, error) {
	parsed, err := resource.ParseQuantity(quantity)
	if err != nil || parsed.Sign() <= 0 {
		return "", fmt.Errorf("sandbox job's CPU limit %q is not a positive quantity such as 2 or 500m", quantity)
	}
	return fmt.Sprintf("%g", parsed.AsApproximateFloat64()), nil
}

// memoryBytes is a Kubernetes memory quantity in bytes.
func memoryBytes(quantity string) (int64, error) {
	parsed, err := resource.ParseQuantity(quantity)
	if err != nil || parsed.Sign() <= 0 {
		return 0, fmt.Errorf("sandbox job's memory limit %q is not a positive quantity such as 4Gi", quantity)
	}
	return parsed.Value(), nil
}
