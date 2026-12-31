package provision

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	flanksourceContext "github.com/flanksource/commons/context"
	"github.com/flanksource/gavel/builder/client"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/verify"
)

// Match is how an ssh runner compares with this gavel.
const (
	MatchOK            = "match"
	MatchVersion       = "version-mismatch"
	MatchProtocol      = "protocol-mismatch"
	MatchNotAuthorized = "not-authorized"
	MatchUnreachable   = "unreachable"
)

// States of the runners that have no handshake: a docker or kubernetes
// runner's container or pod, an https runner's configured, and a runner
// whose state could not be read.
const (
	StateRunning    = "running"
	StateStopped    = "stopped"
	StateAbsent     = "absent"
	StateConfigured = "configured"
	StateError      = "error"
	// StateChecking is a runner a Monitor has no answer of yet.
	StateChecking = "checking"
)

// CheckTimeout is how long a runner has to answer one question.
const CheckTimeout = 10 * time.Second

// StatusRow is one runner's status: an ssh runner's handshake result, a
// docker or kubernetes runner's container or pod state, platform and syncer,
// or an https runner's url.
type StatusRow struct {
	DashboardPort uint16 `json:"dashboardPort,omitempty"`
	Name          string `json:"name"`
	Kind          string `json:"kind"`
	URL           string `json:"url,omitempty"`
	Reachable     bool   `json:"reachable"`
	Authorized    bool   `json:"authorized"`
	Version       string `json:"version,omitempty"`
	Commit        string `json:"commit,omitempty"`
	Built         string `json:"built,omitempty"`
	Protocol      int    `json:"protocol,omitempty"`
	Platform      string `json:"platform,omitempty"`
	// Match is set for ssh runners, State for the other kinds.
	Match string `json:"match,omitempty"`
	State string `json:"state,omitempty"`
	// Ref is a docker or kubernetes runner's container or pod.
	Ref  string `json:"ref,omitempty"`
	Sync string `json:"sync,omitempty"`
	// Hint is the one thing to do about the runner.
	Hint  string `json:"hint,omitempty"`
	Error string `json:"error,omitempty"`
	// TimedOut is an Error because the runner did not answer in time.
	TimedOut bool `json:"timedOut,omitempty"`
	// Proxy is a gavel-proxy builder, Kubernetes one that a cluster runs, and API its saved API address.
	Proxy      bool   `json:"proxy,omitempty"`
	Kubernetes bool   `json:"kubernetes,omitempty"`
	API        string `json:"api,omitempty"`
	// Dashboard is the saved address of a builder's dashboard.
	Dashboard PrivateURL `json:"dashboard,omitempty"`
	// Unsaved is a builder whose config lacks what Hint saves.
	Unsaved bool `json:"unsaved,omitempty"`
	// Slots, Jobs and Resources are a builder's (StatusOptions.Builder), SlotsError why they are missing.
	Slots      *BuilderSlots     `json:"slots,omitempty"`
	Jobs       []BuilderJob      `json:"jobs,omitempty"`
	Resources  *BuilderResources `json:"resources,omitempty"`
	SlotsError string            `json:"slotsError,omitempty"`
}

// BuilderSlots counts the jobs a builder runs at once for the caller's
// organization. Used has the slots of everyone in it, and of workspaces that are
// being prepared.
type BuilderSlots struct {
	Used   int `json:"used"`
	Limit  int `json:"limit"`
	Queued int `json:"queued"`
}

// States of a BuilderJob.
const (
	JobQueued    = "queued"
	JobPreparing = "preparing"
	JobRunning   = "running"
)

// BuilderJob is a job of the caller's on a builder that has not ended.
type BuilderJob struct {
	ID    string `json:"id"`
	State string `json:"state"`
	// Description is what the job does, for people, and Command what the builder runs.
	Description string     `json:"description"`
	Command     string     `json:"command,omitempty"`
	Repo        string     `json:"repo,omitempty"`
	Created     time.Time  `json:"created"`
	Started     *time.Time `json:"started,omitempty"`
	// Queue is a queued job's place in line, if the builder tells it.
	Queue *JobQueue `json:"queue,omitempty"`
	// Usage is what the job uses, nil until the builder has measured it, and AI what its AI steps used, by model.
	Usage *client.Usage    `json:"usage,omitempty"`
	AI    []client.AIUsage `json:"ai,omitempty"`
	// Trace says that the builder records what the job does, and TraceURL is where its dashboard shows that, if the
	// dashboard's address is saved.
	Trace    bool       `json:"trace,omitempty"`
	TraceURL PrivateURL `json:"traceUrl,omitempty"`
}

// JobQueue is how many are before a job, and how many jobs run at once.
type JobQueue struct {
	Ahead int `json:"ahead"`
	Limit int `json:"limit"`
}

