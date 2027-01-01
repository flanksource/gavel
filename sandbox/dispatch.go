// Dispatches sandbox runs: records each in sandbox_runs, submits its job with a run token, streams
// its log to the organization's blob store and the caller, and records how it ended.
package sandbox

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/captain/pkg/substrate"
	clickytask "github.com/flanksource/clicky/task"
	"github.com/flanksource/commons-db/blob"
	commonscontext "github.com/flanksource/commons/context"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/billing"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// runKinds are the kinds sandbox_runs accepts.
var runKinds = []string{"test", "lint", "push-check", "agent"}

// RunSpec is what a sandbox job runs; the run API serves it to the job.
type RunSpec struct {
	Kind   string    `json:"kind"` // test, lint, push-check or agent
	Args   []string  `json:"args,omitempty"`
	RepoID uuid.UUID `json:"repoId"`
	Ref    string    `json:"ref,omitempty"`
	SHA    string    `json:"sha,omitempty"`
	// Group ties together the runs one request started: a test per cell, and a verify's lint.
	Group *uuid.UUID `json:"group,omitempty"`
	// Cell is the test cell of the repository's .gavel.yaml that a test run covers; empty is all.
	Cell   string     `json:"cell,omitempty"`
	TodoID *uuid.UUID `json:"todoId,omitempty"`
	Step   string     `json:"step,omitempty"`
	// PR is the URL of the PR an agent run works on, the one PR serve acts on for it.
	PR string `json:"pr,omitempty"`
	// Sandbox is the sticky sandbox a test or lint run runs in, after the runs ahead of it there;
	// nil runs it in an environment of its own.
	Sandbox *uuid.UUID `json:"sandbox,omitempty"`
	// Models are the models an agent run's step asks for, as its spec names one and as captain
	// resolves it: a used-up budget for any of them refuses the run before it starts.
	Models []string `json:"models,omitempty"`
	// Provider is the provider of an agent run's model, such as anthropic or openai: the run is
	// refused when its organization has no key of it.
	Provider string `json:"provider,omitempty"`
	// FallbackProviders are the providers of an agent run's fallback models other than Provider,
	// whose keys the run is given as well.
	FallbackProviders []string `json:"fallbackProviders,omitempty"`
	// DroppedFallbacks are the fallback models of an agent run's step that none of its
	// organization's keys enables, which the run goes without.
	DroppedFallbacks []string `json:"droppedFallbacks,omitempty"`
	// Requested is the model, and effort, an agent run's step asked for when its key doesn't
	// enable them and the run is on the key's default instead; empty when it runs on what it asked.
	Requested string `json:"requested,omitempty"`
	// PresetKeys are the organization's keys, by provider, that the runtime presets of an agent
	// run's step name, which it uses for those providers.
	PresetKeys    map[string]uuid.UUID `json:"presetKeys,omitempty"`
	PublishBranch string               `json:"publishBranch,omitempty"`
	ContinueFrom  string               `json:"continueFrom,omitempty"`
}

// Dispatcher starts sandbox runs on an Executor.
type Dispatcher struct {
	DB       *gorm.DB
	Executor Executor
	// Logs is an organization's part of the blob store; run logs go to runs/<id>/log.txt in it.
	Logs  func(org uuid.UUID) blob.Store
	Image string
	// Server is gavel serve's public URL, which the job calls back with its run token.
	Server   string
	TokenKey []byte
	Limits   Limits
	// SecretEnv is added to every job's secrets: the model API keys agent runs use.
	SecretEnv map[string]string
	// Keys are organizations' model keys. With CredentialURI set, each job is given its
	// organization's keys as credentials the gateway injects, which CredentialURI names for the
	// run, and an agent run without one is refused.
	Keys          modelkeys.Store
	CredentialURI func(run uuid.UUID, provider string) string
	// Telltale, when set, has each run reach the services telltale fronts through it.
	Telltale *Telltale
	// Sources, when set, gives each job the repository its commit is in, for an executor that
	// brings the source into the job, and has the job's runner clone it from the checkout the job
	// starts in.
	Sources *Sources
	// Templates, when set, creates each run's environment from its organization's substrate
	// template, whose name and size the run records.
	Templates *OrgTemplates
	// Cache, when set with Templates, serves each run its organization's shared caches.
	Cache CacheProxy
	// Admission, when set with Templates, admits each run within its organization's budgets: a
	// run is refused, or waits its turn, as they say, and Enforce stops running runs.
	Admission *Admission
	// Sticky, when set, runs a test or lint run that names a sticky sandbox there.
	Sticky *StickySandboxes
	// Plans, when set, are the Clerk Billing plans whose compute minutes, storage and sticky
	// sandboxes the organizations are held to. The minutes count a run at the default sandbox
	// size, so organization admins can't change it.
	Plans *billing.Catalog

	// active are the running runs Enforce can stop.
	activeMu  sync.Mutex
	active    map[uuid.UUID]*activeRun
	stopping  bool
	launching sync.WaitGroup
}

// ErrNoModelKey refuses an agent run whose organization has no key of its model's provider.
var ErrNoModelKey = errors.New("this organization has no model key")

// ModelKey is the key the runs of provider that user starts in org use: the key of provider among
// presetKeys, those the run's presets name, when they name one; else user's personal key of
// provider when they have one, else org's in use. ok is false when the dispatcher gives runs no
// keys, or there is none. A run without a user, such as a system job's, never uses a personal key.
func (d *Dispatcher) ModelKey(ctx context.Context, org uuid.UUID, user *uuid.UUID, provider string, presetKeys map[string]uuid.UUID) (key modelkeys.Summary, ok bool, err error) {
	if d.CredentialURI == nil {
		return key, false, nil
	}
	if id, named := presetKeys[provider]; named {
		key, err := d.Keys.Key(ctx, org, id)
		if err != nil {
			return key, false, fmt.Errorf("load the %s key the run's presets name: %w", modelkeys.ProviderLabel(provider), err)
		}
		return key, true, nil
	}
	selected, err := d.Keys.RunKey(ctx, org, user, provider)
	if selected == nil {
		return key, false, err
	}
	return *selected, true, nil
}

