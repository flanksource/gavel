// Tests `gavel runner run-task`, gavel's program in a substrate environment: it rebuilds gavel's
// hooks from the run's host data and runs the step with them, as a local step runs.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	captainai "github.com/flanksource/captain/pkg/ai"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/promptrun"
	"github.com/flanksource/captain/pkg/promptrun/remoterun"
	"github.com/flanksource/captain/pkg/sandbox/substraterun"
	"github.com/flanksource/gavel/commitauthor"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/sandbox/runclient"
	"github.com/flanksource/gavel/todos/lifecycle"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// substrateTaskDir is a run's directory as the substrate sandbox leaves it in an environment:
// the caller's checkout in the workspace bundle, and the task, carrying hooks as host data.
func substrateTaskDir(t *testing.T, hooks lifecycle.RunHooks) string {
	t.Helper()
	return substrateTaskDirFor(t, func(string, string) lifecycle.RunHooks { return hooks })
}

// substrateTaskDirFor is substrateTaskDir with the hooks hooksFor gives for the caller's checkout
// repo at commit head.
func substrateTaskDirFor(t *testing.T, hooksFor func(repo, head string) lifecycle.RunHooks) string {
	t.Helper()
	// The task sets the run's git identity in the process environment; the test gives it back.
	for _, name := range []string{"GIT_AUTHOR_NAME", "GIT_AUTHOR_EMAIL", "GIT_COMMITTER_NAME", "GIT_COMMITTER_EMAIL"} {
		t.Setenv(name, os.Getenv(name))
	}
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q")
	gitIn(t, repo, "commit", "-q", "--allow-empty", "-m", "first")
	hooks := hooksFor(repo, gitIn(t, repo, "rev-parse", "HEAD"))
	const ref = "refs/captain/substrate/0123456789ab"
	gitIn(t, repo, "update-ref", ref, "HEAD")
	dir := t.TempDir()
	gitIn(t, repo, "bundle", "create", "-q", filepath.Join(dir, substraterun.WorkspaceBundle), ref)

	spec := api.Spec{Model: api.Model{Name: "claude-sonnet-5", Provider: api.Anthropic, Mode: api.ModeAgent}, Prompt: api.Prompt{User: "fix the build"}}
	spec.SetCwd(repo)
	host, err := json.Marshal(hooks)
	require.NoError(t, err)
	job := remoterun.JobFor(promptrun.Input{Resolved: api.ResolvedSpec{Spec: spec}, Timeout: time.Minute}, host)
	job.Root = repo
	task, err := json.Marshal(substraterun.Task{Job: job, Ref: ref})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, substraterun.TaskFile), task, 0o644))
	return dir
}

// outboxMessages are the messages the run in dir sends, read from its outbox as the substrate
// sandbox reads them, by the segments stdout, the run's output, notes.
func outboxMessages(t *testing.T, dir string, stdout io.Reader) io.Reader {
	t.Helper()
	read := func(_ context.Context, path string) (io.ReadCloser, error) { return os.Open(path) }
	messages := remoterun.Messages(t.Context(), stdout, filepath.Join(dir, substraterun.OutboxDir), read, 64<<20)
	t.Cleanup(func() { _ = messages.Close() })
	return messages
}

// recordingAgent answers every turn with done, and keeps the request it was sent.
type recordingAgent struct{ sent chan api.Spec }

func (a recordingAgent) GetModel() string        { return "claude-sonnet-5" }
func (a recordingAgent) GetRuntime() api.Runtime { return api.RuntimeOf(api.Anthropic, api.ModeAgent) }
func (a recordingAgent) Execute(context.Context, api.Spec) (*api.Response, error) {
	return nil, fmt.Errorf("the recording agent only streams")
}
func (a recordingAgent) ExecuteStream(_ context.Context, req api.Spec) (<-chan captainai.Event, error) {
	a.sent <- req
	ch := make(chan captainai.Event, 2)
	ch <- captainai.Event{Kind: captainai.EventText, Text: "done"}
	ch <- captainai.Event{Kind: captainai.EventResult, Success: true}
	close(ch)
	return ch, nil
}

