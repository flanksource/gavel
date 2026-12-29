// Tests the dispatcher with an in-memory executor: a run's record moves from queued to running to
// its outcome, its log is stored and streamed, and the job gets the server, a run token and the
// runner command.
package sandbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/flanksource/captain/pkg/substrate"
	"github.com/flanksource/commons-db/blob"
	commonsdbtest "github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/commons-db/secret"
	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/database/databasetest"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// memoryExecutor runs nothing: each job prints output and exits with exitCode.
type memoryExecutor struct {
	output    string
	exitCode  int
	submitErr error
	waitErr   error
	submitted []Job
	cancelled []string
	waits     int
}

func (e *memoryExecutor) Name() string { return "memory" }

func (e *memoryExecutor) Submit(_ context.Context, job Job) (Handle, error) {
	if e.submitErr != nil {
		return nil, e.submitErr
	}
	e.submitted = append(e.submitted, job)
	return &memoryHandle{executor: e, ref: "memory-" + job.RunID.String()}, nil
}

type memoryHandle struct {
	executor *memoryExecutor
	ref      string
}

func (h *memoryHandle) Logs(context.Context) (io.ReadCloser, error) {
	return io.NopCloser(strings.NewReader(h.executor.output)), nil
}
func (h *memoryHandle) Wait(context.Context) (Result, error) {
	h.executor.waits++
	return Result{ExitCode: h.executor.exitCode}, h.executor.waitErr
}
func (h *memoryHandle) Cancel(context.Context) error {
	h.executor.cancelled = append(h.executor.cancelled, h.ref)
	return nil
}
func (h *memoryHandle) Ref() string { return h.ref }

type sandboxRunRow struct {
	Status     string
	ExitCode   *int
	Backend    string
	BackendRef string
	LogKey     string
	Kind       string
	Ref        string
	SHA        string
	StartedAt  *time.Time
	FinishedAt *time.Time
	// Template, CPUMillicores and MemoryBytes are the substrate template the run's environment
	// came from and its size.
	Template      string
	CPUMillicores *int64
	MemoryBytes   *int64
}

func readRun(t *testing.T, db *gorm.DB, id uuid.UUID) sandboxRunRow {
	t.Helper()
	var row sandboxRunRow
	require.NoError(t, db.Raw(`SELECT status, exit_code, backend, backend_ref, log_key, kind, ref, sha, started_at, finished_at, template, cpu_millicores, memory_bytes FROM sandbox_runs WHERE id = ?`, id).Scan(&row).Error)
	return row
}

func newDispatcher(t *testing.T, executor Executor) (*Dispatcher, *gorm.DB, blob.Store, uuid.UUID) {
	t.Helper()
	t.Setenv(database.EnvDSN, commonsdbtest.ForT(t, databasetest.Migrated("gavel_sandbox_dispatch")).DSN())
	t.Setenv(database.EnvDisable, "")
	opened, err := database.Open(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, opened.Close()) })
	db := opened.Gorm()
	org := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', ?, 'Acme')`, org, org.String()).Error)
	logs := blob.Local(t.TempDir())
	return &Dispatcher{
		DB:       db,
		Executor: executor,
		Logs:     func(o uuid.UUID) blob.Store { return blob.WithPrefix(logs, "orgs/"+o.String()+"/") },
		Image:    "ghcr.io/flanksource/gavel-runner:1",
		Server:   "https://gavel.example",
		TokenKey: []byte(strings.Repeat("k", 32)),
		Limits:   Limits{Timeout: 30 * time.Minute},
	}, db, logs, org
}

func TestDispatcherRunsAJobToItsOutcome(t *testing.T) {
	executor := &memoryExecutor{output: "go test ./...\nFAIL\n", exitCode: 1}
	dispatcher, db, logs, org := newDispatcher(t, executor)
	ctx := context.Background()
	var repoRow struct{ ID uuid.UUID }
	require.NoError(t, db.Raw(`INSERT INTO repos (org_id, name, source, github_repo_id) VALUES (?, 'acme/app', 'github', 1) RETURNING id`, org).Scan(&repoRow).Error)
	repo := repoRow.ID
	var streamed bytes.Buffer

	run, err := dispatcher.Start(ctx, tenant.Scope{OrgID: org}, RunSpec{Kind: "test", Args: []string{"./..."}, RepoID: repo, Ref: "refs/heads/main", SHA: "abc123"}, &streamed)
	require.NoError(t, err)
	result, err := run.Wait(ctx)
	require.NoError(t, err)
	assert.Equal(t, 1, result.ExitCode)

	row := readRun(t, db, run.ID)
	assert.Equal(t, "failed", row.Status)
	require.NotNil(t, row.ExitCode)
	assert.Equal(t, 1, *row.ExitCode)
	assert.Equal(t, "memory", row.Backend)
	assert.Equal(t, "memory-"+run.ID.String(), row.BackendRef)
	assert.Equal(t, "test", row.Kind)
	assert.Equal(t, "refs/heads/main", row.Ref)
	assert.Equal(t, "abc123", row.SHA)
	assert.NotNil(t, row.StartedAt)
	assert.NotNil(t, row.FinishedAt)
	assert.Equal(t, "runs/"+run.ID.String()+"/log.txt", row.LogKey)
	assert.Empty(t, row.Template, "without org templates a run records no template")
	assert.Nil(t, row.CPUMillicores)
	assert.Nil(t, row.MemoryBytes)

	reader, err := logs.Read(ctx, "orgs/"+org.String()+"/"+row.LogKey)
	require.NoError(t, err)
	stored, err := io.ReadAll(reader)
	require.NoError(t, reader.Close())
	require.NoError(t, err)
	assert.Equal(t, "go test ./...\nFAIL\n", string(stored))
	assert.Equal(t, "go test ./...\nFAIL\n", streamed.String(), "the log is also streamed to the caller")

	record, err := LoadRun(ctx, db, run.ID)
	require.NoError(t, err)
	assert.WithinDuration(t, time.Now(), record.CreatedAt, time.Minute)
	record.CreatedAt = time.Time{}
	assert.Equal(t, RunRecord{ID: run.ID, Org: org, Status: "failed", Spec: RunSpec{Kind: "test", Args: []string{"./..."}, RepoID: repo, Ref: "refs/heads/main", SHA: "abc123"}}, record)
	_, err = LoadRun(ctx, db, uuid.New())
	assert.ErrorIs(t, err, ErrRunNotFound)

	require.Len(t, executor.submitted, 1)
	job := executor.submitted[0]
	assert.Equal(t, run.ID, job.RunID)
	assert.Equal(t, org, job.Scope.OrgID)
	assert.Equal(t, "ghcr.io/flanksource/gavel-runner:1", job.Image)
	assert.Equal(t, []string{"gavel", "runner", "exec", "--run", run.ID.String()}, job.Command)
	assert.Nil(t, job.Source, "an executor that brings no source in leaves the job to download it")
	assert.Empty(t, job.Template, "without org templates the executor's own template is used")
	assert.Equal(t, map[string]string{"GAVEL_SERVER": "https://gavel.example", "GAVEL_RUN_ID": run.ID.String(), "GAVEL_DB": "off", "CI": "1"}, job.Env)
	token, err := VerifyRunToken(VerifyRunTokenOptions{Key: dispatcher.TokenKey, Token: job.SecretEnv["GAVEL_RUN_TOKEN"], Now: time.Now().Add(44 * time.Minute)})
	require.NoError(t, err, "the token outlives the timeout by 15 minutes")
	assert.Equal(t, RunToken{Run: run.ID, Org: org, Scope: RunScope}, token, "a job's token is a full run token")
	_, err = VerifyRunToken(VerifyRunTokenOptions{Key: dispatcher.TokenKey, Token: job.SecretEnv["GAVEL_RUN_TOKEN"], Now: time.Now().Add(46 * time.Minute)})
	assert.Error(t, err, "and no longer")
}