// credentials pins a key of each provider the run calls, as ModelKey picks them, an agent run's
// user's personal keys included. An agent run calls its model's provider, and is refused without a
// key of it, and each other provider its fallbacks call (FallbackProviders); a run naming no model
// is given Anthropic's, when there is one. A run never holds both OpenRouter's and Anthropic's,
// because OpenRouter and Anthropic runs use the same Claude process, where OpenRouter's bearer
// token would compete with Anthropic's API key or OAuth token.
func (d *Dispatcher) credentials(ctx context.Context, org uuid.UUID, user *uuid.UUID, run uuid.UUID, spec RunSpec) ([]substrate.Credential, []modelkeys.Summary, error) {
	if d.CredentialURI == nil {
		return nil, nil, nil
	}
	if spec.Kind == "agent" && spec.Provider == "" {
		return nil, nil, errors.New("an agent run names the provider of its model, which picks the model key it needs")
	}
	providers := []string{"anthropic"}
	if spec.Kind == "agent" {
		providers = append([]string{spec.Provider}, spec.FallbackProviders...)
	} else {
		user = nil
	}
	if slices.Contains(providers, "openrouter") && slices.Contains(providers, "anthropic") {
		return nil, nil, errors.New("an agent run can't call OpenRouter and Anthropic together: OpenRouter's token takes the place of Anthropic's key in Claude, so drop one of them from the step's models")
	}
	var credentials []substrate.Credential
	var keys []modelkeys.Summary
	for i, provider := range providers {
		key, ok, err := d.ModelKey(ctx, org, user, provider, spec.PresetKeys)
		switch {
		case err != nil:
			return nil, nil, err
		case !ok && i == 0 && spec.Kind == "agent":
			personal := ""
			if slices.ContainsFunc(modelkeys.PersonalKinds, func(k modelkeys.Kind) bool { return k.Provider == provider }) {
				personal = ", or you add your own to your profile"
			}
			return nil, nil, fmt.Errorf("%w: none of %s's, whose model the run calls; an organization admin adds one under LLM tokens in the organization's Connections settings%s",
				ErrNoModelKey, modelkeys.ProviderLabel(provider), personal)
		case !ok:
			continue
		}
		k, ok := modelkeys.KindOf(key)
		if !ok {
			return nil, nil, fmt.Errorf("the %s key %q is of kind %q, which gavel no longer knows; set it again", key.Provider, key.Name, key.Kind)
		}
		credentials = append(credentials, substrate.Credential{Host: k.Host, Header: k.Header, Prefix: k.Prefix, Env: k.Env, URI: d.CredentialURI(run, k.Provider)})
		keys = append(keys, key)
	}
	// A token whose budget is used up holds back the agent runs that would call it, as the
	// organization's model budgets do.
	if spec.Kind == "agent" {
		if err := UsedUpTokens(ctx, d.Keys, keys); err != nil {
			return nil, nil, err
		}
	}
	return credentials, keys, nil
}

// RunTimeout is the longest a run may work.
func (d *Dispatcher) RunTimeout() time.Duration {
	return d.Limits.withDefaults().Timeout
}

// reportTime is how long a run has, past its timeout, to report how it ended.
const reportTime = 15 * time.Minute

// RunLifetime is how long a run's token, and so the run, may last: its timeout plus reportTime.
func (d *Dispatcher) RunLifetime() time.Duration {
	return d.RunTimeout() + reportTime
}

// telltaleLifetime is how long a run's telltale token lasts from when the run is recorded: the
// longest it may wait for room and then its lifetime. telltale checks the token once per tunnel,
// and the run opens tunnels until it ends, so a shorter token fails the run's later GitHub calls;
// past its lifetime the run is failed and its environment swept, so none outlives it.
func (d *Dispatcher) telltaleLifetime() time.Duration {
	lifetime := d.RunLifetime()
	if d.Admission != nil {
		lifetime += d.Admission.Wait
	}
	return lifetime
}

// Run is a dispatched run.
type Run struct {
	ID   uuid.UUID
	done chan struct{}

	mu sync.Mutex
	// handle is the run's job once it is submitted; stopWaiting takes it out of its
	// organization's line while it waits for room.
	handle      Handle
	stopWaiting context.CancelFunc
	// cancelled is a Cancel that came before handle, for the launch under way to act on.
	cancelled bool

	result Result
	err    error
}

// Wait blocks until the run ends and returns its result.
func (r *Run) Wait(ctx context.Context) (Result, error) {
	select {
	case <-r.done:
		return r.result, r.err
	case <-ctx.Done():
		return Result{}, ctx.Err()
	}
}

// Cancel stops the run's job, or, while the run waits for room, takes it out of line.
func (r *Run) Cancel(ctx context.Context) error {
	r.mu.Lock()
	handle, stopWaiting := r.handle, r.stopWaiting
	r.cancelled = true
	r.mu.Unlock()
	if handle != nil {
		return handle.Cancel(ctx)
	}
	if stopWaiting != nil {
		stopWaiting()
	}
	return nil
}

// Start records a queued run, submits its job and follows it in the background. output, when
// set, receives the run's log as it arrives. The returned Run is set even when submitting fails,
// so the caller can name the failed record.
func (d *Dispatcher) Start(ctx context.Context, scope tenant.Scope, spec RunSpec, output io.Writer) (*Run, error) {
	return d.StartRun(ctx, uuid.New(), scope, spec, output)
}

// StartRun is Start for a run whose ID the caller chose, so it can be ready for the run's
// messages before its job starts. A run its organization's budgets have no room for is refused;
// one that must wait for room is returned queued, its job submitted once it has room, and output
// is told why it waits.
func (d *Dispatcher) StartRun(ctx context.Context, id uuid.UUID, scope tenant.Scope, spec RunSpec, output io.Writer) (*Run, error) {
	d.activeMu.Lock()
	stopping := d.stopping
	d.activeMu.Unlock()
	if stopping {
		return nil, errShuttingDown
	}
	recorded, err := d.record(ctx, id, scope, spec)
	if err != nil {
		return nil, err
	}
	run := &Run{ID: id, done: make(chan struct{})}
	if spec.Sandbox != nil {
		return run, d.startSticky(ctx, run, scope, spec, recorded, output)
	}
	ticket, err := d.admit(ctx, id, scope.OrgID, Demand{Size: recorded.template.Size, ModelCalls: spec.Kind == "agent", Models: spec.Models})
	if err != nil {
		return run, err
	}
	if queued, reason := ticket.Queued(); queued {
		d.setStatusMessage(context.WithoutCancel(ctx), id, "waiting", reason)
		waitCtx, stopWaiting := context.WithCancel(context.WithoutCancel(ctx))
		run.stopWaiting = stopWaiting
		go func() {
			defer stopWaiting()
			if err := d.waitForRoom(waitCtx, id, ticket, output); err != nil {
				run.err = err
				close(run.done)
				return
			}
			if err := d.launch(ctx, run, scope, spec, recorded, ticket, output); err != nil {
				run.err = err
				close(run.done)
			}
		}()
		return run, nil
	}
	return run, d.launch(ctx, run, scope, spec, recorded, ticket, output)
}