func TestRunTaskRunsTheStepWithGavelsHooks(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := substrateTaskDir(t, lifecycle.RunHooks{
		Env:    map[string]string{"GAVEL_ISSUE_ID": "todo-1"},
		Labels: map[string]string{"todo": "todo-1"},
	})
	agent := recordingAgent{sent: make(chan api.Spec, 1)}
	stdoutR, stdoutW := io.Pipe()
	stdinR, stdinW := io.Pipe()
	ran := make(chan error, 1)
	go func() {
		ran <- runnerRunTask(context.Background(), runTaskOptions{Dir: dir, Agent: agent}, stdoutW, stdinR)
		_ = stdoutW.Close()
	}()
	var started []api.Spec
	result, err := remoterun.Relay(t.Context(), promptrun.Input{}, func(spec api.Spec) error {
		started = append(started, spec)
		return nil
	}, nil, outboxMessages(t, dir, stdoutR), stdinW)
	_ = stdinW.Close()
	require.NoError(t, err)
	require.NoError(t, <-ran)

	assert.Equal(t, "done", result.Response.Text)
	require.Len(t, started, 1)
	assert.Equal(t, "todo-1", started[0].Labels["todo"], "gavel's labels hook ran in the environment")
	sent := <-agent.sent
	require.NotNil(t, sent.Setup)
	assert.Contains(t, sent.Setup.Env, "GAVEL_ISSUE_ID=todo-1", "and its run environment hook, whose variables the agent gets")
}

func TestRunTaskRefusesHostDataThatIsNotGavelsHooks(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	dir := substrateTaskDir(t, lifecycle.RunHooks{})
	task := filepath.Join(dir, substraterun.TaskFile)
	data, err := os.ReadFile(task)
	require.NoError(t, err)
	var decoded substraterun.Task
	require.NoError(t, json.Unmarshal(data, &decoded))
	decoded.Job.Host = json.RawMessage(`["not", "hooks"]`)
	data, err = json.Marshal(decoded)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(task, data, 0o644))

	stdoutR, stdoutW := io.Pipe()
	stdinR, stdinW := io.Pipe()
	ran := make(chan error, 1)
	go func() {
		ran <- runnerRunTask(context.Background(), runTaskOptions{Dir: dir, Agent: scriptedRunnerAgent{text: "done"}}, stdoutW, stdinR)
		_ = stdoutW.Close()
	}()
	_, err = remoterun.Relay(t.Context(), promptrun.Input{}, func(api.Spec) error { return nil }, nil, outboxMessages(t, dir, stdoutR), stdinW)
	_ = stdinW.Close()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "decode gavel's hooks from the run's host data: ")
	require.Error(t, <-ran)
}

func TestRunTaskReachesTheStepsPRThroughItsCaller(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var head string
	dir := substrateTaskDirFor(t, func(repo, sha string) lifecycle.RunHooks {
		head = sha
		return lifecycle.RunHooks{PR: &lifecycle.PRHooks{
			URL: "https://github.com/acme/app/pull/7", Number: 7, WorkDir: repo,
			Target: provider.RunTarget{RepositoryURL: "https://github.com/acme/app.git", Branch: "topic", HeadSHA: sha},
		}}
	})
	// The caller's run API, as serve's answers a run's PR endpoints.
	var asked []string
	runAPI := http.NewServeMux()
	runAPI.HandleFunc("GET /api/runs/run-1/pr/status", func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, "status")
		_ = json.NewEncoder(w).Encode(model.StatusSnapshot{PR: &model.PRInfo{
			State: "OPEN", HeadRefOID: head, HeadRefName: "topic", HeadRepositoryURL: "https://github.com/acme/app.git",
		}})
	})
	runAPI.HandleFunc("GET /api/runs/run-1/pr/head", func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, "head")
		_ = json.NewEncoder(w).Encode(map[string]string{"sha": head})
	})
	stdoutR, stdoutW := io.Pipe()
	stdinR, stdinW := io.Pipe()
	ran := make(chan error, 1)
	go func() {
		ran <- runnerRunTask(context.Background(), runTaskOptions{Dir: dir, Agent: scriptedRunnerAgent{text: "done"}}, stdoutW, stdinR)
		_ = stdoutW.Close()
	}()
	in := promptrun.Input{HostCalls: map[string]func(context.Context, json.RawMessage) (json.RawMessage, error){
		runclient.HostCallName: runclient.AnswerHostCall(runAPI, "run-1", "run-token", runclient.PRReach),
	}}
	_, err := remoterun.Relay(t.Context(), in, func(api.Spec) error { return nil }, nil, outboxMessages(t, dir, stdoutR), stdinW)
	_ = stdinW.Close()
	require.NoError(t, err)
	require.NoError(t, <-ran)
	assert.Equal(t, []string{"status", "head"}, asked, "the PR hook read its PR through the caller, holding no credentials")
	assert.False(t, provider.InJob(), "the process's run API is the run's alone")
}