func TestDispatcherRunsEachRunFromItsOrganizationsTemplateAndRecordsItsSize(t *testing.T) {
	executor := &memoryExecutor{}
	dispatcher, db, _, org := newDispatcher(t, executor)
	templates, server := orgTemplatesOn(t, db, substrate.Size{CPUMillicores: 1000, MemoryBytes: 2 << 30})
	dispatcher.Templates = templates
	ctx := context.Background()
	want, err := templates.Resolve(ctx, org)
	require.NoError(t, err)

	run, err := dispatcher.Start(ctx, tenant.Scope{OrgID: org}, RunSpec{Kind: "lint"}, nil)
	require.NoError(t, err)
	_, err = run.Wait(ctx)
	require.NoError(t, err)
	require.Len(t, executor.submitted, 1)
	assert.Equal(t, want.Name, executor.submitted[0].Template, "the job's environment comes from its organization's template")
	row := readRun(t, db, run.ID)
	assert.Equal(t, want.Name, row.Template)
	require.NotNil(t, row.CPUMillicores)
	require.NotNil(t, row.MemoryBytes)
	assert.Equal(t, int64(1000), *row.CPUMillicores)
	assert.Equal(t, int64(2<<30), *row.MemoryBytes)

	recorded, err := dispatcher.RecordRun(ctx, uuid.New(), tenant.Scope{OrgID: org}, RunSpec{Kind: "agent"})
	require.NoError(t, err)
	recorded.Finish(nil)
	assert.Equal(t, want.Name, recorded.Template, "an agent run's environment comes from its organization's template too")
	assert.Equal(t, want.Name, readRun(t, db, recorded.ID).Template)

	require.NoError(t, templates.Client.DeleteTemplate(ctx, "gavel-runner"))
	_, ok := server.Template("ate-env", "gavel-runner")
	require.False(t, ok)
	refused := uuid.New()
	_, err = dispatcher.StartRun(ctx, refused, tenant.Scope{OrgID: org}, RunSpec{Kind: "lint"}, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "give organization "+org.String()+" its substrate template")
	var rows int64
	require.NoError(t, db.Raw(`SELECT count(*) FROM sandbox_runs WHERE id = ?`, refused).Scan(&rows).Error)
	assert.Zero(t, rows, "a run with no template to run from isn't recorded")
}

func TestDispatcherGivesAJobItsSourceForAnExecutorThatBringsItIn(t *testing.T) {
	executor := &memoryExecutor{}
	dispatcher, db, _, org := newDispatcher(t, executor)
	dispatcher.Sources = &Sources{DataDir: t.TempDir()}
	ctx := context.Background()
	var repoRow struct{ ID uuid.UUID }
	require.NoError(t, db.Raw(`INSERT INTO repos (org_id, name, source) VALUES (?, 'app', 'push') RETURNING id`, org).Scan(&repoRow).Error)
	gitDir := filepath.Join(dispatcher.Sources.DataDir, "repos", org.String(), repoRow.ID.String()+".git")

	for name, tc := range map[string]struct {
		spec   RunSpec
		commit string
	}{
		"at its SHA":         {RunSpec{Kind: "test", RepoID: repoRow.ID, Ref: "refs/heads/main", SHA: "abc123"}, "abc123"},
		"at its ref without": {RunSpec{Kind: "push-check", RepoID: repoRow.ID, Ref: "refs/heads/main"}, "refs/heads/main"},
	} {
		t.Run(name, func(t *testing.T) {
			executor.submitted = nil
			run, err := dispatcher.Start(ctx, tenant.Scope{OrgID: org}, tc.spec, nil)
			require.NoError(t, err)
			_, err = run.Wait(ctx)
			require.NoError(t, err)
			require.Len(t, executor.submitted, 1)
			job := executor.submitted[0]
			assert.Equal(t, &JobSource{GitDir: gitDir, Commit: tc.commit}, job.Source)
			assert.Equal(t, []string{"gavel", "runner", "exec", "--run", run.ID.String(), "--source", "."}, job.Command,
				"the job's runner clones the source from the checkout it starts in")
		})
	}

	other := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', ?, 'Other')`, other, other.String()).Error)
	var theirs struct{ ID uuid.UUID }
	require.NoError(t, db.Raw(`INSERT INTO repos (org_id, name, source) VALUES (?, 'theirs', 'push') RETURNING id`, other).Scan(&theirs).Error)
	run, err := dispatcher.Start(ctx, tenant.Scope{OrgID: org}, RunSpec{Kind: "test", RepoID: theirs.ID, SHA: "abc123"}, nil)
	require.ErrorIs(t, err, ErrRepoNotFound, "another organization's repository is none of the job's")
	assert.Equal(t, "failed", readRun(t, db, run.ID).Status)
}