// startSticky runs run in its sticky sandbox once the runs ahead of it there are done. The
// sandbox's size counts for as long as it runs, so the run holds no room of its own, but a used-up
// cumulative budget refuses it all the same.
func (d *Dispatcher) startSticky(ctx context.Context, run *Run, scope tenant.Scope, spec RunSpec, recorded recordedRun, output io.Writer) error {
	if d.Admission != nil {
		if err := d.Admission.Check(ctx, scope.OrgID, Demand{}); err != nil {
			_ = d.finish(context.WithoutCancel(ctx), run.ID, "failed", nil, err.Error())
			return fmt.Errorf("start sandbox run %s: %w", run.ID, err)
		}
	}
	// A run takes its place in line now, so runs get the sandbox in the order they started, and
	// waits for it at most as long as a run can last.
	place := d.Sticky.Join(*spec.Sandbox)
	waitCtx, stopWaiting := context.WithTimeout(context.WithoutCancel(ctx), d.RunLifetime())
	run.stopWaiting = stopWaiting
	go func() {
		defer stopWaiting()
		lease, err := d.Sticky.Acquire(waitCtx, scope.OrgID, place, func(event promptrun.EnvironmentEvent) {
			if output != nil {
				fmt.Fprintln(output, event.Message)
			}
			if event.Kind == "waiting" {
				d.setStatusMessage(context.WithoutCancel(ctx), run.ID, "waiting", event.Message)
			} else {
				d.environmentEvent(ctx, run.ID, event)
			}
		})
		if err != nil {
			status, message := "failed", "its sticky sandbox could not be used: "+err.Error()
			if errors.Is(err, context.Canceled) {
				status, message = "cancelled", "cancelled while it waited for its sticky sandbox"
			}
			_ = d.finish(context.WithoutCancel(ctx), run.ID, status, nil, message)
			run.err = fmt.Errorf("start sandbox run %s: %w", run.ID, err)
			close(run.done)
			return
		}
		recorded.sandbox = lease
		if err := d.launch(ctx, run, scope, spec, recorded, nil, output); err != nil {
			run.err = err
			close(run.done)
		}
	}()
	return nil
}

// RecordSwept records, on each run whose environment is among environments, that the sweep deleted
// what the run left behind. Environments of no run are skipped.
func (d *Dispatcher) RecordSwept(ctx context.Context, environments []string) {
	for _, environment := range environments {
		id, ok := RunOfJob(environment)
		if !ok {
			continue
		}
		data, _ := eventData(promptrun.EnvironmentEvent{Data: map[string]any{"environment": environment}})
		if err := d.DB.WithContext(ctx).Exec(`INSERT INTO sandbox_run_events (run_id, source, kind, message, data)
			SELECT id, 'gavel', 'swept', ?, ? FROM sandbox_runs WHERE id = ?`,
			"serve deleted the environment "+environment+" the run left behind", data, id).Error; err != nil {
			logger.Warnf("record that the sweep deleted environment %s of sandbox run %s: %v", environment, id, err)
		}
	}
}

// environmentEvent records what captain reported of run id's environment as an event with its
// details. captain reports the environment's deletion after the run's program ends, so the event
// is recorded whatever has become of the run, and of ctx.
func (d *Dispatcher) environmentEvent(ctx context.Context, id uuid.UUID, event promptrun.EnvironmentEvent) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	data, err := eventData(event)
	if err != nil {
		logger.Warnf("record event %s of sandbox run %s: %v", event.Kind, id, err)
		return
	}
	if err := d.DB.WithContext(ctx).Exec(`INSERT INTO sandbox_run_events (run_id, source, kind, message, data) VALUES (?, 'gavel', ?, ?, ?)`,
		id, event.Kind, event.Message, data).Error; err != nil {
		logger.Warnf("record event %s of sandbox run %s: %v", event.Kind, id, err)
	}
}

// admit admits run of org within the organization's budgets, recording why when it is refused.
// Without Admission or Templates every run is admitted, holding nothing.
func (d *Dispatcher) admit(ctx context.Context, run, org uuid.UUID, demand Demand) (*Ticket, error) {
	if d.Admission == nil || d.Templates == nil {
		return nil, nil
	}
	ticket, err := d.Admission.Enter(ctx, org, demand)
	if err != nil {
		_ = d.finish(context.WithoutCancel(ctx), run, "failed", nil, err.Error())
		return nil, fmt.Errorf("start sandbox run %s: %w", run, err)
	}
	return ticket, nil
}

// waitForRoom waits for ticket's run to have room, telling output what it waits for, and records
// why when it never gets it.
func (d *Dispatcher) waitForRoom(ctx context.Context, run uuid.UUID, ticket *Ticket, output io.Writer) error {
	err := ticket.Wait(ctx, func(report string) {
		if output != nil {
			fmt.Fprintln(output, report)
		}
	})
	switch {
	case errors.Is(err, context.Canceled):
		_ = d.finish(context.WithoutCancel(ctx), run, "cancelled", nil, "cancelled while it waited for room")
	case err != nil:
		_ = d.finish(context.WithoutCancel(ctx), run, "failed", nil, err.Error())
	}
	return err
}

// launch submits run's job, signing its token now, and follows it in the background, giving
// back its ticket's room when it ends.
func (d *Dispatcher) launch(ctx context.Context, run *Run, scope tenant.Scope, spec RunSpec, recorded recordedRun, ticket *Ticket, output io.Writer) error {
	// A queued job can get its ticket after admission closed.
	d.activeMu.Lock()
	if d.stopping {
		d.activeMu.Unlock()
		ticket.Release()
		recorded.sandbox.Release()
		return errors.Join(errShuttingDown, d.finish(context.WithoutCancel(ctx), run.ID, "cancelled", nil, errShuttingDown.Error()))
	}
	d.launching.Add(1)
	d.activeMu.Unlock()
	defer d.launching.Done()
	d.withCache(ctx, run.ID, scope.OrgID, spec, &recorded)
	token, err := d.runToken(run.ID, scope.OrgID)
	if err != nil {
		ticket.Release()
		recorded.sandbox.Release()
		_ = d.finish(context.WithoutCancel(ctx), run.ID, "failed", nil, err.Error())
		return fmt.Errorf("start sandbox run %s: %w", run.ID, err)
	}
	job := d.newJob(ctx, run.ID, scope, recorded, token)
	lease := recorded.sandbox
	// What the run held, its room or its sticky sandbox, goes back once it ends or fails to start.
	release := func() {
		ticket.Release()
		lease.Release()
	}
	if d.Sources != nil {
		source, err := d.jobSource(ctx, scope, spec)
		if err != nil {
			release()
			// The run is not tracked until it is submitted, so nothing can have stopped it yet.
			_ = d.finish(context.WithoutCancel(ctx), run.ID, "failed", nil, "could not find the commit to run: "+err.Error())
			return fmt.Errorf("start sandbox run %s: %w", run.ID, err)
		}
		job.Source = source
		job.Command = append(job.Command, "--source", ".")
	}
	handle, err := d.Executor.Submit(ctx, job)
	if err != nil {
		release()
		// The run is not tracked until it is submitted, so nothing can have stopped it yet.
		_ = d.finish(context.WithoutCancel(ctx), run.ID, "failed", nil, fmt.Sprintf("%s could not start the job: %v", d.Executor.Name(), err))
		return fmt.Errorf("start sandbox run %s: %w", run.ID, err)
	}
	d.followJob(ctx, run, scope, spec, recorded.keys, lease, handle, release, output, true)
	return nil
}

