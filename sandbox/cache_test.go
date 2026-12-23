// Tests that a run gets its organization's shared caches: from which template, with which grant,
// and that it goes without them, saying why, when gavel-proxy can't serve them.
package sandbox

import (
	"context"
	"errors"
	"io"
	"maps"
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/internal/proxygrant"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// memoryCacheProxy keeps what gavel-proxy is sent, and refuses organizations with syncErr and
// actors with registerErr.
type memoryCacheProxy struct {
	syncErr     error
	registerErr error
	synced      []uuid.UUID
	registered  []proxygrant.WorkspaceGrant
}

func (p *memoryCacheProxy) Sync(_ context.Context, org uuid.UUID) error {
	p.synced = append(p.synced, org)
	return p.syncErr
}

func (p *memoryCacheProxy) RegisterActor(_ context.Context, grant proxygrant.WorkspaceGrant) error {
	p.registered = append(p.registered, grant)
	return p.registerErr
}

// cachedDispatcher is a dispatcher whose runs' caches proxy serves, with a repository of org named
// name whose default branch is main.
func cachedDispatcher(t *testing.T, proxy *memoryCacheProxy, name string) (dispatcher *Dispatcher, executor *memoryExecutor, org, repo uuid.UUID) {
	t.Helper()
	executor = &memoryExecutor{}
	dispatcher, db, _, org := newDispatcher(t, executor)
	dispatcher.Templates, _ = orgTemplatesOn(t, db, substrate.Size{})
	dispatcher.Cache = proxy
	var row struct{ ID uuid.UUID }
	require.NoError(t, db.Raw(`INSERT INTO repos (org_id, name, source, github_repo_id, default_branch) VALUES (?, ?, 'github', 1, 'main') RETURNING id`, org, name).Scan(&row).Error)
	return dispatcher, executor, org, row.ID
}

// cacheEvents are the messages of run id's cache events.
func cacheEvents(t *testing.T, db *gorm.DB, id uuid.UUID) []string {
	t.Helper()
	var messages []string
	require.NoError(t, db.Raw(`SELECT message FROM sandbox_run_events WHERE run_id = ? AND kind = 'cache' ORDER BY at, id`, id).Scan(&messages).Error)
	return messages
}

func TestAJobGetsItsOrganizationsCaches(t *testing.T) {
	proxy := &memoryCacheProxy{}
	dispatcher, executor, org, repo := cachedDispatcher(t, proxy, "Acme/App")
	run, err := dispatcher.Start(t.Context(), tenant.Scope{OrgID: org}, RunSpec{Kind: "test", RepoID: repo, Ref: "refs/heads/main", SHA: "abc123"}, nil)
	require.NoError(t, err)
	_, err = run.Wait(t.Context())
	require.NoError(t, err)

	cached, err := dispatcher.Templates.ResolveWithCache(t.Context(), org)
	require.NoError(t, err)
	require.Len(t, executor.submitted, 1)
	job := executor.submitted[0]
	assert.Equal(t, cached.Name, job.Template)
	assert.Equal(t, cached.Name, readRun(t, dispatcher.DB, run.ID).Template, "the run records the template it ran from")
	assert.Equal(t, "/cache/go-mod", job.Env["GOMODCACHE"])
	assert.Equal(t, "/cache/go-build", job.Env["GOCACHE"])
	assert.Equal(t, "/cache/golangci-lint", job.Env["GOLANGCI_LINT_CACHE"])
	assert.Equal(t, "/cache/pnpm", job.Env["npm_config_store_dir"])
	assert.Equal(t, "1", job.Env["CI"], "the job keeps its own settings")
	assert.Equal(t, []uuid.UUID{org}, proxy.synced)
	assert.Equal(t, []string{"mounting the organization's caches at /cache"}, cacheEvents(t, dispatcher.DB, run.ID))

	assert.Empty(t, proxy.registered, "the actor is registered once it exists")
	actor := uuid.NewString()
	require.NoError(t, job.BeforeEnvironment(t.Context(), actor))
	require.Len(t, proxy.registered, 1)
	grant := proxy.registered[0]
	token, err := VerifyRunToken(VerifyRunTokenOptions{Key: dispatcher.TokenKey, Token: grant.RunToken, Now: time.Now()})
	require.NoError(t, err)
	assert.Equal(t, RunToken{Run: run.ID, Org: org, Scope: SourceScope}, token, "gavel-proxy can only download the run's source")
	grant.RunToken = ""
	assert.Equal(t, proxygrant.WorkspaceGrant{
		Org: org.String(), Repo: "acme/app", Run: run.ID.String(), Profile: proxygrant.ProfileCache,
		Publish: []string{"go-mod", "go-build", "pnpm", "golangci-lint"}, Actor: &proxygrant.WorkspaceActor{UID: actor},
	}, grant)
}

func TestARunExecutingElsewhereGetsItsOrganizationsCaches(t *testing.T) {
	proxy := &memoryCacheProxy{}
	dispatcher, _, org, repo := cachedDispatcher(t, proxy, "acme/app")
	run, err := dispatcher.RecordRun(t.Context(), uuid.New(), tenant.Scope{OrgID: org}, RunSpec{Kind: "agent", RepoID: repo, Ref: "main"})
	require.NoError(t, err)
	defer run.Finish(nil)

	cached, err := dispatcher.Templates.ResolveWithCache(t.Context(), org)
	require.NoError(t, err)
	assert.Equal(t, cached.Name, run.Template)
	assert.Equal(t, "/cache/go-build", run.Env["GOCACHE"])
	require.NoError(t, run.BeforeEnvironment(t.Context(), uuid.NewString()))
	require.Len(t, proxy.registered, 1)
	assert.Empty(t, proxy.registered[0].Publish, "an agent run never adds to the shared caches")
}

func TestARunOfAnotherBranchAddsNothingToTheCaches(t *testing.T) {
	proxy := &memoryCacheProxy{}
	dispatcher, executor, org, repo := cachedDispatcher(t, proxy, "acme/app")
	run, err := dispatcher.Start(t.Context(), tenant.Scope{OrgID: org}, RunSpec{Kind: "test", RepoID: repo, Ref: "refs/heads/feature"}, nil)
	require.NoError(t, err)
	_, err = run.Wait(t.Context())
	require.NoError(t, err)
	require.NoError(t, executor.submitted[0].BeforeEnvironment(t.Context(), uuid.NewString()))
	require.Len(t, proxy.registered, 1)
	assert.Empty(t, proxy.registered[0].Publish)
}

func TestARunGoesWithoutTheCachesItCantHave(t *testing.T) {
	for name, test := range map[string]struct {
		repo    string
		syncErr error
		why     string
	}{
		"gavel-proxy is down": {repo: "acme/app", syncErr: errors.New("gavel-proxy answered 503 Service Unavailable"),
			why: "running without the shared cache: gavel-proxy answered 503 Service Unavailable"},
		"gavel-proxy can't name its repository": {repo: "acme/group/app",
			why: `running without the shared cache: gavel-proxy serves repositories named <owner>/<repo>, not "acme/group/app"`},
	} {
		t.Run(name, func(t *testing.T) {
			proxy := &memoryCacheProxy{syncErr: test.syncErr}
			dispatcher, executor, org, repo := cachedDispatcher(t, proxy, test.repo)
			run, err := dispatcher.Start(t.Context(), tenant.Scope{OrgID: org}, RunSpec{Kind: "test", RepoID: repo, Ref: "main"}, nil)
			require.NoError(t, err)
			_, err = run.Wait(t.Context())
			require.NoError(t, err)

			plain, err := dispatcher.Templates.Resolve(t.Context(), org)
			require.NoError(t, err)
			row := readRun(t, dispatcher.DB, run.ID)
			assert.Equal(t, "succeeded", row.Status)
			assert.Equal(t, plain.Name, row.Template)
			job := executor.submitted[0]
			assert.Equal(t, plain.Name, job.Template)
			assert.NotContains(t, job.Env, "GOCACHE")
			assert.Nil(t, job.BeforeEnvironment)
			assert.Equal(t, []string{test.why}, cacheEvents(t, dispatcher.DB, run.ID))
		})
	}
}

// gavel-proxy can go down between saying it serves the organization and the run's actor existing.
func TestARunWhoseActorIsRefusedIsRecordedToGoWithoutTheCaches(t *testing.T) {
	proxy := &memoryCacheProxy{registerErr: errors.New("gavel-proxy answered 503 Service Unavailable")}
	dispatcher, _, org, repo := cachedDispatcher(t, proxy, "acme/app")
	run, err := dispatcher.RecordRun(t.Context(), uuid.New(), tenant.Scope{OrgID: org}, RunSpec{Kind: "agent", RepoID: repo, Ref: "main"})
	require.NoError(t, err)
	defer run.Finish(nil)
	plain, err := dispatcher.Templates.Resolve(t.Context(), org)
	require.NoError(t, err)

	stopped, stop := context.WithCancel(t.Context())
	stop()
	require.ErrorIs(t, run.BeforeEnvironment(stopped, uuid.NewString()), proxy.registerErr)
	assert.Equal(t, run.Template, readRun(t, dispatcher.DB, run.ID).Template, "a stopped run doesn't start again")

	err = run.BeforeEnvironment(t.Context(), uuid.NewString())
	var refused *cacheRefusedError
	require.ErrorAs(t, err, &refused)
	assert.Equal(t, plain.Name, refused.template)
	assert.Equal(t, plain.Name, readRun(t, dispatcher.DB, run.ID).Template)
	assert.Equal(t, []string{
		"mounting the organization's caches at /cache",
		"running without the shared cache: gavel-proxy answered 503 Service Unavailable",
	}, cacheEvents(t, dispatcher.DB, run.ID))
}

// gavel-proxy can go down while a run waits, and the grant's source token only lives so long.
func TestAWaitingRunGetsItsCachesOnceItHasRoom(t *testing.T) {
	proxy := &memoryCacheProxy{}
	dispatcher, executor, org, repo := cachedDispatcher(t, proxy, "acme/app")
	dispatcher.Admission = &Admission{Budgets: budget.Store{DB: dispatcher.DB}, RunLifetime: dispatcher.RunLifetime(), Wait: time.Minute, Recheck: time.Minute}
	_, err := dispatcher.Admission.Budgets.Set(t.Context(), org, nil, budget.Budget{Resource: budget.CPU, Kind: budget.Concurrent, Amount: 2})
	require.NoError(t, err)
	holding, err := dispatcher.Admission.Enter(t.Context(), org, Demand{Size: substrate.Size{CPUMillicores: 2000, MemoryBytes: 4 << 30}})
	require.NoError(t, err)

	run, err := dispatcher.Start(t.Context(), tenant.Scope{OrgID: org}, RunSpec{Kind: "test", RepoID: repo, Ref: "main"}, nil)
	require.NoError(t, err)
	assert.Empty(t, proxy.synced)
	holding.Release()
	_, err = run.Wait(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []uuid.UUID{org}, proxy.synced)
	assert.NotNil(t, executor.submitted[0].BeforeEnvironment)
}

// What BeforeEnvironment registers must be there before the actor first resumes, as Substrate
// creates its volumes then.
func TestSubstrateCallsAJobsBeforeEnvironmentWithItsActor(t *testing.T) {
	run := uuid.New()
	server, executor, _ := startSubstrate(t, (&fakeRunAPI{}).handler())
	job := testJob(t, run, "0")
	var actors []string
	job.BeforeEnvironment = func(_ context.Context, actorUID string) error {
		actors = append(actors, actorUID)
		return errors.New("gavel-proxy answered 503 Service Unavailable")
	}
	handle, err := executor.Submit(t.Context(), job)
	require.NoError(t, err)
	_, err = handle.Wait(t.Context())
	require.ErrorContains(t, err, "gavel-proxy answered 503 Service Unavailable")
	require.Len(t, actors, 1)
	assert.NoError(t, uuid.Validate(actors[0]))
	assert.Equal(t, []string{"ate-env/" + JobName(run)}, server.Deleted(), "the job never ran, and its environment is gone")
}

func TestSubstrateRunsAJobWithoutTheCachesWhenItsActorIsRefused(t *testing.T) {
	run := uuid.New()
	server, executor, _ := startSubstrate(t, (&fakeRunAPI{}).handler())
	job := testJob(t, run)
	job.Template = "gavel-org-acme-cache"
	job.Command = []string{"sh", "-c", `echo "store=[$pnpm_config_store_dir] db=[$GAVEL_DB]"`}
	maps.Copy(job.Env, cacheEnv)
	var templates []string
	job.BeforeEnvironment = func(context.Context, string) error {
		env, _ := server.Environment("ate-env", JobName(run))
		templates = append(templates, env.Template)
		return &cacheRefusedError{template: "gavel-org-acme", err: errors.New("gavel-proxy answered 503 Service Unavailable")}
	}
	var created []any
	job.OnEnvironmentEvent = func(event promptrun.EnvironmentEvent) {
		if event.Kind == "created" {
			created = append(created, event.Data["template"])
		}
	}
	handle, err := executor.Submit(t.Context(), job)
	require.NoError(t, err)
	logs, err := handle.Logs(t.Context())
	require.NoError(t, err)
	output, err := io.ReadAll(logs)
	require.NoError(t, err)
	result, err := handle.Wait(t.Context())
	require.NoError(t, err)

	assert.Zero(t, result.ExitCode)
	assert.Contains(t, string(output), "store=[] db=[off]", "its tools keep their own stores, as nothing is mounted at /cache")
	assert.Equal(t, []string{"gavel-org-acme-cache"}, templates, "gavel-proxy is asked once")
	assert.Equal(t, []any{"gavel-org-acme"}, created)
	assert.Equal(t, []string{"ate-env/" + JobName(run), "ate-env/" + JobName(run)}, server.Deleted(), "neither environment is left behind")
}