func TestDispatcherRunLifetimeIsTheTimeoutPlusTheRunTokensGrace(t *testing.T) {
	assert.Equal(t, 45*time.Minute, (&Dispatcher{Limits: Limits{Timeout: 30 * time.Minute}}).RunLifetime())
	assert.Equal(t, 75*time.Minute, (&Dispatcher{}).RunLifetime(), "the default 60m timeout")
}

// addModelKey adds org a key of kind with value, named after its kind, the one its runs use,
// failing t if the store refuses it.
func addModelKey(t *testing.T, keys modelkeys.Store, org uuid.UUID, kind, value string) {
	t.Helper()
	_, err := keys.Add(t.Context(), org, nil, modelkeys.NewKey{Name: kind, Kind: kind, Value: value, InUse: true})
	require.NoError(t, err)
}

// withModelKeys gives the dispatcher org keys and per-run credential URIs, as --sandbox
// substrate does, with commons-db's local secret keeper.
func withModelKeys(t *testing.T, dispatcher *Dispatcher) {
	t.Helper()
	previous := secret.KMSConnection
	secret.KMSConnection = modelkeys.KeeperConnection([]byte(strings.Repeat("s", 32)))
	secret.InvalidateKeeper()
	t.Cleanup(func() { secret.KMSConnection = previous; secret.InvalidateKeeper() })
	dispatcher.Keys = modelkeys.Store{DB: dispatcher.DB}
	dispatcher.CredentialURI = func(run uuid.UUID, provider string) string {
		return "ate-secret://gavel/beta/" + run.String() + "/" + provider
	}
}

func TestDispatcherGivesEachRunItsOrganizationsKeys(t *testing.T) {
	executor := &memoryExecutor{output: "ok\n"}
	dispatcher, db, _, org := newDispatcher(t, executor)
	withModelKeys(t, dispatcher)
	addModelKey(t, dispatcher.Keys, org, "anthropic-api-key", "sk-ant-api01-dispatch-test")

	run, err := dispatcher.Start(t.Context(), tenant.Scope{OrgID: org}, RunSpec{Kind: "agent", Provider: "anthropic"}, nil)
	require.NoError(t, err)
	_, err = run.Wait(t.Context())
	require.NoError(t, err)
	require.Len(t, executor.submitted, 1)
	assert.Equal(t, []substrate.Credential{{
		Host: "api.anthropic.com", Header: "x-api-key", Env: "ANTHROPIC_API_KEY",
		URI: "ate-secret://gavel/beta/" + run.ID.String() + "/anthropic",
	}}, executor.submitted[0].Credentials)
	assert.NotContains(t, executor.submitted[0].SecretEnv, "ANTHROPIC_API_KEY", "the key itself never reaches the job")

	other := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO orgs (id, issuer, clerk_org_id, name) VALUES (?, 'https://clerk.example', ?, 'Other')`, other, other.String()).Error)
	run, err = dispatcher.Start(t.Context(), tenant.Scope{OrgID: other}, RunSpec{Kind: "test"}, nil)
	require.NoError(t, err, "a test run starts without a model key")
	_, err = run.Wait(t.Context())
	require.NoError(t, err)
	require.Len(t, executor.submitted, 2)
	assert.Empty(t, executor.submitted[1].Credentials, "another org's keys aren't used")
}

func TestDispatcherGivesAGitHubRepositorysRunATokenForItsPrivateDependencies(t *testing.T) {
	executor := &memoryExecutor{output: "ok\n"}
	dispatcher, db, _, org := newDispatcher(t, executor)
	withModelKeys(t, dispatcher)
	require.NoError(t, db.Exec(`INSERT INTO github_installations (id, org_id, account_login, account_type) VALUES (2, ?, 'acme', 'Organization')`, org).Error)
	var linked, pushed struct{ ID uuid.UUID }
	require.NoError(t, db.Raw(`INSERT INTO repos (org_id, name, source, github_repo_id, installation_id) VALUES (?, 'acme/app', 'github', 1, 2) RETURNING id`, org).Scan(&linked).Error)
	require.NoError(t, db.Raw(`INSERT INTO repos (org_id, name, source) VALUES (?, 'tool', 'push') RETURNING id`, org).Scan(&pushed).Error)

	run, err := dispatcher.Start(t.Context(), tenant.Scope{OrgID: org}, RunSpec{Kind: "test", RepoID: linked.ID, SHA: "abc123"}, nil)
	require.NoError(t, err)
	_, err = run.Wait(t.Context())
	require.NoError(t, err)
	require.Len(t, executor.submitted, 1)
	job := executor.submitted[0]
	assert.Equal(t, []substrate.Credential{{
		Host: "github.com", Header: "Authorization", Prefix: "Basic ",
		URI: "ate-secret://gavel/beta/" + run.ID.String() + "/github",
	}}, job.Credentials, "the gateway puts a read-only token in git's requests to GitHub")
	assert.Equal(t, "1", job.Env["GIT_CONFIG_COUNT"])
	assert.Equal(t, "http.https://github.com/.extraHeader", job.Env["GIT_CONFIG_KEY_0"])
	assert.Equal(t, "Authorization: "+substrate.Placeholder, job.Env["GIT_CONFIG_VALUE_0"],
		"git sends the header the gateway replaces, and only git's requests carry it")
	assert.Equal(t, "github.com/acme/*", job.Env["GOPRIVATE"], "go fetches the owner's modules with git, not from the public proxy")
	assert.NotContains(t, job.SecretEnv, "GIT_CONFIG_VALUE_0")

	run, err = dispatcher.Start(t.Context(), tenant.Scope{OrgID: org}, RunSpec{Kind: "test", RepoID: pushed.ID, SHA: "abc123"}, nil)
	require.NoError(t, err)
	_, err = run.Wait(t.Context())
	require.NoError(t, err)
	require.Len(t, executor.submitted, 2)
	assert.Empty(t, executor.submitted[1].Credentials, "a repository pushed to gavel has no GitHub installation")
	assert.NotContains(t, executor.submitted[1].Env, "GIT_CONFIG_COUNT")
	assert.NotContains(t, executor.submitted[1].Env, "GOPRIVATE")
}

func TestDispatcherRecordsTheKeyEachRunStartsWith(t *testing.T) {
	executor := &memoryExecutor{output: "ok\n"}
	dispatcher, db, _, org := newDispatcher(t, executor)
	withModelKeys(t, dispatcher)
	addModelKey(t, dispatcher.Keys, org, "anthropic-api-key", "sk-ant-api01-dispatch-test")
	spare, err := dispatcher.Keys.Add(t.Context(), org, nil, modelkeys.NewKey{Name: "Spare", Kind: "anthropic-api-key", Value: "sk-ant-api03-dispatch-spare"})
	require.NoError(t, err)

	run, err := dispatcher.Start(t.Context(), tenant.Scope{OrgID: org}, RunSpec{Kind: "agent", Provider: "anthropic"}, nil)
	require.NoError(t, err)
	_, err = run.Wait(t.Context())
	require.NoError(t, err)
	require.NoError(t, dispatcher.Keys.Use(t.Context(), org, spare.ID))

	value, err := dispatcher.Keys.RunValue(t.Context(), org, run.ID, "anthropic")
	require.NoError(t, err)
	assert.Equal(t, "sk-ant-api01-dispatch-test", value, "the key in use when it started")
	var pinned int64
	require.NoError(t, db.Raw(`SELECT count(*) FROM sandbox_run_model_keys WHERE run_id = ?`, run.ID).Scan(&pinned).Error)
	assert.Equal(t, int64(1), pinned)
}

func TestDispatcherGivesARunTheKeyItsPresetsNameOverTheMembersOwn(t *testing.T) {
	executor := &memoryExecutor{output: "ok\n"}
	dispatcher, db, _, org := newDispatcher(t, executor)
	withModelKeys(t, dispatcher)
	addModelKey(t, dispatcher.Keys, org, "anthropic-api-key", "sk-ant-api01-dispatch-test")
	research, err := dispatcher.Keys.Add(t.Context(), org, nil, modelkeys.NewKey{Name: "Research", Kind: "anthropic-api-key", Value: "sk-ant-api03-dispatch-research"})
	require.NoError(t, err)
	user := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://clerk.example', 'user_ada')`, user).Error)
	_, err = dispatcher.Keys.SetPersonal(t.Context(), user, "claude-code-oauth-token", "sk-ant-oat01-dispatch-test-9876")
	require.NoError(t, err)

	spec := RunSpec{Kind: "agent", Provider: "anthropic", PresetKeys: map[string]uuid.UUID{"anthropic": research.ID}}
	scope := tenant.Scope{OrgID: org, UserID: &user}
	run, err := dispatcher.Start(t.Context(), scope, spec, nil)
	require.NoError(t, err)
	_, err = run.Wait(t.Context())
	require.NoError(t, err)
	value, err := dispatcher.Keys.RunValue(t.Context(), org, run.ID, "anthropic")
	require.NoError(t, err)
	assert.Equal(t, "sk-ant-api03-dispatch-research", value, "the key the run's presets name, not Ada's subscription nor the one runs use")

	key, ok, err := dispatcher.ModelKey(t.Context(), scope, "anthropic", KeyChoice{Presets: spec.PresetKeys})
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, "Research", key.Name)
	key, ok, err = dispatcher.ModelKey(t.Context(), scope, "anthropic", KeyChoice{})
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, "claude-code-oauth-token", key.Kind, "without presets naming one, the member's own")
}

