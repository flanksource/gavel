package testui_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	commonsContext "github.com/flanksource/commons/context"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/utils"
)

func newTestServer(t *testing.T) (*testui.Server, http.Handler) {
	t.Helper()
	srv := testui.NewServer()
	return srv, srv.Handler()
}

func doRequest(t *testing.T, handler http.Handler, method, path string, body io.Reader) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, body)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	return rr
}

func doHTMLRequest(t *testing.T, handler http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	req.Header.Set("Accept", "text/html")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)
	return rr
}

func TestSnapshotIncludesLint(t *testing.T) {
	srv, handler := newTestServer(t)
	msg := "unused var"
	srv.SetLintResults([]*linters.LinterResult{{
		Linter:  "golangci-lint",
		Success: false,
		Violations: []models.Violation{{
			File: "foo.go", Line: 12, Severity: models.SeverityError, Message: &msg,
		}},
	}})

	var snap testui.Snapshot
	resp := doRequest(t, handler, http.MethodGet, "/api/tests", nil)
	if err := json.NewDecoder(resp.Body).Decode(&snap); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !snap.Status.LintRun {
		t.Errorf("lint_run = false, want true")
	}
	if len(snap.Lint) != 1 || len(snap.Lint[0].Violations) != 1 {
		t.Errorf("unexpected lint payload: %+v", snap.Lint)
	}
}

func TestSnapshotIncludesRunMetadata(t *testing.T) {
	srv, handler := newTestServer(t)
	srv.BeginRun("rerun")
	srv.MarkDone()

	var snap testui.Snapshot
	resp := doRequest(t, handler, http.MethodGet, "/api/tests", nil)
	if err := json.NewDecoder(resp.Body).Decode(&snap); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if snap.Metadata == nil {
		t.Fatalf("metadata missing")
	}
	if snap.Metadata.Sequence != 1 {
		t.Fatalf("sequence = %d, want 1", snap.Metadata.Sequence)
	}
	if snap.Metadata.Kind != "rerun" {
		t.Fatalf("kind = %q, want rerun", snap.Metadata.Kind)
	}
	if snap.Metadata.Started.IsZero() || snap.Metadata.Ended.IsZero() {
		t.Fatalf("run timestamps missing: %+v", snap.Metadata)
	}
	if snap.Status.Running {
		t.Fatalf("snapshot should be done")
	}
}

// A rerun streams its whole tree so far on every update; the step it replaced
// is kept as one earlier attempt however many updates the rerun sends.
func TestStreamRerunFromKeepsOneReplacedAttemptPerRerun(t *testing.T) {
	srv, _ := newTestServer(t)
	srv.SetResults([]parsers.Test{{Framework: parsers.Fixture, Name: "stage", Failed: true, Message: "first try"}})
	updates := make(chan []parsers.Test, 3)
	updates <- []parsers.Test{{Framework: parsers.Fixture, Name: "stage", Pending: true}}
	updates <- []parsers.Test{{Framework: parsers.Fixture, Name: "stage", Running: true}}
	updates <- []parsers.Test{{Framework: parsers.Fixture, Name: "stage", Passed: true, Message: "second try"}}
	close(updates)

	srv.StreamRerunFrom(updates)
	deadline := time.Now().Add(5 * time.Second)
	stage := srv.Snapshot().Tests[0]
	for !stage.Passed || !srv.Done() {
		if time.Now().After(deadline) {
			t.Fatalf("rerun stream did not finish: %+v", stage)
		}
		time.Sleep(10 * time.Millisecond)
		stage = srv.Snapshot().Tests[0]
	}

	got := []any{stage.Passed, stage.Message, len(stage.Attempts), stage.Attempts[0].Failed, stage.Attempts[0].Message}
	if want := []any{true, "second try", 1, true, "first try"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("stage = %v, want %v", got, want)
	}
}

