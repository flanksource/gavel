package testui

import (
	"cmp"
	"encoding/json"
	"fmt"
	"html"
	"io/fs"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	captaincli "github.com/flanksource/captain/pkg/cli"
	"github.com/flanksource/clicky/api"
	clickyexec "github.com/flanksource/clicky/exec"
	"github.com/flanksource/clicky/prompt"
	"github.com/flanksource/clicky/sse"
	clickytask "github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/ai/aiuse"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/lookup"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/pageruntime"
	"github.com/flanksource/gavel/testrunner/bench"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/traces"
)

type Server struct {
	Assets   fs.FS
	mu       sync.RWMutex
	revision atomic.Uint64
	encoding snapshotEncodingCache
	tests    []parsers.Test
	lint     []*linters.LinterResult
	lintRun  bool
	// dismissed holds the fingerprints a reviewer set aside for this server's
	// lifetime; every lint result that arrives is filtered by it.
	dismissed        map[string]bool
	benchCmp         *bench.BenchComparison
	fixtureBenchmark *FixtureBenchmarkState
	performance      *fixtures.BenchmarkPerformance
	runError         string
	logTail          string
	done             bool
	// replayed marks a server hydrated from a static JSON snapshot
	// (LoadSnapshot). Its results are fixed, so snapshot() must not consult
	// the process-global clicky task registry — there is no live run behind it.
	replayed   bool
	readOnly   bool
	metadata   *SnapshotMetadata
	git        *SnapshotGit
	updated    sse.Notifier
	gitRoot    string
	traceRuns  map[string]*servedTraces
	remoteRuns map[string]remoteRunView
	remoteWork []RemoteWork
	// remoteTraces is of SetRemoteTraces; aiUse is of CountAIUse, and stopFollowing ends its updates.
	remoteTraces  map[string]string
	aiUse         *aiuse.Meter
	stopFollowing func()
	// recordStores are the record stores served at RecordsMount, by name.
	recordStores map[string]*servedRecords
	// processSessions are the running process capture's sessions, nil once
	// the run ended.
	processSessions *traces.ProcessSessions
	// devProxy, when set, serves the page from a Vite dev server (SetDevProxy).
	devProxy http.Handler
	// basePath is the URL prefix the page resolves its API and routes under
	// (SetBasePath).
	basePath string
	queryApp http.Handler
	// token, when set, is required on every request Handler serves (SetToken).
	token string

	rerunMu       sync.Mutex
	lintFixFn     LintFixFunc
	lintFix       *LintFixRecord
	rerunFn       RerunFunc
	lintRerun     *embeddedLintRerun
	rerunOutput   *RerunOutputBuffer
	stopFn        func()
	stopMessage   string
	stopRequested bool
	taskSource    func() []clickytask.TaskSnapshot
	frozenTasks   []clickytask.TaskSnapshot
	tasksFrozen   bool

	// prompts answers the form steps of the runs this server starts (Prompter).
	prompts     *prompt.Manager
	promptsOnce sync.Once
	identify    func(*http.Request) string
	// formHistory, when set, reads what earlier runs answered a form with (SetFormHistory).
	formHistory func(FormHistoryRequest) ([]FormAnswers, error)
	// connectionDir is where the connection pickers read the catalog from.
	connectionDir string
	// pageRuntime are the runtime hosts PageRuntimeMount starts (SetPageRuntime).
	pageRuntime *pageruntime.Pool
	// fixtureEdit, when set, serves the fixture editor API (SetFixtureEdit).
	fixtureEdit *fixtureEdit
}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) BeginRun(kind string) {
	s.stopAIUse()
	s.mu.Lock()
	defer s.mu.Unlock()
	next := 1
	if s.metadata != nil && s.metadata.Sequence > 0 {
		next = s.metadata.Sequence + 1
	}
	meta := s.ensureMetadataLocked()
	meta.Sequence = next
	meta.PromptOwner = fmt.Sprintf("run-%d", next)
	meta.Kind = kind
	meta.Started = time.Now().UTC()
	meta.Ended = time.Time{}
	meta.SavedRun, meta.SavedRunPath = "", ""
	meta.Routes, meta.BuilderJobs, meta.AI, s.remoteWork, s.remoteTraces = nil, nil, nil, nil, nil
	s.done = false
	s.fixtureBenchmark = nil
	s.replayed = false
	s.performance = nil
	s.runError = ""
	s.logTail = ""
	s.stopRequested = false
	s.stopMessage = ""
	s.frozenTasks, s.tasksFrozen = nil, false
	s.notify()
}