func TestDispatcherHoldsAPersonalKeyRunToItsUsersOwnKey(t *testing.T) {
	executor := &memoryExecutor{output: "ok\n"}
	dispatcher, db, _, org := newDispatcher(t, executor)
	spec := RunSpec{Kind: "agent", Provider: "anthropic", PersonalKey: true}
	user := uuid.New()
	require.NoError(t, db.Exec(`INSERT INTO users (id, issuer, clerk_user_id) VALUES (?, 'https://clerk.example', 'user_ada')`, user).Error)
	_, err := dispatcher.Start(t.Context(), tenant.Scope{OrgID: org, UserID: &user}, spec, nil)
	require.ErrorIs(t, err, ErrNoPersonalKey, "a dispatcher that gives runs no keys can't hold a run to its user's")

	withModelKeys(t, dispatcher)
	addModelKey(t, dispatcher.Keys, org, "anthropic-api-key", "sk-ant-api03-dispatch-test")
	_, err = dispatcher.Start(t.Context(), tenant.Scope{OrgID: org, UserID: &user}, spec, nil)
	require.ErrorIs(t, err, ErrNoPersonalKey, "the organization's key is never used")
	_, err = dispatcher.Start(t.Context(), tenant.Scope{OrgID: org}, spec, nil)
	require.ErrorIs(t, err, ErrNoPersonalKey, "nor for a run without a user")
	assert.Empty(t, executor.submitted)

	key, err := dispatcher.Keys.SetPersonal(t.Context(), user, "claude-code-oauth-token", "sk-ant-oat01-dispatch-test-9876")
	require.NoError(t, err)
	run, err := dispatcher.Start(t.Context(), tenant.Scope{OrgID: org, UserID: &user}, spec, nil)
	require.NoError(t, err)
	_, err = run.Wait(t.Context())
	require.NoError(t, err)
	value, err := dispatcher.Keys.RunValue(t.Context(), org, run.ID, "anthropic")
	require.NoError(t, err)
	assert.Equal(t, "sk-ant-oat01-dispatch-test-9876", value)
	require.NoError(t, dispatcher.Keys.DeletePersonal(t.Context(), user, key.ID))
	_, err = dispatcher.Keys.RunValue(t.Context(), org, run.ID, "anthropic")
	require.ErrorIs(t, err, modelkeys.ErrNotFound, "a key deleted during the run isn't replaced by the organization's")
}