// BuilderResources are what the organization's jobs share, and the whole host.
type BuilderResources struct {
	CPUs                     float64 `json:"cpus,omitempty"`
	MemoryBytes              int64   `json:"memoryBytes,omitempty"`
	Load1                    float64 `json:"load1,omitempty"`
	HostCPUs                 int     `json:"hostCpus,omitempty"`
	HostMemoryBytes          uint64  `json:"hostMemoryBytes,omitempty"`
	HostMemoryAvailableBytes uint64  `json:"hostMemoryAvailableBytes,omitempty"`
}

// BuilderReading is what a gavel-proxy builder says about itself.
type BuilderReading struct {
	Slots     BuilderSlots
	Jobs      []BuilderJob
	Resources *BuilderResources
}

// BuilderStatus reads a gavel-proxy builder's slots and the caller's jobs on it.
type BuilderStatus func(ctx context.Context, name string) (BuilderReading, error)

// StatusReport is what `gavel remote status` reports, one row per runner.
type StatusReport []StatusRow

// ContainerStatus reads a docker or kubernetes runner's row; a failure to
// read it is the row's Error with State StateError, not an error.
type ContainerStatus func(ctx context.Context, name string) StatusRow

// StatusOptions selects the runners Status reports on.
type StatusOptions struct {
	Runners map[string]verify.RemoteRunner
	// Name limits the report to one runner; empty reports every one.
	Name string
	// Container reads docker and kubernetes runners; required when any is
	// reported.
	Container ContainerStatus
	// Builder reads gavel-proxy builders; nil leaves out their slots and jobs.
	Builder BuilderStatus
	// OnRow gets each row as it is ready, from several goroutines.
	OnRow func(StatusRow)
	// Timeout replaces CheckTimeout.
	Timeout time.Duration
}

// Status reports on each runner (or only opts.Name), one task per runner
// run concurrently: ssh runners handshake and compare with the local version.
func (p *Provisioner) Status(ctx context.Context, opts StatusOptions) (StatusReport, error) {
	names, err := opts.names()
	if err != nil {
		return nil, err
	}
	group := clicky.StartGroup[StatusRow]("remote status", clickytask.WithGroupContext(ctx))
	handles := make([]clickytask.TypedTask[StatusRow], len(names))
	for i, name := range names {
		handles[i] = group.Add("runner "+name, p.statusTask(name, opts), noRetry)
	}
	rows := make(StatusReport, len(names))
	for i, handle := range handles {
		row, err := handle.GetResult()
		if err == nil && handle.Status() == clickytask.StatusCancelled {
			err = errors.Join(errors.New("cancelled"), context.Cause(ctx))
		}
		if err != nil {
			return nil, fmt.Errorf("status of runner %s: %w", names[i], err)
		}
		rows[i] = row
	}
	return rows, nil
}

// Checking is the report before any runner has answered.
func (o StatusOptions) Checking() (StatusReport, error) {
	names, err := o.names()
	if err != nil {
		return nil, err
	}
	report := make(StatusReport, len(names))
	for i, name := range names {
		report[i] = checkingRow(name, o.Runners[name])
	}
	return report, nil
}

func (o StatusOptions) names() ([]string, error) {
	if len(o.Runners) == 0 {
		return nil, errors.New("no remote runners are configured: add one with gavel remote add <name> <[user@]host[:sshport]> or gavel remote add <name> --runtime docker")
	}
	names := slices.Sorted(maps.Keys(o.Runners))
	if o.Name != "" {
		if _, ok := o.Runners[o.Name]; !ok {
			return nil, fmt.Errorf("no remote runner named %q (configured: %s)", o.Name, strings.Join(names, ", "))
		}
		names = []string{o.Name}
	}
	for _, name := range names {
		if kind := o.Runners[name].Kind(); o.Container == nil && (kind == verify.RunnerDocker || kind == verify.RunnerKubernetes) {
			return nil, fmt.Errorf("provisioner: StatusOptions.Container is required for %s runner %s", kind, name)
		}
	}
	return names, nil
}

// statusTask checks one runner. Its task finishes as a warning unless the
// runner is healthy.
func (p *Provisioner) statusTask(name string, opts StatusOptions) func(flanksourceContext.Context, *clickytask.Task) (StatusRow, error) {
	return func(ctx flanksourceContext.Context, t *clickytask.Task) (StatusRow, error) {
		row, err := p.Check(ctx, name, opts)
		if err != nil {
			return StatusRow{}, err
		}
		health := row.Health()
		t.SetName(name + ": " + health.Summary)
		t.SetDescription(row.problem())
		if health.Level != HealthOK {
			t.SetStatus(clickytask.StatusWarning)
		}
		if opts.OnRow != nil {
			opts.OnRow(row)
		}
		return row, nil
	}
}