func (s *Server) finishRunLocked() {
	if s.taskSource != nil && !s.tasksFrozen {
		s.frozenTasks = append([]clickytask.TaskSnapshot(nil), s.taskSource()...)
		s.tasksFrozen = true
	}
	if s.metadata == nil || !s.metadata.Ended.IsZero() {
		return
	}
	s.metadata.Ended = time.Now().UTC()
}

func (s *Server) ensureMetadataLocked() *SnapshotMetadata {
	if s.metadata == nil {
		s.metadata = &SnapshotMetadata{}
	}
	return s.metadata
}

func (s *Server) SetVersion(version string) {
	defer s.notify()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureMetadataLocked().Version = version
}

// SetRunProcess records the parent gavel process identity (PID + command
// line). Intended to be called once per run from BeginRun's caller.
func (s *Server) SetRunProcess(pid int, command string) {
	defer s.notify()
	s.mu.Lock()
	defer s.mu.Unlock()
	meta := s.ensureMetadataLocked()
	meta.PID = pid
	meta.Command = command
}

// SetRerunBase records what a copied command rerunning a fixture step starts with.
func (s *Server) SetRerunBase(base *fixtures.RerunBase) {
	defer s.notify()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureMetadataLocked().Rerun = base
}

// SetSavedRun records the id the current run was saved under, which a copied
// rerun command names, and where it was written, which copied briefs cite.
func (s *Server) SetSavedRun(runID, path string) {
	defer s.notify()
	s.mu.Lock()
	defer s.mu.Unlock()
	meta := s.ensureMetadataLocked()
	meta.SavedRun, meta.SavedRunPath = runID, path
}

// SetRunFrameworks records which test frameworks the run scheduled.
func (s *Server) SetRunFrameworks(frameworks []string) {
	defer s.notify()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureMetadataLocked().Frameworks = append([]string(nil), frameworks...)
}

// SetRunExitCode records the final exit code once the run completes.
func (s *Server) SetRunExitCode(code int, timedOut bool) {
	defer s.notify()
	s.mu.Lock()
	defer s.mu.Unlock()
	meta := s.ensureMetadataLocked()
	meta.ExitCode = &code
	meta.TimedOut = timedOut
}

func (s *Server) SetRunArgs(args map[string]any) {
	defer s.notify()
	s.mu.Lock()
	defer s.mu.Unlock()
	if args == nil {
		s.ensureMetadataLocked().Args = nil
		return
	}
	cloned := make(map[string]any, len(args))
	for k, v := range args {
		cloned[k] = v
	}
	s.ensureMetadataLocked().Args = cloned
}

func (s *Server) SetGitInfo(git *SnapshotGit) {
	defer s.notify()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.git = cloneSnapshotGit(git)
	if git != nil {
		s.gitRoot = git.Root
	}
}

func (s *Server) LoadSnapshot(snapshot Snapshot) {
	remoteRuns := restoreRemoteRuns(snapshot.Metadata)
	s.stopAIUse()
	s.mu.Lock()
	s.tests = snapshot.Tests
	s.lint = snapshot.Lint
	s.lintRun = snapshot.Status.LintRun
	s.benchCmp = snapshot.Bench
	s.fixtureBenchmark = snapshot.FixtureBenchmark
	s.performance = snapshot.Performance
	s.lintFix = snapshot.LintFix
	s.runError = snapshot.Error
	s.logTail = snapshot.LogTail
	s.metadata = cloneSnapshotMetadata(snapshot.Metadata)
	s.remoteRuns = remoteRuns
	s.remoteWork, s.remoteTraces = snapshot.Status.RemoteWork, nil
	s.git = cloneSnapshotGit(snapshot.Git)
	s.done = !snapshot.Status.Running
	s.replayed = true
	s.stopRequested = snapshot.Status.Stopped
	s.stopMessage = snapshot.Status.StopMessage
	if snapshot.Git != nil && snapshot.Git.Root != "" {
		s.gitRoot = snapshot.Git.Root
	}
	s.mu.Unlock()
	s.notify()
}