func TestDispatcherRefusesAnAgentRunWithoutAKeyOfItsModelsProvider(t *testing.T) {
	executor := &memoryExecutor{output: "ok\n"}
	dispatcher, db, _, org := newDispatcher(t, executor)
	withModelKeys(t, dispatcher)

	_, err := dispatcher.Start(t.Context(), tenant.Scope{OrgID: org}, RunSpec{Kind: "agent", Provider: "anthropic"}, nil)
	require.ErrorIs(t, err, ErrNoModelKey)
	assert.EqualError(t, err, "this organization has no model key: none of Anthropic's, whose model the run calls; an organization admin adds one under LLM tokens in the organization's Connections settings, or you add your own to your profile")

	addModelKey(t, dispatcher.Keys, org, "anthropic-api-key", "sk-ant-api03-dispatch-test")
	_, err = dispatcher.Start(t.Context(), tenant.Scope{OrgID: org}, RunSpec{Kind: "agent", Provider: "openai"}, nil)
	require.ErrorIs(t, err, ErrNoModelKey, "another provider's key doesn't serve the run's model")
	assert.EqualError(t, err, "this organization has no model key: none of OpenAI's, whose model the run calls; an organization admin adds one under LLM tokens in the organization's Connections settings")

	_, err = dispatcher.Start(t.Context(), tenant.Scope{OrgID: org}, RunSpec{Kind: "agent"}, nil)
	assert.EqualError(t, err, "an agent run names the provider of its model, which picks the model key it needs")
	assert.Empty(t, executor.submitted)
	var runs int64
	require.NoError(t, db.Raw(`SELECT count(*) FROM sandbox_runs WHERE org_id = ?`, org).Scan(&runs).Error)
	assert.Zero(t, runs, "a refused run isn't recorded")
}

func TestDispatcherGivesAnAgentRunOnlyTheKeyOfItsModelsProvider(t *testing.T) {
	executor := &memoryExecutor{output: "ok\n"}
	dispatcher, db, _, org := newDispatcher(t, executor)
	withModelKeys(t, dispatcher)
	addModelKey(t, dispatcher.Keys, org, "anthropic-api-key", "sk-ant-api03-dispatch-test")
	addModelKey(t, dispatcher.Keys, org, "openai-api-key", "sk-proj-dispatch-test")
	addModelKey(t, dispatcher.Keys, org, "openrouter-api-key", "sk-or-v1-dispatch-test")

	run, err := dispatcher.Start(t.Context(), tenant.Scope{OrgID: org}, RunSpec{Kind: "agent", Provider: "openai"}, nil)
	require.NoError(t, err)
	_, err = run.Wait(t.Context())
	require.NoError(t, err)
	require.Len(t, executor.submitted, 1)
	assert.Equal(t, []substrate.Credential{{
		Host: "api.openai.com", Header: "Authorization", Prefix: "Bearer ", Env: "OPENAI_API_KEY",
		URI: "ate-secret://gavel/beta/" + run.ID.String() + "/openai",
	}}, executor.submitted[0].Credentials)
	value, err := dispatcher.Keys.RunValue(t.Context(), org, run.ID, "openai")
	require.NoError(t, err)
	assert.Equal(t, "sk-proj-dispatch-test", value)
	var pinned []string
	require.NoError(t, db.Raw(`SELECT provider FROM sandbox_run_model_keys WHERE run_id = ?`, run.ID).Scan(&pinned).Error)
	assert.Equal(t, []string{"openai"}, pinned, "the Anthropic key isn't the run's, so its runs don't count it")
	assert.NotContains(t, executor.submitted[0].Env, "ANTHROPIC_BASE_URL")

	run, err = dispatcher.Start(t.Context(), tenant.Scope{OrgID: org}, RunSpec{Kind: "agent", Provider: "openrouter"}, nil)
	require.NoError(t, err)
	_, err = run.Wait(t.Context())
	require.NoError(t, err)
	require.Len(t, executor.submitted, 2)
	assert.Equal(t, []substrate.Credential{{
		Host: "openrouter.ai", Header: "Authorization", Prefix: "Bearer ", Env: "ANTHROPIC_AUTH_TOKEN",
		URI: "ate-secret://gavel/beta/" + run.ID.String() + "/openrouter",
	}}, executor.submitted[1].Credentials, "OpenRouter's token alone, so no Anthropic key competes with it in Claude")
	assert.Equal(t, "https://openrouter.ai/api", executor.submitted[1].Env["ANTHROPIC_BASE_URL"])
	assert.Equal(t, "", executor.submitted[1].Env["ANTHROPIC_API_KEY"])

	run, err = dispatcher.Start(t.Context(), tenant.Scope{OrgID: org}, RunSpec{Kind: "test"}, nil)
	require.NoError(t, err)
	_, err = run.Wait(t.Context())
	require.NoError(t, err)
	require.Len(t, executor.submitted, 3)
	assert.Equal(t, []substrate.Credential{{
		Host: "api.anthropic.com", Header: "x-api-key", Env: "ANTHROPIC_API_KEY",
		URI: "ate-secret://gavel/beta/" + run.ID.String() + "/anthropic",
	}}, executor.submitted[2].Credentials, "a run without a model gets Anthropic's key runs use alone")
}

func TestDispatcherGivesAnAgentRunTheKeyOfEachProviderItsFallbacksCall(t *testing.T) {
	executor := &memoryExecutor{output: "ok\n"}
	dispatcher, db, _, org := newDispatcher(t, executor)
	withModelKeys(t, dispatcher)
	addModelKey(t, dispatcher.Keys, org, "anthropic-api-key", "sk-ant-api03-dispatch-test")
	addModelKey(t, dispatcher.Keys, org, "openai-api-key", "sk-proj-dispatch-test")
	addModelKey(t, dispatcher.Keys, org, "openrouter-api-key", "sk-or-v1-dispatch-test")

	run, err := dispatcher.Start(t.Context(), tenant.Scope{OrgID: org}, RunSpec{Kind: "agent", Provider: "anthropic", FallbackProviders: []string{"openai"}}, nil)
	require.NoError(t, err)
	_, err = run.Wait(t.Context())
	require.NoError(t, err)
	require.Len(t, executor.submitted, 1)
	assert.ElementsMatch(t, []substrate.Credential{{
		Host: "api.anthropic.com", Header: "x-api-key", Env: "ANTHROPIC_API_KEY",
		URI: "ate-secret://gavel/beta/" + run.ID.String() + "/anthropic",
	}, {
		Host: "api.openai.com", Header: "Authorization", Prefix: "Bearer ", Env: "OPENAI_API_KEY",
		URI: "ate-secret://gavel/beta/" + run.ID.String() + "/openai",
	}}, executor.submitted[0].Credentials)
	var pinned []string
	require.NoError(t, db.Raw(`SELECT provider FROM sandbox_run_model_keys WHERE run_id = ? ORDER BY provider`, run.ID).Scan(&pinned).Error)
	assert.Equal(t, []string{"anthropic", "openai"}, pinned, "the run's usage counts towards both keys")

	_, err = dispatcher.Start(t.Context(), tenant.Scope{OrgID: org}, RunSpec{Kind: "agent", Provider: "openrouter", FallbackProviders: []string{"anthropic"}}, nil)
	assert.EqualError(t, err, "an agent run can't call OpenRouter and Anthropic together: OpenRouter's token takes the place of Anthropic's key in Claude, so drop one of them from the step's models")
	_, err = dispatcher.Start(t.Context(), tenant.Scope{OrgID: org}, RunSpec{Kind: "agent", Provider: "anthropic", FallbackProviders: []string{"openrouter"}}, nil)
	assert.EqualError(t, err, "an agent run can't call OpenRouter and Anthropic together: OpenRouter's token takes the place of Anthropic's key in Claude, so drop one of them from the step's models")
	assert.Len(t, executor.submitted, 1, "a refused run never starts")
}