func TestStreamRerunKeepsPackageInterruptionUntilFinalResults(t *testing.T) {
	srv, _ := newTestServer(t)
	const pkg = "./web"
	marker := parsers.Test{
		Name: "vitest Interrupted", Framework: parsers.Vitest, PackagePath: pkg,
		Failed: true, PackageInterruption: true, Interruption: "host-swapping",
	}
	passed := parsers.Test{Name: "first test", Framework: parsers.Vitest, PackagePath: pkg, Passed: true}
	srv.SetResults([]parsers.Test{marker})
	updates := make(chan []parsers.Test, 1)
	final := []parsers.Test{{Name: "example.test.ts", Children: []parsers.Test{passed}}}
	updates <- final
	close(updates)

	select {
	case <-srv.StreamRerunFrom(updates):
	case <-time.After(5 * time.Second):
		t.Fatal("rerun stream did not finish")
	}
	if got := srv.Snapshot().Tests; !reflect.DeepEqual(got, append([]parsers.Test{marker}, final...)) {
		t.Fatalf("rerun stream dropped the marker: %+v", got)
	}
	srv.ClearCompletedPackageInterruptions(final, "/workspace")
	if got := srv.Snapshot().Tests; !reflect.DeepEqual(got, final) {
		t.Fatalf("completed package still shows the interruption: %+v", got)
	}
}

func TestRerunRequiresPOST(t *testing.T) {
	_, handler := newTestServer(t)
	resp := doRequest(t, handler, http.MethodGet, "/api/rerun", nil)
	if resp.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", resp.Code)
	}
}

func TestRerunWithoutHandlerReturns501(t *testing.T) {
	_, handler := newTestServer(t)
	resp := doRequest(t, handler, http.MethodPost, "/api/rerun", strings.NewReader(`{}`))
	if resp.Code != http.StatusNotImplemented {
		t.Errorf("status = %d, want 501", resp.Code)
	}
}

func TestRerunBadJSON(t *testing.T) {
	srv, handler := newTestServer(t)
	srv.SetRerunFunc(func(testui.RerunRequest, *testui.RerunOutputBuffer) error { return nil })

	resp := doRequest(t, handler, http.MethodPost, "/api/rerun", strings.NewReader(`not json`))
	if resp.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", resp.Code)
	}
}

func TestRerunStreamCarriesTheCommandsRun(t *testing.T) {
	srv, handler := newTestServer(t)
	argv := []string{"go", "test", "-run", "^TestX$", "./pkg/foo"}
	srv.SetRerunFunc(func(_ testui.RerunRequest, output *testui.RerunOutputBuffer) error {
		utils.AnnounceCommand(output.StdoutWriter(), "/my repo", argv)
		_, err := output.StdoutWriter().Write([]byte("ok\n"))
		return err
	})
	body, _ := json.Marshal(testui.RerunRequest{PackagePaths: []string{"./pkg/foo"}, TestName: "TestX", Framework: "go"})
	if resp := doRequest(t, handler, http.MethodPost, "/api/rerun", bytes.NewReader(body)); resp.Code != http.StatusAccepted {
		t.Fatalf("rerun status = %d, want 202: %s", resp.Code, resp.Body.String())
	}

	stream := doRequest(t, handler, http.MethodGet, "/api/rerun/stream", nil)
	first, _, _ := strings.Cut(strings.TrimPrefix(stream.Body.String(), "data: "), "\n\n")
	var frame struct {
		Commands []testui.RerunCommand `json:"commands"`
		Lines    []testui.OutputLine   `json:"lines"`
		Status   string                `json:"status"`
	}
	if err := json.Unmarshal([]byte(first), &frame); err != nil {
		t.Fatalf("decode first frame %q: %v", first, err)
	}
	want := []testui.RerunCommand{{
		Cwd: "/my repo", Argv: argv,
		Line:  "go test -run '^TestX$' ./pkg/foo",
		Shell: "cd '/my repo' && go test -run '^TestX$' ./pkg/foo",
	}}
	if !reflect.DeepEqual(frame.Commands, want) {
		t.Errorf("commands = %+v, want %+v", frame.Commands, want)
	}
	wantLines := []testui.OutputLine{{Text: "▶ go test -run '^TestX$' ./pkg/foo\n", Stream: "stdout"}, {Text: "ok\n", Stream: "stdout"}}
	if frame.Status != "success" || !reflect.DeepEqual(frame.Lines, wantLines) {
		t.Errorf("frame = %+v, want status success and lines %+v", frame, wantLines)
	}
}