// runAPIAgent stands for a process the run starts: it asks the run's spec through the run API its
// environment names, as `gavel runner exec` under the bash model does, and answers with it. It
// keeps the socket it was named.
type runAPIAgent struct{ socket *string }

func (runAPIAgent) GetModel() string        { return "claude-sonnet-5" }
func (runAPIAgent) GetRuntime() api.Runtime { return api.RuntimeOf(api.Anthropic, api.ModeAgent) }
func (runAPIAgent) Execute(context.Context, api.Spec) (*api.Response, error) {
	return nil, fmt.Errorf("the run API agent only streams")
}
func (a runAPIAgent) ExecuteStream(ctx context.Context, _ api.Spec) (<-chan captainai.Event, error) {
	ch := make(chan captainai.Event, 2)
	defer close(ch)
	*a.socket = os.Getenv(runclient.SocketEnv)
	client, err := runclient.FromEnv(os.Getenv)
	if err != nil {
		ch <- captainai.Event{Kind: captainai.EventError, Error: err.Error()}
		return ch, nil
	}
	resp, err := client.Do(ctx, http.MethodGet, "spec", nil)
	if err != nil {
		ch <- captainai.Event{Kind: captainai.EventError, Error: err.Error()}
		return ch, nil
	}
	defer resp.Body.Close()
	spec, _ := io.ReadAll(resp.Body)
	ch <- captainai.Event{Kind: captainai.EventText, Text: string(spec)}
	ch <- captainai.Event{Kind: captainai.EventResult, Success: true}
	return ch, nil
}

// A hosted run's environment names no run: what the run starts reaches the run API through the
// socket alone.
func TestRunTaskServesTheRunAPIToWhatRunsUnderIt(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("GAVEL_RUN_ID", "")
	t.Setenv(runclient.SocketEnv, "")
	dir := substrateTaskDir(t, lifecycle.RunHooks{})
	var socket string
	// The caller's run API, as serve answers a job's spec.
	runAPI := http.NewServeMux()
	runAPI.HandleFunc("GET /api/runs/run-1/spec", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer run-token", r.Header.Get("Authorization"))
		_, _ = io.WriteString(w, `{"kind":"test"}`)
	})
	stdoutR, stdoutW := io.Pipe()
	stdinR, stdinW := io.Pipe()
	ran := make(chan error, 1)
	go func() {
		ran <- runnerRunTask(context.Background(), runTaskOptions{Dir: dir, Agent: runAPIAgent{socket: &socket}}, stdoutW, stdinR)
		_ = stdoutW.Close()
	}()
	in := promptrun.Input{HostCalls: map[string]func(context.Context, json.RawMessage) (json.RawMessage, error){
		runclient.HostCallName: runclient.AnswerHostCall(runAPI, "run-1", "run-token", runclient.JobReach),
	}}
	result, err := remoterun.Relay(t.Context(), in, func(api.Spec) error { return nil }, nil, outboxMessages(t, dir, stdoutR), stdinW)
	_ = stdinW.Close()
	require.NoError(t, err)
	require.NoError(t, <-ran)
	assert.JSONEq(t, `{"kind":"test"}`, result.Response.Text, "what the run started reached the caller's run API, holding no token")
	require.NotEmpty(t, socket)
	_, err = os.Stat(filepath.Dir(socket))
	assert.True(t, os.IsNotExist(err), "the socket is gone once the run ends")
	assert.Empty(t, os.Getenv(runclient.SocketEnv), "and no longer named")
}