func TestDispatcherWithoutCredentialURIsUsesNoOrganizationKeys(t *testing.T) {
	executor := &memoryExecutor{output: "ok\n"}
	dispatcher, _, _, org := newDispatcher(t, executor)
	run, err := dispatcher.Start(t.Context(), tenant.Scope{OrgID: org}, RunSpec{Kind: "agent"}, nil)
	require.NoError(t, err, "only substrate needs organization keys")
	_, err = run.Wait(t.Context())
	require.NoError(t, err)
	assert.Empty(t, executor.submitted[0].Credentials)
}

func TestDispatcherRecordsASuccess(t *testing.T) {
	dispatcher, db, _, org := newDispatcher(t, &memoryExecutor{output: "ok\n"})
	run, err := dispatcher.Start(context.Background(), tenant.Scope{OrgID: org}, RunSpec{Kind: "lint"}, nil)
	require.NoError(t, err)
	_, err = run.Wait(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "succeeded", readRun(t, db, run.ID).Status)
}

func TestDispatcherRecordsAJobThatCouldNotStart(t *testing.T) {
	dispatcher, db, _, org := newDispatcher(t, &memoryExecutor{submitErr: errors.New("no capacity")})
	run, err := dispatcher.Start(context.Background(), tenant.Scope{OrgID: org}, RunSpec{Kind: "test"}, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no capacity")
	require.NotNil(t, run, "the run's ID names its record")
	row := readRun(t, db, run.ID)
	assert.Equal(t, "failed", row.Status)
	assert.NotNil(t, row.FinishedAt)
}

func TestDispatcherRecordsAJobThatDidNotFinish(t *testing.T) {
	dispatcher, db, _, org := newDispatcher(t, &memoryExecutor{waitErr: errors.New("sandbox job timed out after 30m0s")})
	run, err := dispatcher.Start(context.Background(), tenant.Scope{OrgID: org}, RunSpec{Kind: "test"}, nil)
	require.NoError(t, err)
	_, err = run.Wait(context.Background())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "timed out")
	row := readRun(t, db, run.ID)
	assert.Equal(t, "failed", row.Status)
	assert.Nil(t, row.ExitCode)
}

// A job's end is followed once: an error that reads like a transient one ("connection") is the
// job's outcome, not a reason to wait on the ended job again and lose what it said.
func TestDispatcherFollowsAJobThatFailedOnce(t *testing.T) {
	waitErr := errors.New("lost the connection to the sandbox worker")
	executor := &memoryExecutor{waitErr: waitErr}
	dispatcher, db, _, org := newDispatcher(t, executor)
	run, err := dispatcher.Start(context.Background(), tenant.Scope{OrgID: org}, RunSpec{Kind: "test"}, nil)
	require.NoError(t, err)
	_, err = run.Wait(context.Background())
	require.ErrorIs(t, err, waitErr)
	assert.Equal(t, fmt.Sprintf("sandbox run %s: %s", run.ID, waitErr), err.Error())
	assert.Equal(t, 1, executor.waits)
	assert.Equal(t, "failed", readRun(t, db, run.ID).Status)
}

func TestDispatcherRejectsAnUnknownKind(t *testing.T) {
	dispatcher, _, _, org := newDispatcher(t, &memoryExecutor{})
	_, err := dispatcher.Start(context.Background(), tenant.Scope{OrgID: org}, RunSpec{Kind: "deploy"}, nil)
	require.EqualError(t, err, `sandbox run kind "deploy" is not one of test, lint, push-check, agent`)
}

func TestDispatcherStartsAnAgentRunUnderTheCallersID(t *testing.T) {
	executor := &memoryExecutor{output: "ok\n"}
	dispatcher, _, _, org := newDispatcher(t, executor)
	dispatcher.SecretEnv = map[string]string{"ANTHROPIC_API_KEY": "model-key", "GAVEL_RUN_TOKEN": "forged"}
	id, todo := uuid.New(), uuid.New()

	run, err := dispatcher.StartRun(context.Background(), id, tenant.Scope{OrgID: org}, RunSpec{Kind: "agent", TodoID: &todo, Step: "run"}, nil)
	require.NoError(t, err)
	assert.Equal(t, id, run.ID)
	require.Len(t, executor.submitted, 1)
	assert.Equal(t, "model-key", executor.submitted[0].SecretEnv["ANTHROPIC_API_KEY"])
	assert.NotContains(t, []string{"", "forged"}, executor.submitted[0].SecretEnv["GAVEL_RUN_TOKEN"], "a configured secret never replaces the run's token")

	record, err := LoadRun(context.Background(), dispatcher.DB, id)
	require.NoError(t, err)
	assert.Equal(t, "run", record.Spec.Step)

	require.NoError(t, run.Cancel(context.Background()))
	assert.Equal(t, []string{"memory-" + id.String()}, executor.cancelled)
	_, err = run.Wait(context.Background())
	require.NoError(t, err)
}