// newJob is the job of run id: the runner's command, with the run's token, its credentials and its
// sticky sandbox's environment, and the ledger that answers each of its calls once.
func (d *Dispatcher) newJob(ctx context.Context, id uuid.UUID, scope tenant.Scope, recorded recordedRun, token string) Job {
	job := Job{
		RunID:       id,
		Scope:       scope,
		Image:       d.Image,
		Command:     []string{"gavel", "runner", "exec", "--run", id.String()},
		Env:         map[string]string{"GAVEL_SERVER": d.Server, "GAVEL_RUN_ID": id.String(), "GAVEL_DB": "off", "CI": "1"},
		SecretEnv:   map[string]string{"GAVEL_RUN_TOKEN": token},
		Credentials: recorded.credentials,
		Limits:      d.Limits.withDefaults(),
		Template:    recorded.template.Name,
		OnEnvironmentEvent: func(event promptrun.EnvironmentEvent) {
			d.environmentEvent(ctx, id, event)
		},
		BeforeEnvironment: recorded.beforeEnvironment,
		calls:             answeredCalls{db: d.DB, run: id},
	}
	maps.Copy(job.Env, recorded.env)
	if lease := recorded.sandbox; lease != nil {
		job.Environment, job.Template = lease.Sandbox.Environment, lease.Sandbox.Template
	}
	for key, value := range d.SecretEnv {
		if key != "GAVEL_RUN_TOKEN" {
			job.SecretEnv[key] = value
		}
	}
	return job
}

// followJob follows run's job, handle, to its end, recording how it ended, and gives back through
// release what the run held. A job just submitted is recorded as submitted first; one taken over
// already was.
func (d *Dispatcher) followJob(ctx context.Context, run *Run, scope tenant.Scope, spec RunSpec, keys []modelkeys.Summary, lease *StickyLease, handle Handle, release func(), output io.Writer, submitted bool) {
	run.mu.Lock()
	run.handle = handle
	cancelled := run.cancelled
	run.mu.Unlock()
	d.track(run.ID, scope.OrgID, spec.Kind == "agent", spec.Models, keys, func(reason error) {
		d.setStatusMessage(context.WithoutCancel(ctx), run.ID, "stopping", "stopped: "+reason.Error())
		if err := handle.Cancel(context.WithoutCancel(ctx)); err != nil {
			logger.Warnf("stop sandbox run %s: %v", run.ID, err)
		}
	})
	// Its sticky sandbox stops it when the sandbox is deleted, or its worker is shutting down.
	lease.OnStop(func(reason error) { d.stop(run.ID, reason) })
	// A sticky sandbox's job is not let go: which run holds the sandbox only this serve knows, so
	// no serve could take it over.
	if detachable, ok := handle.(Detachable); ok && lease == nil {
		d.letGoBy(run.ID, detachable.Detach)
	}
	logKey := runLogKey(run.ID)
	provisioned, waits := handle.(Provisioned)
	if submitted {
		d.submitted(ctx, run.ID, handle.Ref(), logKey, waits)
	}
	if waits {
		// The watcher stops once the job ends, and at the run's lifetime whatever happens.
		watchCtx, stopWatching := context.WithTimeout(context.WithoutCancel(ctx), d.RunLifetime())
		environment := JobName(run.ID)
		if lease != nil {
			environment = lease.Sandbox.Environment
		}
		go d.watchActor(watchCtx, run.ID, environment, provisioned.Started())
		go func() {
			defer stopWatching()
			select {
			case <-provisioned.Started():
				d.started(context.WithoutCancel(ctx), run.ID)
			case <-run.done:
				return
			}
			<-run.done
		}()
	}

	if cancelled {
		if err := handle.Cancel(context.WithoutCancel(ctx)); err != nil {
			logger.Warnf("cancel sandbox run %s: %v", run.ID, err)
		}
	}

	follow := func(taskCtx commonscontext.Context, task *clickytask.Task) (Result, error) {
		defer release()
		return d.follow(context.WithoutCancel(ctx), run.ID, scope.OrgID, handle, logKey, output, task)
	}
	go func() {
		defer close(run.done)
		// A job ends once: following it again would wait on the ended job, finding its run already
		// untracked and losing why the dispatcher stopped it. Clicky's default policy retries any
		// error whose text holds a pattern such as "429", which a run's ID can.
		typed := clickytask.StartTask(fmt.Sprintf("Sandbox %s run %s", spec.Kind, run.ID.String()[:8]), follow,
			clickytask.WithRetryConfig(clickytask.RetryConfig{Retryable: func(error) bool { return false }}))
		run.result, run.err = typed.GetResult()
	}()
}

// jobSource is where on serve the commit spec runs is.
func (d *Dispatcher) jobSource(ctx context.Context, scope tenant.Scope, spec RunSpec) (*JobSource, error) {
	repo, err := LoadRepo(ctx, d.DB, scope.OrgID, spec.RepoID)
	if err != nil {
		return nil, err
	}
	dir, err := d.Sources.GitDir(ctx, repo)
	if err != nil {
		return nil, err
	}
	commit := spec.SHA
	if commit == "" {
		commit = spec.Ref
	}
	return &JobSource{GitDir: dir, Commit: commit}, nil
}

// recordedRun is what a run is given when it is recorded: its organization's credentials, the
// variables its environment reads them with, and the template its environment is created from,
// which is empty without org templates.
type recordedRun struct {
	credentials []substrate.Credential
	env         map[string]string
	template    OrgTemplate
	// keys are the model keys an agent run started with, whose used-up budgets stop it; none for
	// another run, as the organization's model budgets don't hold it back.
	keys []modelkeys.Summary
	// sandbox is the run's turn in its sticky sandbox, once it has it.
	sandbox *StickyLease
	// beforeEnvironment registers the run's actor with gavel-proxy; nil for a run without the cache.
	beforeEnvironment func(ctx context.Context, actorUID string) error
}