// runAPIChildEnv makes TestRunAPIChildReadsItsPR act as a process a hosted run starts.
const runAPIChildEnv = "GAVEL_TEST_RUN_API_CHILD"

// TestRunAPIChildReadsItsPR is a process a hosted run starts, such as its verification's
// `gavel pr status`: it reads the run's PR as gavel's PR client does, which fails without a run API.
func TestRunAPIChildReadsItsPR(t *testing.T) {
	if os.Getenv(runAPIChildEnv) == "" {
		t.Skip("runs only as a process a run starts")
	}
	client, err := provider.Resolve(provider.Options{Repo: "acme/app"})
	require.NoError(t, err)
	_, err = client.Status(t.Context(), 7, model.StatusOptions{Threads: true})
	require.NoError(t, err)
}

// A hosted run's verification, a process Captain starts in the environment, reads the run's PR
// through the caller, with neither a GitHub token nor a run id in the environment.
func TestRunTaskVerificationReadsThePRThroughTheCaller(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("GAVEL_RUN_ID", "")
	t.Setenv("GITHUB_TOKEN", "")
	t.Setenv("GH_TOKEN", "")
	t.Setenv(runclient.SocketEnv, "")
	t.Setenv(runAPIChildEnv, "1")
	exe, err := os.Executable()
	require.NoError(t, err)
	dir := substrateTaskDir(t, lifecycle.RunHooks{})
	task := filepath.Join(dir, substraterun.TaskFile)
	data, err := os.ReadFile(task)
	require.NoError(t, err)
	var decoded substraterun.Task
	require.NoError(t, json.Unmarshal(data, &decoded))
	decoded.Job.Resolved.Spec.Workflow = &api.Workflow{Verify: &api.Verify{
		Commands: []string{fmt.Sprintf("'%s' -test.run '^TestRunAPIChildReadsItsPR$' -test.count=1", exe)},
	}}
	data, err = json.Marshal(decoded)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(task, data, 0o644))

	// The caller's run API, as serve answers a run's PR endpoints.
	asked := 0
	runAPI := http.NewServeMux()
	runAPI.HandleFunc("GET /api/runs/run-1/pr/status", func(w http.ResponseWriter, r *http.Request) {
		asked++
		assert.Equal(t, "7", r.URL.Query().Get("number"))
		_ = json.NewEncoder(w).Encode(model.StatusSnapshot{PR: &model.PRInfo{State: "OPEN"}})
	})
	stdoutR, stdoutW := io.Pipe()
	stdinR, stdinW := io.Pipe()
	ran := make(chan error, 1)
	go func() {
		ran <- runnerRunTask(context.Background(), runTaskOptions{Dir: dir, Agent: scriptedRunnerAgent{text: "done"}}, stdoutW, stdinR)
		_ = stdoutW.Close()
	}()
	in := promptrun.Input{HostCalls: map[string]func(context.Context, json.RawMessage) (json.RawMessage, error){
		runclient.HostCallName: runclient.AnswerHostCall(runAPI, "run-1", "run-token", runclient.PRReach),
	}}
	result, err := remoterun.Relay(t.Context(), in, func(api.Spec) error { return nil }, nil, outboxMessages(t, dir, stdoutR), stdinW)
	_ = stdinW.Close()
	require.NoError(t, err)
	require.NoError(t, <-ran)
	require.NotNil(t, result.Report, "the run's verification ran")
	assert.True(t, result.Passed, "the verification read the PR: %+v", result.Report)
	assert.Equal(t, 1, asked, "through the caller's run API")
}