func TestDispatcherRecordsARunThatExecutesElsewhere(t *testing.T) {
	executor := &memoryExecutor{output: "ok\n"}
	dispatcher, _, logs, org := newDispatcher(t, executor)
	withModelKeys(t, dispatcher)
	addModelKey(t, dispatcher.Keys, org, "anthropic-api-key", "sk-ant-api03-dispatch-test")
	id, todo := uuid.New(), uuid.New()

	run, err := dispatcher.RecordRun(t.Context(), id, tenant.Scope{OrgID: org}, RunSpec{Kind: "agent", Provider: "anthropic", TodoID: &todo, Step: "run"})
	require.NoError(t, err)
	assert.Empty(t, executor.submitted, "the run executes elsewhere than a job of the dispatcher's")
	token, err := VerifyRunToken(VerifyRunTokenOptions{Key: dispatcher.TokenKey, Token: run.Token, Now: time.Now()})
	require.NoError(t, err)
	assert.Equal(t, RunToken{Run: id, Org: org, Scope: RunScope}, token, "the token is the run's")
	assert.Equal(t, []substrate.Credential{{
		Host: "api.anthropic.com", Header: "x-api-key", Env: "ANTHROPIC_API_KEY",
		URI: "ate-secret://gavel/beta/" + id.String() + "/anthropic",
	}}, run.Credentials)
	record, err := LoadRun(t.Context(), dispatcher.DB, id)
	require.NoError(t, err)
	assert.Equal(t, "provisioning", record.Status, "the run waits for its environment until it starts there")
	run.Started()
	record, err = LoadRun(t.Context(), dispatcher.DB, id)
	require.NoError(t, err)
	assert.Equal(t, "running", record.Status)

	_, err = io.WriteString(run.Log, "the environment's output\n")
	require.NoError(t, err)
	run.Finish(errors.New("the run failed"))

	record, err = LoadRun(t.Context(), dispatcher.DB, id)
	require.NoError(t, err)
	assert.Equal(t, "failed", record.Status)
	stored, err := logs.Read(t.Context(), "orgs/"+org.String()+"/runs/"+id.String()+"/log.txt")
	require.NoError(t, err)
	defer stored.Close()
	data, err := io.ReadAll(stored)
	require.NoError(t, err)
	assert.Equal(t, "the environment's output\n", string(data))
}

func TestDispatcherRecordsNoAgentRunWithoutAModelKey(t *testing.T) {
	dispatcher, _, _, org := newDispatcher(t, &memoryExecutor{})
	withModelKeys(t, dispatcher)

	_, err := dispatcher.RecordRun(t.Context(), uuid.New(), tenant.Scope{OrgID: org}, RunSpec{Kind: "agent", Provider: "anthropic"})
	require.ErrorIs(t, err, ErrNoModelKey)
}

// newBudgetedDispatcher is a dispatcher whose runs come from their organization's template, of
// 2 cores and 4 GiB, admitted within the organization's budgets.
func newBudgetedDispatcher(t *testing.T, executor Executor) (*Dispatcher, *gorm.DB, uuid.UUID) {
	t.Helper()
	dispatcher, db, _, org := newDispatcher(t, executor)
	dispatcher.Templates, _ = orgTemplatesOn(t, db, substrate.Size{})
	dispatcher.Admission = &Admission{Budgets: budget.Store{DB: db}, RunLifetime: dispatcher.RunLifetime(), Wait: time.Minute, Recheck: time.Minute}
	return dispatcher, db, org
}

func runMessage(t *testing.T, db *gorm.DB, id uuid.UUID) (string, string) {
	t.Helper()
	var row struct{ Status, StatusMessage string }
	require.NoError(t, db.Raw(`SELECT status, status_message FROM sandbox_runs WHERE id = ?`, id).Scan(&row).Error)
	return row.Status, row.StatusMessage
}

func TestDispatcherQueuesARunUntilItsOrganizationHasRoom(t *testing.T) {
	executor := &memoryExecutor{}
	dispatcher, db, org := newBudgetedDispatcher(t, executor)
	ctx := context.Background()
	_, err := dispatcher.Admission.Budgets.Set(ctx, org, nil, budget.Budget{Resource: budget.CPU, Kind: budget.Concurrent, Amount: 2})
	require.NoError(t, err)
	holding, err := dispatcher.Admission.Enter(ctx, org, Demand{Size: substrate.Size{CPUMillicores: 2000, MemoryBytes: 4 << 30}})
	require.NoError(t, err)
	var streamed bytes.Buffer

	run, err := dispatcher.Start(ctx, tenant.Scope{OrgID: org}, RunSpec{Kind: "lint"}, &streamed)
	require.NoError(t, err, "a run that must wait for room isn't refused")
	status, message := runMessage(t, db, run.ID)
	assert.Equal(t, "queued", status)
	assert.Equal(t, "queued: this organization's runs hold 2 of its 2 concurrent cores, and no run is ahead of this one", message)
	assert.Contains(t, streamed.String(), message+"\n", "the caller is told the run waits, and why")
	assert.Empty(t, executor.submitted, "the job isn't submitted while it waits")

	holding.Release()
	_, err = run.Wait(ctx)
	require.NoError(t, err)
	require.Len(t, executor.submitted, 1)
	status, message = runMessage(t, db, run.ID)
	assert.Equal(t, "succeeded", status)
	assert.Empty(t, message)
	assert.Contains(t, streamed.String(), "started after waiting for room\n")
	_, err = VerifyRunToken(VerifyRunTokenOptions{Key: dispatcher.TokenKey, Token: executor.submitted[0].SecretEnv["GAVEL_RUN_TOKEN"], Now: time.Now().Add(44 * time.Minute)})
	require.NoError(t, err, "the run's token is signed when it leaves the line, so waiting uses none of its lifetime")
}

func TestDispatcherRefusesARunItsBudgetsHaveNoRoomFor(t *testing.T) {
	executor := &memoryExecutor{}
	dispatcher, db, org := newBudgetedDispatcher(t, executor)
	ctx := context.Background()
	_, err := dispatcher.Admission.Budgets.Set(ctx, org, nil, budget.Budget{Resource: budget.CPU, Kind: budget.Concurrent, Amount: 1})
	require.NoError(t, err)

	run, err := dispatcher.Start(ctx, tenant.Scope{OrgID: org}, RunSpec{Kind: "lint"}, nil)
	require.ErrorIs(t, err, ErrBudgetUsedUp)
	assert.Contains(t, err.Error(), "a run of 2 cores can never start under this organization's concurrent cpu budget of 1 core")
	status, message := runMessage(t, db, run.ID)
	assert.Equal(t, "failed", status)
	assert.Contains(t, message, "can never start", "the run's record says why it didn't run")
	assert.Empty(t, executor.submitted)

	_, err = dispatcher.RecordRun(ctx, uuid.New(), tenant.Scope{OrgID: org}, RunSpec{Kind: "agent"})
	require.ErrorIs(t, err, ErrBudgetUsedUp, "an agent run is refused too")
}