// withGitHubCredential gives recorded, run id of spec in org, its way to GitHub when spec's
// repository is linked from GitHub: through telltale when Telltale is set, or else, when
// CredentialURI is set, the GitHub credential, so the run fetches private dependencies with a
// read-only token of the repository's installation. Through telltale, GitHub's hosts never see
// the environment's own connections, so the gateway would have nothing to inject into.
func (d *Dispatcher) withGitHubCredential(ctx context.Context, id, org uuid.UUID, spec RunSpec, recorded *recordedRun) error {
	if (d.CredentialURI == nil && d.Telltale == nil) || spec.RepoID == uuid.Nil {
		return nil
	}
	repo, err := LoadRepo(ctx, d.DB, org, spec.RepoID)
	if err != nil {
		return err
	}
	if repo.Source != "github" || repo.InstallationID == 0 {
		return nil
	}
	if d.Telltale != nil {
		// The token's sub is what telltale's policies grant by, so it must be a name GitHub gave
		// the installation. A git connection's listing also writes the row's name, and can name
		// any repository, so a row a connection brings gets no token.
		if repo.ConnectionID != nil {
			return nil
		}
		now := time.Now()
		recorded.env, err = d.Telltale.Env(repo.Name, recorded.credentials, now, now.Add(d.telltaleLifetime()))
		return err
	}
	if d.CredentialURI == nil {
		return nil
	}
	owner, _, _ := strings.Cut(repo.Name, "/")
	recorded.credentials = append(recorded.credentials, GitHubCredential(d.CredentialURI(id, GitHubCredentialProvider)))
	recorded.env = GitHubCredentialEnv(owner)
	return nil
}

// record files run id as queued, with its organization's credentials and template.
func (d *Dispatcher) record(ctx context.Context, id uuid.UUID, scope tenant.Scope, spec RunSpec) (recordedRun, error) {
	if !contains(runKinds, spec.Kind) {
		return recordedRun{}, fmt.Errorf("sandbox run kind %q is not one of %s", spec.Kind, strings.Join(runKinds, ", "))
	}
	if spec.Sandbox != nil {
		return recordedRun{}, d.recordSticky(ctx, id, scope, spec)
	}
	credentials, keys, err := d.credentials(ctx, scope.OrgID, scope.UserID, id, spec)
	if err != nil {
		return recordedRun{}, err
	}
	recorded := recordedRun{credentials: credentials}
	if spec.Kind == "agent" {
		recorded.keys = keys
	}
	if err := d.withGitHubCredential(ctx, id, scope.OrgID, spec, &recorded); err != nil {
		return recordedRun{}, fmt.Errorf("start sandbox run %s: %w", id, err)
	}
	if len(keys) > 0 && keys[0].Provider == "openrouter" {
		if recorded.env == nil {
			recorded.env = make(map[string]string)
		}
		recorded.env["ANTHROPIC_BASE_URL"] = "https://openrouter.ai/api"
		recorded.env["ANTHROPIC_API_KEY"] = ""
	}
	var cpu, memory *int64
	if d.Templates != nil {
		if recorded.template, err = d.Templates.Resolve(ctx, scope.OrgID); err != nil {
			return recordedRun{}, fmt.Errorf("start sandbox run %s: %w", id, err)
		}
		cpu, memory = &recorded.template.Size.CPUMillicores, &recorded.template.Size.MemoryBytes
	}
	encoded, err := json.Marshal(spec)
	if err != nil {
		return recordedRun{}, fmt.Errorf("encode the run spec: %w", err)
	}
	var repo *uuid.UUID
	if spec.RepoID != uuid.Nil {
		repo = &spec.RepoID
	}
	// The run and the keys it starts with are recorded together, so its credential fetch finds them.
	if err := d.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(withEvent(`INSERT INTO sandbox_runs (id, org_id, user_id, repo_id, kind, ref, sha, todo_id, status, backend, spec, template, cpu_millicores, memory_bytes)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'queued', ?, ?, ?, ?, ?)`),
			id, scope.OrgID, scope.UserID, repo, spec.Kind, spec.Ref, spec.SHA, spec.TodoID, d.Executor.Name(), string(encoded),
			recorded.template.Name, cpu, memory, "queued", "created").Error; err != nil {
			return fmt.Errorf("record sandbox run: %w", err)
		}
		return modelkeys.Store{DB: tx}.Pin(ctx, id, keys)
	}); err != nil {
		return recordedRun{}, err
	}
	return recorded, nil
}

// ErrStickyRun refuses a run a sticky sandbox can't take.
var ErrStickyRun = errors.New("sticky sandboxes run test and lint runs on substrate")

// recordSticky files run id, in the sticky sandbox spec names, as queued. It records no size of
// its own, as its sandbox's counts, and no credentials: its sandbox's egress injects none.
func (d *Dispatcher) recordSticky(ctx context.Context, id uuid.UUID, scope tenant.Scope, spec RunSpec) error {
	if d.Sticky == nil {
		return fmt.Errorf("%w: start gavel serve with --sandbox substrate", ErrStickyRun)
	}
	if spec.Kind != "test" && spec.Kind != "lint" {
		return fmt.Errorf("%w, not a %s run", ErrStickyRun, spec.Kind)
	}
	sandbox, err := d.Sticky.Get(ctx, scope.OrgID, *spec.Sandbox)
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(spec)
	if err != nil {
		return fmt.Errorf("encode the run spec: %w", err)
	}
	if err := d.DB.WithContext(ctx).Exec(withEvent(`INSERT INTO sandbox_runs (id, org_id, user_id, repo_id, kind, ref, sha, status, backend, spec, template, sticky_sandbox_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, 'queued', ?, ?, ?, ?)`),
		id, scope.OrgID, scope.UserID, spec.RepoID, spec.Kind, spec.Ref, spec.SHA, d.Executor.Name(), string(encoded), sandbox.Template, sandbox.ID,
		"queued", "created to run in sticky sandbox "+sandbox.Name).Error; err != nil {
		return fmt.Errorf("record sandbox run: %w", err)
	}
	return nil
}

// runToken is the token run in org calls the run API with, good for the run's lifetime.
func (d *Dispatcher) runToken(run, org uuid.UUID) (string, error) {
	return SignRunToken(RunTokenOptions{Key: d.TokenKey, Run: run, Org: org, Expires: time.Now().Add(d.RunLifetime()), Scope: RunScope})
}