func (s *Server) SetResults(tests []parsers.Test) {
	s.mu.Lock()
	s.tests = tests
	s.done = true
	s.mu.Unlock()
	s.notify()
}

// SetLintResults stores lint results so they appear in the next snapshot.
func (s *Server) SetLintResults(results []*linters.LinterResult) {
	s.mu.Lock()
	s.lint = results
	linters.DismissViolations(s.lint, s.dismissed)
	s.lintRun = true
	s.mu.Unlock()
	s.notify()
}

// UpsertLintResult replaces the lint result with the same linter and work dir,
// or appends it, so a result can appear while it is still pending or running.
func (s *Server) UpsertLintResult(result *linters.LinterResult) {
	s.mu.Lock()
	linters.DismissViolations([]*linters.LinterResult{result}, s.dismissed)
	i := slices.IndexFunc(s.lint, func(r *linters.LinterResult) bool {
		return r.Linter == result.Linter && r.WorkDir == result.WorkDir
	})
	if i < 0 {
		s.lint = append(s.lint, result)
	} else {
		s.lint[i] = result
	}
	s.lintRun = true
	s.mu.Unlock()
	s.notify()
}

// RemoveLintResult drops the lint result with this linter and work dir, as when
// a pending entry is replaced by per-model results.
func (s *Server) RemoveLintResult(linter, workDir string) {
	s.mu.Lock()
	s.lint = slices.DeleteFunc(s.lint, func(r *linters.LinterResult) bool {
		return r.Linter == linter && r.WorkDir == workDir
	})
	s.mu.Unlock()
	s.notify()
}

func (s *Server) lintInFlightLocked() bool {
	return slices.ContainsFunc(s.lint, (*linters.LinterResult).InFlight)
}

// SetBenchComparison stores a benchmark comparison so it appears in the next snapshot.
func (s *Server) SetBenchComparison(cmp *bench.BenchComparison) {
	s.mu.Lock()
	s.benchCmp = cmp
	s.done = true
	s.finishRunLocked()
	s.mu.Unlock()
	s.notify()
}

func (s *Server) SetFixtureBenchmarkMode(mode string) {
	s.mu.Lock()
	s.performance = &fixtures.BenchmarkPerformance{Mode: mode, Status: fixtures.ExecutionRunning}
	s.mu.Unlock()
	s.notify()
}

func (s *Server) SetFixtureBenchmarkProgress(progress fixtures.ExecutionSnapshot) {
	s.mu.Lock()
	if s.performance == nil {
		s.mu.Unlock()
		panic("fixture benchmark mode must be set before progress")
	}
	s.performance.Status = progress.State
	s.mu.Unlock()
	s.notify()
}

func (s *Server) SetFixtureBenchmarkReport(report *fixtures.BenchmarkReport, artifactPath string) {
	s.mu.Lock()
	if s.performance == nil {
		s.mu.Unlock()
		panic("fixture benchmark mode must be set before report")
	}
	s.performance = fixtures.BenchmarkPerformanceFromReport(report, artifactPath)
	s.mu.Unlock()
	s.notify()
}

func (s *Server) SetRunError(err error) {
	s.mu.Lock()
	s.runError = err.Error()
	s.mu.Unlock()
	s.notify()
}

func (s *Server) Snapshot() Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snapshot()
}

// SetGitRoot records the git root used for resolving relative paths and
// locating the .gavel.yaml written by the ignore endpoint.
func (s *Server) SetGitRoot(root string) {
	defer s.notify()
	s.mu.Lock()
	s.gitRoot = root
	s.mu.Unlock()
}

func (s *Server) GitRoot() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.gitRoot
}