func TestRerunSuccessAndPayload(t *testing.T) {
	srv, handler := newTestServer(t)
	var got testui.RerunRequest
	srv.SetRerunFunc(func(req testui.RerunRequest, _ *testui.RerunOutputBuffer) error {
		got = req
		return nil
	})

	body, _ := json.Marshal(testui.RerunRequest{
		PackagePaths: []string{"./pkg/foo"},
		TestName:     "TestX",
		Suite:        []string{"Outer", "Inner"},
		Framework:    "ginkgo",
	})
	resp := doRequest(t, handler, http.MethodPost, "/api/rerun", bytes.NewReader(body))
	if resp.Code != http.StatusAccepted {
		t.Errorf("status = %d, want 202", resp.Code)
	}
	if got.TestName != "TestX" || got.Framework != "ginkgo" || len(got.Suite) != 2 {
		t.Errorf("rerun callback received %+v", got)
	}
}

func TestRerunFromFixtureStepPayload(t *testing.T) {
	srv, handler := newTestServer(t)
	srv.SetGitRoot("/workspace")
	var got testui.RerunRequest
	srv.SetRerunFunc(func(req testui.RerunRequest, _ *testui.RerunOutputBuffer) error {
		got = req
		return nil
	})
	const fixture, step = "checks/purge.fixture.yaml", "stage"

	body := `{"fixture":"` + fixture + `","from_step":"` + step + `","work_dir":"/workspace"}`
	resp := doRequest(t, handler, http.MethodPost, "/api/rerun", strings.NewReader(body))

	if resp.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want 202: %s", resp.Code, resp.Body.String())
	}
	want := testui.RerunRequest{Fixture: fixture, FromStep: step, WorkDir: "/workspace"}
	if got.Fixture != want.Fixture || got.FromStep != want.FromStep || got.WorkDir != want.WorkDir {
		t.Errorf("rerun callback received %+v, want %+v", got, want)
	}
}

func TestRerunRefusalReturns400WithReason(t *testing.T) {
	srv, handler := newTestServer(t)
	const reason = `step "stage" was not in the last run of purge.fixture.yaml`
	srv.SetRerunFunc(func(testui.RerunRequest, *testui.RerunOutputBuffer) error {
		return testui.BadRerunRequest{Reason: reason}
	})

	resp := doRequest(t, handler, http.MethodPost, "/api/rerun", strings.NewReader(`{"fixture":"purge.fixture.yaml","from_step":"stage"}`))

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.Code)
	}
	if got := strings.TrimSpace(resp.Body.String()); got != reason {
		t.Errorf("body = %q, want %q", got, reason)
	}
}

func TestRerunConcurrentReturns409(t *testing.T) {
	srv, handler := newTestServer(t)
	release := make(chan struct{})
	started := make(chan struct{})
	var firstStarted atomic.Bool
	srv.SetRerunFunc(func(testui.RerunRequest, *testui.RerunOutputBuffer) error {
		if firstStarted.CompareAndSwap(false, true) {
			close(started)
			<-release
		}
		return nil
	})

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = doRequest(t, handler, http.MethodPost, "/api/rerun", strings.NewReader(`{}`))
	}()

	<-started
	resp := doRequest(t, handler, http.MethodPost, "/api/rerun", strings.NewReader(`{}`))
	if resp.Code != http.StatusConflict {
		t.Errorf("second status = %d, want 409", resp.Code)
	}

	close(release)
	wg.Wait()
}