// RecordedRun is a run recorded here that executes elsewhere than in a job of the dispatcher's
// executor, as an agent run does through captain's substrate sandbox.
type RecordedRun struct {
	ID   uuid.UUID
	Spec RunSpec
	// Token is the run's token, which its program in the environment calls the run API with.
	Token string
	// Credentials are its organization's model keys, and its repository's GitHub token, which
	// substrate's egress gateway injects.
	Credentials []substrate.Credential
	// Env are the variables its environment's processes read those credentials with.
	Env map[string]string
	// Template is the substrate template its environment is created from, its organization's;
	// empty is the backend's own.
	Template string
	// Keys are the model keys an agent run started with, whose session limits hold it.
	Keys []modelkeys.Summary
	// BeforeEnvironment, when set, must be called with the UID of the run's actor before it first
	// resumes: it registers the actor with gavel-proxy, which serves its cache volume.
	BeforeEnvironment func(ctx context.Context, actorUID string) error
	// Attachment is where a run taken over lives, as its sandbox reported it, and Relayed how many of
	// its messages the serve before handled; both empty for a run this serve starts.
	Attachment json.RawMessage
	Relayed    int
	// Log takes the run's output, which is stored as its log and shown on its task.
	Log     io.Writer
	ctx     context.Context
	started func()
	finish  func(err error)
	report  func(promptrun.EnvironmentEvent)
	relayed *relayedMessages
	calls   answeredCalls
}

// Relaying records that serve handles the run's message n, as captain's Input.OnRelaying is told.
func (r *RecordedRun) Relaying(n int, _ bool) { r.relayed.handled(n) }

// EnvironmentEvent records what captain reported of the run's environment as an event of the run,
// even once the run has finished, as its environment's deletion comes after.
func (r *RecordedRun) EnvironmentEvent(event promptrun.EnvironmentEvent) { r.report(event) }

// Context ends when the dispatcher stops the run, with why as its cause; the run executes within it.
func (r *RecordedRun) Context() context.Context { return r.ctx }

// Started records the run as running once it runs in its environment, which until then is being
// created and started; WatchStart tells when.
func (r *RecordedRun) Started() { r.started() }

// Finish stores the run's log and records how it ended: succeeded when err is nil, otherwise
// failed with err as why.
func (r *RecordedRun) Finish(err error) { r.finish(err) }

// RecordRun files run id as provisioning, until Started, for a run that executes elsewhere: it signs the run's token,
// gives it its organization's credentials, and stores what is written to its Log as its log. A
// run its organization's budgets have no room for is refused; one that must wait for room waits
// here, saying why in its log.
func (d *Dispatcher) RecordRun(ctx context.Context, id uuid.UUID, scope tenant.Scope, spec RunSpec) (*RecordedRun, error) {
	recorded, err := d.record(ctx, id, scope, spec)
	if err != nil {
		return nil, err
	}
	ticket, err := d.admit(ctx, id, scope.OrgID, Demand{Size: recorded.template.Size, ModelCalls: spec.Kind == "agent", Models: spec.Models})
	if err != nil {
		return nil, err
	}
	logKey := runLogKey(id)
	writer, stored := d.storeRunLog(ctx, id, scope.OrgID, spec.Kind, logKey)
	if queued, reason := ticket.Queued(); queued {
		d.setStatusMessage(context.WithoutCancel(ctx), id, "waiting", reason)
		if err := d.waitForRoom(ctx, id, ticket, writer); err != nil {
			_ = writer.Close()
			<-stored
			return nil, fmt.Errorf("start sandbox run %s: %w", id, err)
		}
	}
	d.withCache(ctx, id, scope.OrgID, spec, &recorded)
	token, err := d.runToken(id, scope.OrgID)
	if err != nil {
		ticket.Release()
		_ = writer.Close()
		<-stored
		_ = d.finish(context.WithoutCancel(ctx), id, "failed", nil, err.Error())
		return nil, err
	}
	d.submitted(ctx, id, JobName(id), logKey, true)
	return d.following(ctx, id, scope.OrgID, spec, recorded, ticket, token, writer, stored), nil
}

// ResumeRun takes up agent run id of scope's organization, which a serve before this one started
// and detached from, for this serve to follow on where it runs: the run holds its room in its
// organization's budgets again, its model calls count again, and its log is stored afresh, as the
// run relays it again from its start. The returned run carries where the run lives and how many of
// its messages the serve before handled.
func (d *Dispatcher) ResumeRun(ctx context.Context, id uuid.UUID, scope tenant.Scope) (*RecordedRun, error) {
	record, err := LoadRun(ctx, d.DB, id)
	if err != nil {
		return nil, fmt.Errorf("take over sandbox run %s: %w", id, err)
	}
	switch {
	case record.Org != scope.OrgID:
		return nil, fmt.Errorf("take over sandbox run %s: it is another organization's", id)
	case record.Status != "provisioning" && record.Status != "running":
		return nil, fmt.Errorf("take over sandbox run %s: it is %s, so it no longer runs", id, record.Status)
	case record.Spec.Kind != "agent":
		return nil, fmt.Errorf("take over sandbox run %s: it is a %s run, and only agent runs run on without serve", id, record.Spec.Kind)
	}
	var row struct {
		RelayedMessages            int
		CPUMillicores, MemoryBytes *int64
		Attachment                 *string
	}
	if err := d.DB.WithContext(ctx).Raw(`SELECT relayed_messages, cpu_millicores, memory_bytes,
		(SELECT data::text FROM sandbox_run_events WHERE run_id = r.id AND kind = 'attached' ORDER BY id DESC LIMIT 1) AS attachment
		FROM sandbox_runs r WHERE id = ?`, id).Scan(&row).Error; err != nil {
		return nil, fmt.Errorf("take over sandbox run %s: %w", id, err)
	}
	if row.Attachment == nil {
		return nil, fmt.Errorf("take over sandbox run %s: it never reported where it runs", id)
	}
	keys, err := d.resumeKeys(ctx, record)
	if err != nil {
		return nil, fmt.Errorf("take over sandbox run %s: %w", id, err)
	}
	var size substrate.Size
	if row.CPUMillicores != nil && row.MemoryBytes != nil {
		size = substrate.Size{CPUMillicores: *row.CPUMillicores, MemoryBytes: *row.MemoryBytes}
	}
	ticket := d.Admission.Hold(scope.OrgID, Demand{Size: size, ModelCalls: true, Models: record.Spec.Models})
	logKey := runLogKey(id)
	writer, stored := d.storeRunLog(ctx, id, scope.OrgID, record.Spec.Kind, logKey)
	token, err := d.runToken(id, scope.OrgID)
	if err != nil {
		ticket.Release()
		_ = writer.Close()
		<-stored
		return nil, fmt.Errorf("take over sandbox run %s: %w", id, err)
	}
	run := d.following(ctx, id, scope.OrgID, record.Spec, recordedRun{keys: keys}, ticket, token, writer, stored)
	run.Attachment, run.Relayed = json.RawMessage(*row.Attachment), row.RelayedMessages
	return run, nil
}