// MarkDone flips the snapshot to done without requiring a test stream.
// Used by `gavel lint --ui` where there is no test channel to drain.
func (s *Server) MarkDone() {
	s.mu.Lock()
	s.done = true
	s.finishRunLocked()
	s.mu.Unlock()
	s.notify()
}

// Done reports whether the current run has finished (terminal snapshot). Used
// by MultiServer to decide which runs are safe to evict — a running run is
// never reclaimed.
func (s *Server) Done() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.done
}

func (s *Server) StreamFrom(ch <-chan []parsers.Test) <-chan struct{} {
	return s.streamFrom(ch, false)
}

// StreamRerunFrom consumes a rerun's update channel and merges each snapshot
// into the existing test tree, appending new TestAttempts to tests that ran
// again rather than discarding prior attempts. Tests not covered by the
// rerun are preserved as-is.
func (s *Server) StreamRerunFrom(ch <-chan []parsers.Test) <-chan struct{} {
	return s.streamFrom(ch, true)
}

func (s *Server) streamFrom(ch <-chan []parsers.Test, mergeAttempts bool) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		// Each update is the rerun's whole tree so far, so it merges over the
		// tree the rerun started from: merging over the previous update would
		// record the attempts it replaced once per update.
		var base []parsers.Test
		started := false
		for tests := range ch {
			s.mu.Lock()
			if mergeAttempts {
				if !started {
					base, started = s.tests, true
				}
				s.tests = MergeRerunTests(base, tests, RerunMergeOptions{})
			} else {
				s.tests = tests
			}
			s.done = false
			s.mu.Unlock()
			s.notify()
		}
		s.mu.Lock()
		s.done = true
		s.finishRunLocked()
		s.mu.Unlock()
		s.notify()
	}()
	return done
}

func (s *Server) notify() {
	s.revision.Add(1)
	s.updated.Notify()
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleRoute)
	mux.HandleFunc("/api/tests", s.handleJSON)
	mux.HandleFunc("/api/tests/stream", s.handleSSE)
	mux.HandleFunc("GET "+DetailsMount+"{id}", s.handleDetail)
	mux.HandleFunc(QueryMount, s.handleTraces)
	mux.HandleFunc(QueryMount+"/", s.handleTraces)
	mux.HandleFunc(RecordsMount+"/", s.handleRecords)
	mux.HandleFunc("/api/rerun", s.handleRerun)
	mux.HandleFunc("/api/rerun/stream", s.handleRerunStream)
	mux.HandleFunc("/api/rerun/command", s.handleRerunCommand)
	mux.HandleFunc("/api/stop", s.handleStop)
	s.prompter().RegisterHandlers(mux, PromptsMount)
	mux.HandleFunc("GET "+FormHistoryPath, s.handleFormHistory)
	for _, route := range []string{"/connection", "/connection/", "/connections/"} {
		mux.HandleFunc(ConnectionsMount+route, s.handleConnections)
	}
	mux.HandleFunc(lookup.URLPrefix, s.handleLookup)
	mux.HandleFunc("/api/lint/ignore", s.handleLintIgnore)
	mux.HandleFunc("/api/lint/dismiss", s.handleLintDismiss)
	mux.HandleFunc("/api/lint/fix", s.handleLintFix)
	mux.HandleFunc("/api/tests/edit", s.handleTestEdit)
	mux.HandleFunc("/api/file", s.handleFileSource)
	mux.HandleFunc("GET "+PageRuntimeMount, s.handlePageRuntime)
	mux.HandleFunc("GET "+StepFilesMount, s.handleStepFile)
	mux.HandleFunc("/api/benchmarks", s.handleBenchJSON)
	s.registerFixtureEdit(mux)
	// Prompt lint results name the Captain prompt run producing them; the run and
	// its transcript are Captain's to serve and follow.
	mux.Handle("/api/v1/sessions/", http.StripPrefix("/api/v1/sessions", captaincli.SessionHandler()))
	mux.Handle("/api/captain/prompt/runs/", http.StripPrefix("/api/captain/prompt/runs", captaincli.PromptRunHandler()))
	mux.HandleFunc(AssetsMount+"/", s.ServeAssets)
	return s.RequireToken(s.restrictRun(mux))
}