func TestLintIgnoreUsesRequestWorkDirForCrossRepoResults(t *testing.T) {
	srv, handler := newTestServer(t)

	repoA := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repoA, ".git"), 0o755); err != nil {
		t.Fatalf("create repoA .git: %v", err)
	}
	moduleA := filepath.Join(repoA, "submodule")
	if err := os.MkdirAll(moduleA, 0o755); err != nil {
		t.Fatalf("create repoA submodule dir: %v", err)
	}

	repoB := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repoB, ".git"), 0o755); err != nil {
		t.Fatalf("create repoB .git: %v", err)
	}
	moduleB := filepath.Join(repoB, "submodule")
	if err := os.MkdirAll(moduleB, 0o755); err != nil {
		t.Fatalf("create repoB submodule dir: %v", err)
	}

	msg := "unused var"
	srv.SetLintResults([]*linters.LinterResult{
		{
			Linter:  "golangci-lint",
			WorkDir: moduleA,
			Success: false,
			Violations: []models.Violation{{
				File: "foo.go", Line: 12, Severity: models.SeverityError, Source: "golangci-lint", Message: &msg,
			}},
		},
		{
			Linter:  "golangci-lint",
			WorkDir: moduleB,
			Success: false,
			Violations: []models.Violation{{
				File: "foo.go", Line: 12, Severity: models.SeverityError, Source: "golangci-lint", Message: &msg,
			}},
		},
	})

	body, _ := json.Marshal(testui.IgnoreRequest{
		Source:  "golangci-lint",
		File:    "foo.go",
		WorkDir: moduleB,
	})
	resp := doRequest(t, handler, http.MethodPost, "/api/lint/ignore", bytes.NewReader(body))
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", resp.Code, resp.Body.String())
	}

	data, err := os.ReadFile(filepath.Join(repoB, ".gavel.yaml"))
	if err != nil {
		t.Fatalf("read repoB .gavel.yaml: %v", err)
	}
	if !strings.Contains(string(data), "source: golangci-lint") {
		t.Fatalf("expected ignore rule to be written to repoB, got:\n%s", string(data))
	}

	if _, err := os.Stat(filepath.Join(repoA, ".gavel.yaml")); !os.IsNotExist(err) {
		t.Fatalf("did not expect repoA .gavel.yaml to be written, stat err=%v", err)
	}
}

func TestLintIgnorePrefersNestedRepositoryResultRoot(t *testing.T) {
	srv, handler := newTestServer(t)

	parentRepo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(parentRepo, ".git"), 0o755); err != nil {
		t.Fatalf("create parent repo .git: %v", err)
	}
	nestedRepo := filepath.Join(parentRepo, "nested")
	if err := os.MkdirAll(filepath.Join(nestedRepo, ".git"), 0o755); err != nil {
		t.Fatalf("create nested repo .git: %v", err)
	}

	srv.SetGitRoot(parentRepo)
	srv.SetLintResults([]*linters.LinterResult{{
		Linter:  "golangci-lint",
		WorkDir: nestedRepo,
		Success: false,
	}})

	body, _ := json.Marshal(testui.IgnoreRequest{
		Source:  "golangci-lint",
		WorkDir: nestedRepo,
	})
	resp := doRequest(t, handler, http.MethodPost, "/api/lint/ignore", bytes.NewReader(body))
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", resp.Code, resp.Body.String())
	}

	if _, err := os.Stat(filepath.Join(nestedRepo, ".gavel.yaml")); err != nil {
		t.Fatalf("nested .gavel.yaml should be written: %v", err)
	}
	if _, err := os.Stat(filepath.Join(parentRepo, ".gavel.yaml")); !os.IsNotExist(err) {
		t.Fatalf("parent .gavel.yaml should not be written, stat err=%v", err)
	}
}