// Adopted records that this serve takes over run id, which a serve before it left running, so no
// later pass takes it over again while this serve follows it.
func (d *Dispatcher) Adopted(ctx context.Context, id uuid.UUID) error {
	if err := d.DB.WithContext(ctx).Exec(`INSERT INTO sandbox_run_events (run_id, source, kind, message) VALUES (?, 'gavel', 'adopted', ?)`,
		id, "taken over by serve on "+captaindb.LocalHostID()).Error; err != nil {
		return fmt.Errorf("record that serve takes over sandbox run %s: %w", id, err)
	}
	return nil
}

// runLogKey is where run id's log is stored in its organization's blob store.
func runLogKey(id uuid.UUID) string { return "runs/" + id.String() + "/log.txt" }

// storeRunLog stores what is written to the returned writer as run id's log under logKey, until
// the writer is closed; stored closes once the log is stored.
func (d *Dispatcher) storeRunLog(ctx context.Context, id, org uuid.UUID, kind, logKey string) (writer *io.PipeWriter, stored <-chan struct{}) {
	reader, writer := io.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		typed := clickytask.StartTask(fmt.Sprintf("Sandbox %s run %s", kind, id.String()[:8]), func(_ commonscontext.Context, task *clickytask.Task) (Result, error) {
			d.storeLog(context.WithoutCancel(ctx), id, org, logKey, reader, task, nil)
			return Result{}, nil
		})
		_, _ = typed.GetResult()
	}()
	return writer, done
}

// following is run id of org as serve follows it in its environment: stopped when its budgets are
// used up, its actor watched until its lifetime, and settled by Finish.
func (d *Dispatcher) following(ctx context.Context, id, org uuid.UUID, spec RunSpec, recorded recordedRun, ticket *Ticket, token string, writer *io.PipeWriter, stored <-chan struct{}) *RecordedRun {
	runCtx, stop := context.WithCancelCause(ctx)
	// The watcher stops once the run ends or is stopped, and at its lifetime whatever happens.
	watchCtx, stopWatching := context.WithTimeout(runCtx, d.RunLifetime())
	running := make(chan struct{})
	go d.watchActor(watchCtx, id, JobName(id), running)
	d.track(id, org, spec.Kind == "agent", spec.Models, recorded.keys, func(reason error) {
		d.setStatusMessage(context.WithoutCancel(ctx), id, "stopping", "stopped: "+reason.Error())
		stop(reason)
	})
	var startOnce sync.Once
	relayed := &relayedMessages{db: d.DB, run: id, every: relayedFlushInterval}
	return &RecordedRun{ID: id, Spec: spec, Token: token, relayed: relayed, calls: answeredCalls{db: d.DB, run: id}, Credentials: recorded.credentials, Env: recorded.env, Template: recorded.template.Name, Keys: recorded.keys, Log: writer, ctx: runCtx,
		BeforeEnvironment: recorded.beforeEnvironment,
		report:            func(event promptrun.EnvironmentEvent) { d.environmentEvent(ctx, id, event) },
		started: func() {
			startOnce.Do(func() {
				close(running)
				d.started(context.WithoutCancel(ctx), id)
			})
		},
		finish: func(err error) {
			stopWatching()
			_ = writer.Close()
			<-stored
			ticket.Release()
			defer stop(nil)
			if errors.Is(err, promptrun.ErrDetached) {
				// The run runs on in its environment, for the serve after this one to take over:
				// this serve only stops counting it, and says how far it relayed it.
				_ = d.untrack(id)
				relayed.flush(context.WithoutCancel(ctx))
				return
			}
			status, message := "succeeded", ""
			if err != nil {
				status, message = "failed", err.Error()
				if errors.Is(err, context.Canceled) {
					status = "cancelled"
				}
			}
			// A stop has already recorded its reason on the run and cancelled the run's context with it.
			_ = d.finish(context.WithoutCancel(ctx), id, status, nil, message)
		}}
}

// follow stores the job's log, waits for it and records how it ended.
func (d *Dispatcher) follow(ctx context.Context, id, org uuid.UUID, handle Handle, logKey string, output io.Writer, task *clickytask.Task) (Result, error) {
	logs, err := handle.Logs(ctx)
	if err != nil {
		logger.Warnf("follow sandbox run %s: %v", id, err)
	} else {
		d.storeLog(ctx, id, org, logKey, logs, task, output)
		_ = logs.Close()
	}
	result, err := handle.Wait(ctx)
	if errors.Is(err, promptrun.ErrDetached) {
		// The job runs on in its environment, for the serve after this one to take over: this serve
		// only stops following it.
		_ = d.untrack(id)
		return Result{}, fmt.Errorf("sandbox run %s: %w", id, err)
	}
	// A start the job signalled is recorded before how it ended, which would otherwise race it.
	if provisioned, ok := handle.(Provisioned); ok {
		select {
		case <-provisioned.Started():
			d.started(ctx, id)
		default:
		}
	}
	if err != nil {
		if stopped := d.finish(ctx, id, "failed", nil, err.Error()); stopped != nil {
			return Result{}, fmt.Errorf("sandbox run %s stopped: %w", id, stopped)
		}
		return Result{}, fmt.Errorf("sandbox run %s: %w", id, err)
	}
	status := "succeeded"
	if result.ExitCode != 0 {
		status = "failed"
	}
	if stopped := d.finish(ctx, id, status, &result.ExitCode, ""); stopped != nil {
		return result, fmt.Errorf("sandbox run %s stopped: %w", id, stopped)
	}
	return result, nil
}

// storeLog stores logs as run id's log under logKey in org's blob store, writing each line to task
// and everything to output, when there is one, as it goes. It reads logs to the end, even when the
// store can't take them, so their writer never blocks.
func (d *Dispatcher) storeLog(ctx context.Context, id, org uuid.UUID, logKey string, logs io.Reader, task *clickytask.Task, output io.Writer) {
	writers := []io.Writer{taskLog{task}}
	if output != nil {
		writers = append(writers, output)
	}
	store := d.Logs(org)
	if store == nil {
		logger.Warnf("sandbox run %s: no blob store for its log", id)
		_, _ = io.Copy(io.MultiWriter(writers...), logs)
		return
	}
	if err := store.Write(ctx, logKey, io.TeeReader(logs, io.MultiWriter(writers...))); err != nil {
		logger.Warnf("store the log of sandbox run %s: %v", id, err)
		_, _ = io.Copy(io.Discard, logs)
	}
}

// withEvent makes statement, an UPDATE or INSERT of sandbox_runs, also record a gavel event for
// each run it touches, of kind with message, the two arguments after statement's own. A statement
// that touches no run records none.
func withEvent(statement string) string {
	return `WITH run AS (` + statement + ` RETURNING id)
		INSERT INTO sandbox_run_events (run_id, source, kind, message) SELECT id, 'gavel', ?, ? FROM run`
}