// Check asks one runner of opts, which has CheckTimeout for each answer. That it
// does not answer is in the row, not an error.
func (p *Provisioner) Check(ctx context.Context, name string, opts StatusOptions) (StatusRow, error) {
	runner := opts.Runners[name]
	var row StatusRow
	switch runner.Kind() {
	case verify.RunnerSSH:
		if p.Handshake == nil {
			return StatusRow{}, errors.New("provisioner: Handshake is required")
		}
		asked, done := opts.deadline(ctx)
		defer done()
		var err error
		if row, err = p.statusRow(asked, name, runner); err != nil {
			return StatusRow{}, err
		}
		row.timedOut(asked, opts.timeout())
		if row.TimedOut || row.Match == MatchUnreachable {
			row.Hint = "Check that its host is on and that this machine can reach it"
		}
		row = row.ReadBuilder(ctx, opts)
	case verify.RunnerHTTPS:
		row = StatusRow{URL: runner.URL(), State: StateConfigured}
	default:
		asked, done := opts.deadline(ctx)
		defer done()
		row = opts.Container(asked, name)
		row.timedOut(asked, opts.timeout())
		if row.TimedOut && runner.Kind() == verify.RunnerKubernetes {
			row.Hint = "Check that this machine can reach its cluster"
		}
		if runner.Proxy != nil {
			row.DashboardPort = runner.Proxy.DashboardPort
		}
	}
	row.Name, row.Kind = name, runner.Kind()
	return row, nil
}

func (o StatusOptions) timeout() time.Duration { return cmp.Or(o.Timeout, CheckTimeout) }

func (o StatusOptions) deadline(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, o.timeout())
}

func (r *StatusRow) timedOut(asked context.Context, limit time.Duration) {
	if r.Error == "" || !errors.Is(asked.Err(), context.DeadlineExceeded) {
		return
	}
	r.TimedOut, r.Error = true, noAnswer(limit)+": "+r.Error
}

func noAnswer(limit time.Duration) string { return "no answer within " + limit.String() }

// ReadBuilder is the row with a builder's present slots and jobs. A builder with
// an API is asked over that, whatever its ssh listener answered.
func (r StatusRow) ReadBuilder(ctx context.Context, opts StatusOptions) StatusRow {
	if opts.Builder == nil || !r.Proxy || !r.Authorized && r.API == "" {
		return r
	}
	r.Slots, r.Jobs, r.Resources, r.SlotsError = nil, nil, nil, ""
	asked, done := opts.deadline(ctx)
	defer done()
	reading, err := opts.Builder(asked, r.Name)
	switch {
	case err != nil && errors.Is(asked.Err(), context.DeadlineExceeded):
		r.SlotsError = noAnswer(opts.timeout()) + ": " + err.Error()
	case err != nil:
		r.SlotsError = err.Error()
	default:
		r.Slots, r.Jobs, r.Resources = &reading.Slots, reading.Jobs, reading.Resources
		for i, job := range r.Jobs {
			if job.Trace {
				r.Jobs[i].TraceURL = r.Dashboard.Job(job.ID)
			}
		}
	}
	return r
}

func (p *Provisioner) statusRow(ctx context.Context, name string, runner verify.RemoteRunner) (StatusRow, error) {
	row := StatusRow{Name: name, URL: runner.URL(), DashboardPort: runner.SSH.DashboardPort, Proxy: runner.SSH.Proxy, API: runner.SSH.API, Dashboard: PrivateURL(runner.SSH.Dashboard)}
	info, err := p.Handshake(ctx, runner)
	switch {
	case errors.Is(err, remote.ErrNotAuthorized):
		// The ssh server answered but refused every key.
		row.Error, row.Reachable, row.Match = err.Error(), true, MatchNotAuthorized
		row.Hint = fmt.Sprintf("Run gavel remote add %s <host> to authorize this client's key", name)
		return row, nil
	case err != nil:
		row.Error, row.Match = err.Error(), MatchUnreachable
		return row, nil
	}
	if info.Proxy != nil {
		row.Proxy, row.Kubernetes = true, info.Proxy.Kubernetes
	}
	update := capital(info.UpdateAdvice(name))
	row.Reachable, row.Authorized = true, true
	row.Version, row.Commit, row.Built = info.Version, info.Commit, info.Built
	row.Protocol, row.Platform = info.Protocol, info.OS+"/"+info.Arch
	save, err := SaveBuilderHint(name, runner, info.Proxy)
	if err != nil {
		return StatusRow{}, err
	}
	row.Unsaved = save != ""
	switch {
	case info.Protocol != job.ProtocolVersion:
		row.Match, row.Hint = MatchProtocol, fmt.Sprintf("%s: it speaks protocol %d, this gavel %d", update, info.Protocol, job.ProtocolVersion)
	case info.Version != p.LocalVersion:
		row.Match, row.Hint = MatchVersion, update+" to give it this gavel's version, "+p.LocalVersion
	default:
		row.Match = MatchOK
	}
	if row.Unsaved && row.Match != MatchProtocol {
		row.Hint = capital(save)
	}
	return row, nil
}

func capital(text string) string {
	if text == "" {
		return ""
	}
	return strings.ToUpper(text[:1]) + text[1:]
}