func TestLintIgnoreRejectsUnknownWorkDir(t *testing.T) {
	srv, handler := newTestServer(t)

	trustedRepo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(trustedRepo, ".git"), 0o755); err != nil {
		t.Fatalf("create trusted repo .git: %v", err)
	}
	outsideRepo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(outsideRepo, ".git"), 0o755); err != nil {
		t.Fatalf("create outside repo .git: %v", err)
	}

	srv.SetLintResults([]*linters.LinterResult{{
		Linter:  "golangci-lint",
		WorkDir: trustedRepo,
		Success: false,
	}})

	body, _ := json.Marshal(testui.IgnoreRequest{
		Source:  "golangci-lint",
		WorkDir: outsideRepo,
	})
	resp := doRequest(t, handler, http.MethodPost, "/api/lint/ignore", bytes.NewReader(body))
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", resp.Code, resp.Body.String())
	}
	if _, err := os.Stat(filepath.Join(outsideRepo, ".gavel.yaml")); !os.IsNotExist(err) {
		t.Fatalf("outside .gavel.yaml should not be written, stat err=%v", err)
	}
}

func TestLintIgnoreAllowsFileOnlyFolderRule(t *testing.T) {
	srv, handler := newTestServer(t)

	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatalf("create repo .git: %v", err)
	}

	msg := "unused var"
	srv.SetLintResults([]*linters.LinterResult{{
		Linter:  "betterleaks",
		WorkDir: repo,
		Success: false,
		Violations: []models.Violation{{
			File: "certs/fixtures/literal.yml", Line: 3, Severity: models.SeverityError, Source: "betterleaks", Message: &msg,
		}},
	}})

	body, _ := json.Marshal(testui.IgnoreRequest{
		File:    "certs/fixtures/**",
		WorkDir: repo,
	})
	resp := doRequest(t, handler, http.MethodPost, "/api/lint/ignore", bytes.NewReader(body))
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", resp.Code, resp.Body.String())
	}

	data, err := os.ReadFile(filepath.Join(repo, ".gavel.yaml"))
	if err != nil {
		t.Fatalf("read .gavel.yaml: %v", err)
	}
	if !strings.Contains(string(data), "file: certs/fixtures/**") {
		t.Fatalf("expected file-only ignore rule, got:\n%s", string(data))
	}
}

func TestLintIgnoreOccurrenceFiltersOnlyThatLine(t *testing.T) {
	srv, handler := newTestServer(t)

	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatalf("create repo .git: %v", err)
	}

	msg := "error return value is not checked"
	violation := func(line int) models.Violation {
		return models.Violation{File: "foo.go", Line: line, Severity: models.SeverityError, Source: "golangci-lint", Rule: &models.Rule{Method: "errcheck"}, Message: &msg}
	}
	srv.SetLintResults([]*linters.LinterResult{{
		Linter:     "golangci-lint",
		WorkDir:    repo,
		Violations: []models.Violation{violation(12), violation(30)},
	}})

	body, _ := json.Marshal(testui.IgnoreRequest{Source: "golangci-lint", Rule: "errcheck", File: "foo.go", Line: 12, WorkDir: repo})
	resp := doRequest(t, handler, http.MethodPost, "/api/lint/ignore", bytes.NewReader(body))
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", resp.Code, resp.Body.String())
	}

	var got testui.IgnoreResponse
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		t.Fatalf("decode: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(repo, ".gavel.yaml"))
	if err != nil {
		t.Fatalf("read .gavel.yaml: %v", err)
	}
	if got.Filtered != 1 || !strings.Contains(string(data), "line: 12") {
		t.Fatalf("want one filtered violation and a line-scoped rule, got filtered=%d:\n%s", got.Filtered, string(data))
	}
}

func TestLintIgnoreRejectsLineWithoutFile(t *testing.T) {
	srv, handler := newTestServer(t)
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatalf("create repo .git: %v", err)
	}
	srv.SetLintResults([]*linters.LinterResult{{Linter: "golangci-lint", WorkDir: repo}})

	body, _ := json.Marshal(testui.IgnoreRequest{Rule: "errcheck", Line: 12, WorkDir: repo})
	resp := doRequest(t, handler, http.MethodPost, "/api/lint/ignore", bytes.NewReader(body))
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", resp.Code, resp.Body.String())
	}
}