func (s *Server) handleBenchJSON(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	cmp := s.benchCmp
	s.mu.RUnlock()
	w.Header().Set("Content-Type", "application/json")
	if cmp == nil {
		w.Write([]byte("null")) //nolint:errcheck
		return
	}
	json.NewEncoder(w).Encode(cmp) //nolint:errcheck
}

func (s *Server) handleRoute(w http.ResponseWriter, r *http.Request) {
	if proxy := s.devProxyHandler(); proxy != nil {
		s.serveDev(w, r, proxy)
		return
	}
	req, ok := parseRouteRequest(r)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if req.IsExport {
		if !exportableTab(req.Tab) {
			http.NotFound(w, r)
			return
		}
		s.handleExport(w, r, req)
		return
	}
	s.mu.RLock()
	basePath := s.basePath
	s.mu.RUnlock()
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, pageHTML(basePath))
}

// SetBasePath declares the URL prefix this server is mounted under (stripped
// before its handler sees the request), so the page resolves its API and route
// URLs under it.
func (s *Server) SetBasePath(basePath string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.basePath = basePath
}

func (s *Server) handleExport(w http.ResponseWriter, r *http.Request, req routeRequest) {
	s.mu.RLock()
	report, err := s.buildExportReport(req)
	s.mu.RUnlock()
	if err != nil {
		if err == errRouteNodeNotFound {
			http.NotFound(w, r)
			return
		}
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeExportResponse(w, r, report, req.Format)
}

func pageHTML(basePath string) string {
	// json.Marshal escapes <, > and & so the value cannot close the script.
	encodedBase, _ := json.Marshal(basePath)
	return renderHTML(
		api.HtmlElement{Tag: "", Content: "<!DOCTYPE html>\n"},
		api.HtmlElement{
			Tag:        "html",
			Attributes: map[string]string{"lang": "en"},
			Content: renderHTML(
				api.HtmlElement{
					Tag: "head",
					Content: renderHTML(
						api.HtmlElement{Tag: "meta", Attributes: map[string]string{"charset": "UTF-8"}},
						api.HtmlElement{Tag: "meta", Attributes: map[string]string{"name": "viewport", "content": "width=device-width, initial-scale=1.0"}},
						api.HtmlElement{Tag: "title", Content: "Test Results"},
						api.HtmlElement{Tag: "script", Content: "window.__gavelBasePath = " + string(encodedBase) + ";"},
					),
				},
				api.HtmlElement{
					Tag: "body",
					Content: renderHTML(
						api.HtmlElement{Tag: "div", Attributes: map[string]string{"id": "root"}},
						api.HtmlElement{Tag: "script", Attributes: map[string]string{"type": "module", "src": html.EscapeString(basePath + BundlePath)}},
					),
				},
			),
		},
	)
}

func renderHTML(elements ...api.Textable) string {
	var b strings.Builder
	for _, element := range elements {
		b.WriteString(element.HTML())
	}
	return b.String()
}

func (s *Server) handleJSON(w http.ResponseWriter, r *http.Request) {
	mode, err := detailsModeOf(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	b, _, err := s.encodedSnapshot(mode)
	if err != nil {
		http.Error(w, "encode test snapshot: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, b)
}

// writeSSESnapshot sends data as one SSE frame unless it equals the last one
// sent. An unencodable snapshot goes out as an error event and ok is false, so
// the stream ends instead of reporting a run it could not serialise as done.
func writeSSESnapshot(w http.ResponseWriter, flusher http.Flusher, payload string, err error, last *string) bool {
	if err != nil {
		message, _ := json.Marshal(map[string]string{"error": "encode test snapshot: " + err.Error()})
		fmt.Fprintf(w, "event: error\ndata: %s\n\n", message)
		flusher.Flush()
		return false
	}
	if payload != *last {
		fmt.Fprintf(w, "data: %s\n\n", payload)
		flusher.Flush()
		*last = payload
	}
	return true
}

func (s *Server) snapshot() Snapshot {
	return s.snapshotWithTasks(s.liveTaskTestsLocked())
}

func (s *Server) liveTaskTestsLocked() ([]parsers.Test, bool) {
	if s.replayed {
		return nil, false
	}
	if s.taskSource == nil {
		return virtualTaskTests(), !tasksDone()
	}
	snapshots := s.frozenTasks
	if !s.tasksFrozen {
		snapshots = s.taskSource()
	}
	return scopedTaskTests(snapshots), !s.tasksFrozen && taskSnapshotsRunning(snapshots)
}

func (s *Server) snapshotWithTasks(taskTests []parsers.Test, taskRunning bool) Snapshot {
	tests := s.tests
	// Virtual task tests surface live (running/pending) clicky tasks while a
	// run is in progress. A server replayed from a JSON snapshot has its
	// results fixed in s.tests with no live run behind it, so consulting the
	// process-global task registry would only leak phantom tasks (and pollute
	// replay tests that share that registry).
	running := !s.done || s.lintInFlightLocked()
	if !s.replayed {
		if len(taskTests) > 0 {
			merged := make([]parsers.Test, 0, len(taskTests)+len(s.tests))
			merged = append(merged, taskTests...)
			merged = append(merged, s.tests...)
			tests = merged
		}
		running = running || taskRunning
	}
	stopped := s.stopRequested && !running
	stopMessage := ""
	if stopped {
		stopMessage = s.stopMessage
	}
	metadata := cloneSnapshotMetadata(s.metadata)
	if s.aiUse != nil {
		if metadata == nil {
			metadata = &SnapshotMetadata{}
		}
		metadata.AI = s.aiUse.Usage()
	}
	return Snapshot{
		Metadata: metadata,
		Git:      cloneSnapshotGit(s.git),
		Status: SnapshotStatus{
			Running:           running,
			LintRun:           s.lintRun,
			Traces:            s.tracesStatusLocked(),
			RemoteTasks:       s.remoteTasksLocked(),
			RemoteWork:        s.remoteWork,
			ReadOnly:          s.readOnly,
			Records:           s.recordsStatusLocked(),
			StopSupported:     !s.readOnly && s.stopFn != nil,
			LintFixSupported:  !s.readOnly && s.lintFixFn != nil,
			TestEditSupported: !s.readOnly && s.testEditSupportedLocked(),
			Stopped:           stopped,
			StopMessage:       stopMessage,
		},
		Tests:            tests,
		Lint:             s.lint,
		Bench:            s.benchCmp,
		FixtureBenchmark: s.fixtureBenchmark,
		Performance:      s.performance,
		LintFix:          s.lintFix,
		Error:            s.runError,
		LogTail:          s.logTail,
	}
}

// virtualTaskTests are the live task groups as tests, those of one name as one:
// a run has a group of its own for what it runs here and for what runners do.
// clicky gives a group its name as ID, so that is all their tasks say too.
func virtualTaskTests() []parsers.Test {
	var out []parsers.Test
	places, tasks := map[string]int{}, map[string][]parsers.Test{}
	for _, snap := range clickytask.SnapshotAll(liveTaskGroupNames...) {
		if snap.Type != "group" {
			tasks[snap.Group] = append(tasks[snap.Group], taskSnapshotToTest(snap))
			continue
		}
		if snap.Status != "running" && snap.Status != "pending" {
			continue
		}
		group := taskSnapshotToTest(snap)
		at, known := places[snap.Name]
		switch {
		case !known:
			places[snap.Name] = len(out)
			out = append(out, group)
		case group.Running && !out[at].Running:
			out[at] = group
		}
	}
	for i := range out {
		out[i].Children = tasks[out[i].Name]
	}
	return out
}

// taskSnapshotToTest leaves the task's log out of its message, which would be
// its latest line, whatever that is about: Stderr has all of it.
func taskSnapshotToTest(snap clickytask.TaskSnapshot) parsers.Test {
	t := parsers.Test{
		Name:      snap.Name,
		Framework: parsers.Framework("task"),
	}
	if snap.Type == "task" {
		t.Command = snap.Name
		t.TaskID = snap.ID
		t.CanStop = snap.Status == "running" || snap.Status == "pending"
	}
	t.Message = cmp.Or(snap.Error, snap.Description)
	if snap.MaxValue > 0 {
		t.Progress = &parsers.TestProgress{Done: snap.Progress, Total: snap.MaxValue}
	}
	if len(snap.Logs) > 0 {
		lines := make([]string, 0, len(snap.Logs))
		for _, entry := range snap.Logs {
			lines = append(lines, entry.Message)
		}
		t.Stderr = strings.Join(lines, "\n")
	}
	t.Context = map[string]any{
		"status": snap.Status,
		"type":   snap.Type,
	}
	t.Started = taskStarted(snap)
	if snap.FinishedAt != "" {
		t.Duration = snap.Duration()
	}
	if details, ok := snap.Details.(clickyexec.ExecTaskDetails); ok && details.PID > 0 && details.Started != nil {
		t.Command = strings.TrimSpace(details.Command + " " + strings.Join(details.Args, " "))
		attempt := parsers.TestAttempt{Sequence: 1, PID: details.PID, Started: *details.Started, Command: t.Command}
		if details.Status != "running" && details.Status != "pending" {
			attempt.Duration = details.Duration()
			attempt.ExitCode = &details.ExitCode
			attempt.Passed = details.Status == "success"
			attempt.Failed = !attempt.Passed
			attempt.TimedOut = details.Status == "timeout"
		}
		t.Attempts = []parsers.TestAttempt{attempt}
	}

	switch snap.Status {
	case "running":
		t.Running = true
	case "pending":
		t.Pending = true
	case "success", "PASS":
		t.Passed = true
	case "failed", "FAIL", "ERR", "warning":
		t.Failed = true
	default:
		t.Skipped = true
	}

	return t
}

// taskStarted is the snapshot's start time, nil before the task starts. A
// running node carries this rather than an elapsed duration so its payload
// does not change on every tick.
func taskStarted(snap clickytask.TaskSnapshot) *time.Time {
	if snap.StartedAt == "" {
		return nil
	}
	started, err := time.Parse(time.RFC3339Nano, snap.StartedAt)
	if err != nil {
		panic(fmt.Sprintf("test UI: task %s has invalid startedAt %q: %v", snap.ID, snap.StartedAt, err))
	}
	return &started
}

// snapshotStreamInterval is the minimum gap between test-tree frames on the
// SSE stream while a run is in progress.
const snapshotStreamInterval = time.Second

func (s *Server) handleSSE(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming not supported", http.StatusInternalServerError)
		return
	}
	mode, err := detailsModeOf(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	wake, unsubscribe := s.updated.Subscribe()
	defer unsubscribe()

	// Send initial snapshot immediately
	initial, _, err := s.encodedSnapshot(mode)
	lastPayload := ""
	if !writeSSESnapshot(w, flusher, initial, err, &lastPayload) {
		return
	}
	lastSent := time.Now()

	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-wake:
		case <-ticker.C:
		}

		// Live progress notifies per test; coalesce bursts so the UI re-renders
		// at most once per interval. The ticker delivers the trailing frame, and
		// a finished run is never held back.
		if !s.Done() && time.Since(lastSent) < snapshotStreamInterval {
			continue
		}

		payload, running, err := s.encodedSnapshot(mode)

		previous := lastPayload
		if !writeSSESnapshot(w, flusher, payload, err, &lastPayload) {
			return
		}
		if lastPayload != previous {
			lastSent = time.Now()
		}

		if !running {
			fmt.Fprintf(w, "event: done\ndata: {}\n\n")
			flusher.Flush()
			return
		}
	}
}

func tasksDone() bool {
	snapshots := clickytask.SnapshotAll(liveTaskGroupNames...)
	if len(snapshots) == 0 {
		return true
	}

	for _, snap := range snapshots {
		switch snap.Status {
		case "running", "pending":
			return false
		}
	}

	return true
}