// submitted records run id's job as submitted as ref, its log kept under logKey: provisioning
// while it waits for its environment, running otherwise.
func (d *Dispatcher) submitted(ctx context.Context, id uuid.UUID, ref, logKey string, waits bool) {
	status, message := "running", fmt.Sprintf("submitted to %s as %s", d.Executor.Name(), ref)
	if waits {
		status, message = "provisioning", fmt.Sprintf("creating sandbox %s on %s and waiting for it to start", ref, d.Executor.Name())
	}
	if err := d.DB.WithContext(ctx).Exec(withEvent(`UPDATE sandbox_runs SET status = ?, status_message = '', backend_ref = ?, log_key = ?, started_at = now() WHERE id = ?`),
		status, ref, logKey, id, status, message).Error; err != nil {
		logger.Warnf("record sandbox run %s as %s: %v", id, status, err)
	}
}

// started records provisioning run id as running: its sandbox started and its job runs there.
func (d *Dispatcher) started(ctx context.Context, id uuid.UUID) {
	if err := d.DB.WithContext(ctx).Exec(withEvent(`UPDATE sandbox_runs SET status = 'running' WHERE id = ? AND status = 'provisioning'`),
		id, "running", "the sandbox started and the job is running in it").Error; err != nil {
		logger.Warnf("record sandbox run %s as running: %v", id, err)
	}
}

// finish records how run id ended, and why when message says, as cancelled when the dispatcher
// stopped it, and returns why it was stopped: nil when it wasn't. A stopped run keeps the reason
// its stop recorded.
func (d *Dispatcher) finish(ctx context.Context, id uuid.UUID, status string, exitCode *int, message string) (stopped error) {
	stopped = d.untrack(id)
	event := message
	if stopped != nil {
		status, message, event = "cancelled", "", "stopped: "+stopped.Error()
	}
	if event == "" && exitCode != nil {
		event = fmt.Sprintf("the job exited with code %d", *exitCode)
	}
	if event == "" {
		event = "the run " + status
	}
	if err := d.DB.WithContext(ctx).Exec(withEvent(`UPDATE sandbox_runs SET status = ?, status_message = CASE WHEN ?::text = '' THEN status_message ELSE ?::text END,
		exit_code = ?, finished_at = now() WHERE id = ?`),
		status, message, message, exitCode, id, status, event).Error; err != nil {
		logger.Warnf("record sandbox run %s as %s: %v", id, status, err)
	}
	return stopped
}

// setStatusMessage records why run id is as it is, such as why it waits, as an event of kind.
func (d *Dispatcher) setStatusMessage(ctx context.Context, id uuid.UUID, kind, message string) {
	if err := d.DB.WithContext(ctx).Exec(withEvent(`UPDATE sandbox_runs SET status_message = ? WHERE id = ?`), message, id, kind, message).Error; err != nil {
		logger.Warnf("record why sandbox run %s is %s: %v", id, kind, err)
	}
}

// FailQueuedRuns fails the runs left waiting for room when serve stopped: their callers are gone
// with it. It returns how many it failed.
func (d *Dispatcher) FailQueuedRuns(ctx context.Context) (int64, error) {
	const message = "serve restarted while the run waited for room"
	result := d.DB.WithContext(ctx).Exec(withEvent(`UPDATE sandbox_runs SET status = 'failed', status_message = ?, finished_at = now()
		WHERE status = 'queued'`), message, "failed", message)
	if result.Error != nil {
		return 0, fmt.Errorf("fail the sandbox runs left queued: %w", result.Error)
	}
	return result.RowsAffected, nil
}

// FailExpiredRuns fails the runs still recorded as provisioning or running past RunLifetime. No run lives that
// long: its token has expired and the sweeper deletes its environment, so serve lost track of it,
// by restarting while it ran or by its follow never returning. It returns how many it failed.
func (d *Dispatcher) FailExpiredRuns(ctx context.Context) (int64, error) {
	lifetime := d.RunLifetime().Seconds()
	const message = "serve lost track of the run: it did not end within its lifetime"
	result := d.DB.WithContext(ctx).Exec(withEvent(`UPDATE sandbox_runs SET status = 'failed', status_message = ?,
		finished_at = started_at + ? * interval '1 second'
		WHERE status IN ('provisioning', 'running') AND started_at < now() - ? * interval '1 second'`), message, lifetime, lifetime, "failed", message)
	if result.Error != nil {
		return 0, fmt.Errorf("fail the sandbox runs past their lifetime: %w", result.Error)
	}
	return result.RowsAffected, nil
}

// RunRecord is what the run API needs of a run: its organization, the user it runs for (nil
// for a system run) and its spec.
type RunRecord struct {
	ID   uuid.UUID
	Org  uuid.UUID
	User *uuid.UUID
	// Status is queued, provisioning, running, succeeded, failed or cancelled.
	Status    string
	CreatedAt time.Time
	Spec      RunSpec
}

// LoadRun reads run id's organization, status and spec.
func LoadRun(ctx context.Context, db *gorm.DB, id uuid.UUID) (RunRecord, error) {
	var row struct {
		OrgID     uuid.UUID
		UserID    *uuid.UUID
		Status    string
		CreatedAt time.Time
		Spec      string
	}
	result := db.WithContext(ctx).Raw(`SELECT org_id, user_id, status, created_at, spec::text AS spec FROM sandbox_runs WHERE id = ?`, id).Scan(&row)
	if result.Error != nil {
		return RunRecord{}, fmt.Errorf("read sandbox run %s: %w", id, result.Error)
	}
	if result.RowsAffected == 0 {
		return RunRecord{}, fmt.Errorf("%w: sandbox run %s", ErrRunNotFound, id)
	}
	var spec RunSpec
	if err := json.Unmarshal([]byte(row.Spec), &spec); err != nil {
		return RunRecord{}, fmt.Errorf("decode the spec of sandbox run %s: %w", id, err)
	}
	return RunRecord{ID: id, Org: row.OrgID, User: row.UserID, Status: row.Status, CreatedAt: row.CreatedAt, Spec: spec}, nil
}

// ErrRunNotFound reports a run ID with no sandbox_runs record.
var ErrRunNotFound = errors.New("sandbox run not found")

// taskLog writes each line it receives to a clicky task's log.
type taskLog struct{ task *clickytask.Task }

func (l taskLog) Write(p []byte) (int, error) {
	if l.task != nil {
		for _, line := range strings.Split(strings.TrimRight(string(p), "\n"), "\n") {
			l.task.Infof("%s", line)
		}
	}
	return len(p), nil
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