func TestSnapshotIncludesVirtualTaskTests(t *testing.T) {
	clicky.ClearGlobalTasks()
	t.Cleanup(clicky.ClearGlobalTasks)

	srv, handler := newTestServer(t)
	srv.BeginRun("initial")
	srv.MarkDone()
	release := make(chan struct{})
	group := clicky.StartGroup[string](testui.TestTaskGroupName, clickytask.WithConcurrency(1))
	task := group.Add("dummy", func(ctx commonsContext.Context, t *clickytask.Task) (string, error) {
		t.SetName("go test -json ./pkg/foo")
		t.Infof("go test -json ./pkg/foo")
		<-release
		t.Success()
		return "ok", nil
	})
	defer close(release)

	time.Sleep(50 * time.Millisecond)

	var snap testui.Snapshot
	resp := doRequest(t, handler, http.MethodGet, "/api/tests", nil)
	if err := json.NewDecoder(resp.Body).Decode(&snap); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !snap.Status.Running {
		t.Fatalf("snapshot should stay open while virtual tasks are still running")
	}

	if len(snap.Tests) == 0 {
		t.Fatalf("expected task tests in snapshot")
	}

	virtualGroup := snap.Tests[0]
	if virtualGroup.Framework != parsers.Framework("task") {
		t.Fatalf("group framework = %q, want task", virtualGroup.Framework)
	}
	if virtualGroup.Name != testui.TestTaskGroupName {
		t.Fatalf("group name = %q, want %q", virtualGroup.Name, testui.TestTaskGroupName)
	}
	if len(virtualGroup.Children) == 0 {
		t.Fatalf("expected child task under virtual group")
	}

	foundTask := false
	for _, child := range virtualGroup.Children {
		if child.Framework == parsers.Framework("task") && child.Command == "go test -json ./pkg/foo" {
			foundTask = true
			if !child.Pending && !child.Running {
				t.Fatalf("child task should be pending/running: %+v", child)
			}
			if child.TaskID == "" {
				t.Fatalf("child task should include task_id: %+v", child)
			}
			if !child.CanStop {
				t.Fatalf("child task should be stoppable while running: %+v", child)
			}
			if !strings.Contains(child.Stderr, "go test -json ./pkg/foo") {
				t.Fatalf("child stderr should contain task logs, got %q", child.Stderr)
			}
		}
	}
	if !foundTask {
		t.Fatalf("missing task child in %+v", virtualGroup.Children)
	}

	release <- struct{}{}
	// WaitFor (not GetResult) blocks until the worker has actually settled the
	// task, so the snapshot below sees Running=false and the global registry is
	// quiescent before this test's cleanup — otherwise a still-finishing task
	// leaks into the next test's registry.
	if wait := task.WaitFor(); wait.Status != clickytask.StatusSuccess {
		t.Fatalf("task status = %q, want success", wait.Status)
	}

	resp = doRequest(t, handler, http.MethodGet, "/api/tests", nil)
	if err := json.NewDecoder(resp.Body).Decode(&snap); err != nil {
		t.Fatalf("decode after completion: %v", err)
	}
	if snap.Status.Running {
		t.Fatalf("snapshot should be done after virtual tasks complete")
	}
}

func TestNestedRoutesServeHTMLShell(t *testing.T) {
	srv, handler := newTestServer(t)
	srv.SetResults([]parsers.Test{{
		Name:      "testrunner/",
		Framework: parsers.GoTest,
		Children: parsers.Tests{{
			Name:      "TestBuildFailed",
			Framework: parsers.GoTest,
			Failed:    true,
			Message:   "boom",
		}},
	}})

	resp := doHTMLRequest(t, handler, http.MethodGet, "/tests/testrunner/build-failed")
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", resp.Code)
	}
	if got := resp.Header().Get("Content-Type"); !strings.Contains(got, "text/html") {
		t.Fatalf("content-type = %q, want html", got)
	}
	if !strings.Contains(resp.Body.String(), `<div id="root"></div>`) {
		t.Fatalf("expected html shell, got %s", resp.Body.String())
	}
}