func TestDispatcherFailsAQueuedRunThatWaitsTooLong(t *testing.T) {
	executor := &memoryExecutor{}
	dispatcher, db, org := newBudgetedDispatcher(t, executor)
	dispatcher.Admission.Wait = 50 * time.Millisecond
	ctx := context.Background()
	_, err := dispatcher.Admission.Budgets.Set(ctx, org, nil, budget.Budget{Resource: budget.CPU, Kind: budget.Concurrent, Amount: 2})
	require.NoError(t, err)
	holding, err := dispatcher.Admission.Enter(ctx, org, Demand{Size: substrate.Size{CPUMillicores: 2000, MemoryBytes: 4 << 30}})
	require.NoError(t, err)
	defer holding.Release()

	run, err := dispatcher.Start(ctx, tenant.Scope{OrgID: org}, RunSpec{Kind: "lint"}, nil)
	require.NoError(t, err)
	_, err = run.Wait(ctx)
	require.ErrorIs(t, err, ErrQueueTimeout)
	status, message := runMessage(t, db, run.ID)
	assert.Equal(t, "failed", status)
	assert.Contains(t, message, "waited 50ms for room and gave up")
	assert.Empty(t, executor.submitted)
}

func TestCancellingAQueuedRunTakesItOutOfLine(t *testing.T) {
	executor := &memoryExecutor{}
	dispatcher, db, org := newBudgetedDispatcher(t, executor)
	ctx := context.Background()
	_, err := dispatcher.Admission.Budgets.Set(ctx, org, nil, budget.Budget{Resource: budget.CPU, Kind: budget.Concurrent, Amount: 2})
	require.NoError(t, err)
	holding, err := dispatcher.Admission.Enter(ctx, org, Demand{Size: substrate.Size{CPUMillicores: 2000, MemoryBytes: 4 << 30}})
	require.NoError(t, err)

	run, err := dispatcher.Start(ctx, tenant.Scope{OrgID: org}, RunSpec{Kind: "lint"}, nil)
	require.NoError(t, err)
	require.NoError(t, run.Cancel(ctx))
	_, err = run.Wait(ctx)
	require.ErrorIs(t, err, context.Canceled)
	status, message := runMessage(t, db, run.ID)
	assert.Equal(t, "cancelled", status)
	assert.Equal(t, "cancelled while it waited for room", message)
	holding.Release()
	assert.Empty(t, executor.submitted, "a cancelled run never starts")
}

// submittingExecutor calls submitting with each job it is given, before the job has a handle.
type submittingExecutor struct {
	memoryExecutor
	submitting func()
}

func (e *submittingExecutor) Submit(ctx context.Context, job Job) (Handle, error) {
	e.submitting()
	return e.memoryExecutor.Submit(ctx, job)
}

func TestCancellingARunWhileItsJobIsSubmittedStopsTheJob(t *testing.T) {
	executor := &submittingExecutor{}
	dispatcher, _, org := newBudgetedDispatcher(t, executor)
	ctx := context.Background()
	_, err := dispatcher.Admission.Budgets.Set(ctx, org, nil, budget.Budget{Resource: budget.CPU, Kind: budget.Concurrent, Amount: 2})
	require.NoError(t, err)
	holding, err := dispatcher.Admission.Enter(ctx, org, Demand{Size: substrate.Size{CPUMillicores: 2000, MemoryBytes: 4 << 30}})
	require.NoError(t, err)

	var run *Run
	executor.submitting = func() { assert.NoError(t, run.Cancel(ctx)) }
	run, err = dispatcher.Start(ctx, tenant.Scope{OrgID: org}, RunSpec{Kind: "lint"}, nil)
	require.NoError(t, err)
	holding.Release()
	_, err = run.Wait(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"memory-" + run.ID.String()}, executor.cancelled)
}

func TestAnAgentRunWaitsForRoomWritingWhyToItsLog(t *testing.T) {
	dispatcher, db, org := newBudgetedDispatcher(t, &memoryExecutor{})
	ctx := context.Background()
	_, err := dispatcher.Admission.Budgets.Set(ctx, org, nil, budget.Budget{Resource: budget.Memory, Kind: budget.Concurrent, Amount: 4})
	require.NoError(t, err)
	holding, err := dispatcher.Admission.Enter(ctx, org, Demand{Size: substrate.Size{CPUMillicores: 2000, MemoryBytes: 4 << 30}})
	require.NoError(t, err)
	id := uuid.New()
	recorded := make(chan *RecordedRun)
	go func() {
		run, err := dispatcher.RecordRun(ctx, id, tenant.Scope{OrgID: org}, RunSpec{Kind: "agent"})
		assert.NoError(t, err)
		recorded <- run
	}()

	// The run is recorded as queued, then why it waits.
	require.Eventually(t, func() bool {
		status, message := runMessage(t, db, id)
		return status == "queued" && message != ""
	}, 5*time.Second, 10*time.Millisecond)
	_, message := runMessage(t, db, id)
	assert.Contains(t, message, "hold 4 of its 4 concurrent GiB")
	holding.Release()
	run := <-recorded
	status, message := runMessage(t, db, id)
	assert.Equal(t, "provisioning", status)
	assert.Empty(t, message)
	run.Finish(nil)

	stored, err := dispatcher.Logs(org).Read(ctx, "runs/"+id.String()+"/log.txt")
	require.NoError(t, err)
	defer stored.Close()
	data, err := io.ReadAll(stored)
	require.NoError(t, err)
	assert.Contains(t, string(data), "queued: this organization's runs hold 4 of its 4 concurrent GiB")
	assert.Contains(t, string(data), "started after waiting for room")
}

func TestFailQueuedRunsSaysServeRestartedWhileTheyWaited(t *testing.T) {
	dispatcher, db, _, org := newDispatcher(t, &memoryExecutor{})
	queued, running := uuid.New(), uuid.New()
	for id, status := range map[uuid.UUID]string{queued: "queued", running: "running"} {
		require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend) VALUES (?, ?, 'lint', ?, 'memory')`, id, org, status).Error)
	}

	failed, err := dispatcher.FailQueuedRuns(context.Background())
	require.NoError(t, err)
	assert.Equal(t, int64(1), failed)
	status, message := runMessage(t, db, queued)
	assert.Equal(t, "failed", status)
	assert.Equal(t, "serve restarted while the run waited for room", message)
	status, _ = runMessage(t, db, running)
	assert.Equal(t, "running", status)
}