// The environment has no saved Captain settings, so the run's own model writes its commit
// messages when the repository's .gavel.yaml names none; the organization's key covers it.
func TestRunTaskCommitsWithTheRunsModel(t *testing.T) {
	model := api.Model{Name: "claude-sonnet-5", Provider: api.Anthropic, Mode: api.ModeAgent, Effort: api.EffortHigh}
	assert.Equal(t, "agent:claude-sonnet-5", commitModel(model), "a commit message needs no reasoning effort")
	assert.Equal(t, "claude-sonnet-5", commitModel(api.Model{Name: "claude-sonnet-5"}))
}

// gitIdentityAgent answers every turn with done, keeping the git identity its environment has,
// as git run by the agent, gavel's commit hook or Captain's squash would see it.
type gitIdentityAgent struct{ seen map[string]string }

func (gitIdentityAgent) GetModel() string        { return "claude-sonnet-5" }
func (gitIdentityAgent) GetRuntime() api.Runtime { return api.RuntimeOf(api.Anthropic, api.ModeAgent) }
func (gitIdentityAgent) Execute(context.Context, api.Spec) (*api.Response, error) {
	return nil, fmt.Errorf("the git identity agent only streams")
}
func (a gitIdentityAgent) ExecuteStream(context.Context, api.Spec) (<-chan captainai.Event, error) {
	for _, name := range []string{"GIT_AUTHOR_NAME", "GIT_AUTHOR_EMAIL", "GIT_COMMITTER_NAME", "GIT_COMMITTER_EMAIL"} {
		a.seen[name] = os.Getenv(name)
	}
	ch := make(chan captainai.Event, 2)
	ch <- captainai.Event{Kind: captainai.EventText, Text: "done"}
	ch <- captainai.Event{Kind: captainai.EventResult, Success: true}
	close(ch)
	return ch, nil
}

// runTaskSeeingGitIdentity runs a task with hooks and returns the git identity its run saw.
func runTaskSeeingGitIdentity(t *testing.T, hooks lifecycle.RunHooks) map[string]string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	dir := substrateTaskDir(t, hooks)
	agent := gitIdentityAgent{seen: map[string]string{}}
	stdoutR, stdoutW := io.Pipe()
	stdinR, stdinW := io.Pipe()
	ran := make(chan error, 1)
	go func() {
		ran <- runnerRunTask(context.Background(), runTaskOptions{Dir: dir, Agent: agent}, stdoutW, stdinR)
		_ = stdoutW.Close()
	}()
	_, err := remoterun.Relay(t.Context(), promptrun.Input{}, func(api.Spec) error { return nil }, nil, outboxMessages(t, dir, stdoutR), stdinW)
	_ = stdinW.Close()
	require.NoError(t, err)
	require.NoError(t, <-ran)
	return agent.seen
}

func TestRunTaskCommitsAsTheUserWhoStartedTheRunWithGavelCommitting(t *testing.T) {
	seen := runTaskSeeingGitIdentity(t, lifecycle.RunHooks{Author: &commitauthor.Author{Name: "ada", Email: "42+ada@users.noreply.github.com"}})
	assert.Equal(t, map[string]string{
		"GIT_AUTHOR_NAME": "ada", "GIT_AUTHOR_EMAIL": "42+ada@users.noreply.github.com",
		"GIT_COMMITTER_NAME": "gavel", "GIT_COMMITTER_EMAIL": "gavel@flanksource.com",
	}, seen)
}

// The environment's image sets no git identity, so without a known author gavel is the author.
func TestRunTaskCommitsAsGavelWithoutAnAuthor(t *testing.T) {
	seen := runTaskSeeingGitIdentity(t, lifecycle.RunHooks{})
	assert.Equal(t, map[string]string{
		"GIT_AUTHOR_NAME": "gavel", "GIT_AUTHOR_EMAIL": "gavel@flanksource.com",
		"GIT_COMMITTER_NAME": "gavel", "GIT_COMMITTER_EMAIL": "gavel@flanksource.com",
	}, seen)
}