func TestSelectedTestJSONExport(t *testing.T) {
	srv, handler := newTestServer(t)
	srv.SetResults([]parsers.Test{{
		Name:      "testrunner/",
		Framework: parsers.GoTest,
		Children: parsers.Tests{
			{
				Name:      "TestBuildFailed",
				Framework: parsers.GoTest,
				Failed:    true,
				Message:   "boom",
			},
			{
				Name:      "TestParser",
				Framework: parsers.GoTest,
				Passed:    true,
			},
		},
	}})

	var report struct {
		Tab      string `json:"tab"`
		Path     string `json:"path"`
		Selected *struct {
			Name   string `json:"name"`
			Status string `json:"status"`
		} `json:"selected"`
		Tests []struct {
			Name string `json:"name"`
		} `json:"tests"`
	}

	resp := doRequest(t, handler, http.MethodGet, "/tests/testrunner/build-failed.json?status=failed&framework=go%20test", nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", resp.Code, resp.Body.String())
	}
	if got := resp.Header().Get("Content-Type"); !strings.Contains(got, "application/json") {
		t.Fatalf("content-type = %q, want json", got)
	}
	if err := json.NewDecoder(resp.Body).Decode(&report); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if report.Tab != "tests" {
		t.Fatalf("tab = %q, want tests", report.Tab)
	}
	if report.Path != "testrunner/build-failed" {
		t.Fatalf("path = %q", report.Path)
	}
	if report.Selected == nil || report.Selected.Name != "Build Failed" || report.Selected.Status != "failed" {
		t.Fatalf("unexpected selected payload: %+v", report.Selected)
	}
	if len(report.Tests) != 1 || report.Tests[0].Name != "Build Failed" {
		t.Fatalf("unexpected tests payload: %+v", report.Tests)
	}
}

func TestFilteredTestsJSONExportUsesTestsField(t *testing.T) {
	srv, handler := newTestServer(t)
	srv.SetResults([]parsers.Test{{
		Name:      "testrunner/",
		Framework: parsers.GoTest,
		Children: parsers.Tests{
			{Name: "TestBuildFailed", Framework: parsers.GoTest, Failed: true, Message: "boom"},
			{Name: "TestParser", Framework: parsers.GoTest, Passed: true},
		},
	}})

	var report struct {
		Tab   string `json:"tab"`
		Tests []struct {
			Name     string `json:"name"`
			Path     string `json:"path"`
			Children []struct {
				Name   string `json:"name"`
				Status string `json:"status"`
			} `json:"children"`
		} `json:"tests"`
	}

	resp := doRequest(t, handler, http.MethodGet, "/tests.json?status=failed", nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", resp.Code, resp.Body.String())
	}
	if err := json.NewDecoder(resp.Body).Decode(&report); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if report.Tab != "tests" {
		t.Fatalf("tab = %q, want tests", report.Tab)
	}
	if len(report.Tests) != 1 {
		t.Fatalf("expected 1 test root, got %+v", report.Tests)
	}
	if len(report.Tests[0].Children) != 1 || report.Tests[0].Children[0].Name != "Build Failed" || report.Tests[0].Children[0].Status != "failed" {
		t.Fatalf("unexpected filtered children: %+v", report.Tests[0].Children)
	}
}

func TestLintMarkdownExport(t *testing.T) {
	srv, handler := newTestServer(t)
	msg := "unused var"
	srv.SetLintResults([]*linters.LinterResult{{
		Linter:  "golangci-lint",
		Success: false,
		Violations: []models.Violation{{
			File: "foo.go", Line: 12, Severity: models.SeverityError, Message: &msg,
		}},
	}})

	resp := doRequest(t, handler, http.MethodGet, "/lint.md?linter=golangci-lint", nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200: %s", resp.Code, resp.Body.String())
	}
	if got := resp.Header().Get("Content-Type"); !strings.Contains(got, "text/markdown") {
		t.Fatalf("content-type = %q, want markdown", got)
	}
	body := resp.Body.String()
	if !strings.Contains(body, "golangci-lint") {
		t.Fatalf("expected markdown export to include linter name, got %s", body)
	}
	if !strings.Contains(body, "foo.go") {
		t.Fatalf("expected markdown export to include file name, got %s", body)
	}
}
