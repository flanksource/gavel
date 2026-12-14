package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/flanksource/gavel/projects"

	cexec "github.com/flanksource/clicky/exec"
	clickytask "github.com/flanksource/clicky/task"
	commonscontext "github.com/flanksource/commons/context"
	"github.com/flanksource/gavel/status"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type fakeCommitRuns struct {
	mu      sync.Mutex
	started []string
	argv    [][]string
	gates   map[string]chan struct{}
	failing map[string]bool
	output  map[string]string
}

type fakeCommitController struct {
	task *clickytask.Task
}

func (c *fakeCommitController) Actions() []clickytask.ControlAction {
	if status := c.task.Status(); status == clickytask.StatusPending || status == clickytask.StatusRunning {
		return []clickytask.ControlAction{clickytask.ControlStop}
	}
	return nil
}

func (c *fakeCommitController) Control(_ context.Context, action clickytask.ControlAction) error {
	if action != clickytask.ControlStop {
		return fmt.Errorf("fake commit does not support %q", action)
	}
	c.task.Cancel()
	return nil
}

func newFakeCommitRuns(files ...string) *fakeCommitRuns {
	originalCommit := executeProjectCommit
	executeProjectCommit = func(_ *Server, ctx context.Context, dir string, args []string, group *clickytask.Group, opts ...clickytask.Option) clickytask.TypedTask[cexec.ExecResult] {
		return executeProjectAction(ctx, dir, args, io.Discard, group, opts...)
	}
	DeferCleanup(func() { executeProjectCommit = originalCommit })
	runs := &fakeCommitRuns{
		gates:   map[string]chan struct{}{},
		failing: map[string]bool{},
		output:  map[string]string{},
	}
	for _, file := range files {
		runs.gates[file] = make(chan struct{})
	}
	original := executeProjectAction
	executeProjectAction = func(_ context.Context, _ string, args []string, _ io.Writer, group *clickytask.Group, opts ...clickytask.Option) clickytask.TypedTask[cexec.ExecResult] {
		file := commitArgsFile(args)
		task := clickytask.StartTask("fake commit "+file, func(ctx commonscontext.Context, _ *clickytask.Task) (cexec.ExecResult, error) {
			runs.mu.Lock()
			runs.started = append(runs.started, file)
			runs.argv = append(runs.argv, append([]string(nil), args...))
			runs.output[file] = "committing " + file + "\n"
			gate, failing := runs.gates[file], runs.failing[file]
			runs.mu.Unlock()
			select {
			case <-gate:
			case <-ctx.Done():
				return cexec.ExecResult{ExitCode: -1}, ctx.Err()
			}
			if failing {
				return cexec.ExecResult{ExitCode: 1}, fmt.Errorf("commit %s failed", file)
			}
			return cexec.ExecResult{}, nil
		}, append([]clickytask.Option{clickytask.WithGroup(group)}, opts...)...)
		task.SetOutputProvider(func() clickytask.OutputSnapshot {
			runs.mu.Lock()
			defer runs.mu.Unlock()
			return clickytask.OutputSnapshot{Stdout: runs.output[file]}
		})
		task.SetController(&fakeCommitController{task: task.Task})
		return task
	}
	DeferCleanup(func() { executeProjectAction = original })
	return runs
}

// commitArgsFile names the file a queued gavel commit lands: the first file of
// its --index-patch snapshot, else (a push-only run) its last argument.
func commitArgsFile(args []string) string {
	at := slices.Index(args, "--index-patch")
	if at < 0 {
		return args[len(args)-1]
	}
	patch, err := os.ReadFile(args[at+1])
	if err != nil {
		return "unreadable snapshot: " + err.Error()
	}
	for _, line := range strings.Split(string(patch), "\n") {
		if name, ok := strings.CutPrefix(line, "diff --git a/"); ok {
			return strings.Fields(name)[0]
		}
	}
	return "snapshot without files"
}

// withoutIndexPatches blanks each entry's snapshot path once it names a patch
// file, so details compare by what was queued.
func withoutIndexPatches(details any) any {
	group, ok := details.(projectCommitGroupDetails)
	if !ok {
		return details
	}
	entries := slices.Clone(group.Entries)
	for i := range entries {
		if strings.HasSuffix(entries[i].IndexPatch, ".patch") {
			entries[i].IndexPatch = ""
		}
	}
	return projectCommitGroupDetails{Entries: entries}
}

// initStagedRepo makes dir a git repository whose index stages files as new
// files on top of an initial commit.
func initStagedRepo(dir string, files ...string) {
	runDiffGit(dir, "init", "-q", "-b", "main")
	runDiffGit(dir, "config", "user.email", "developer@example.com")
	runDiffGit(dir, "config", "user.name", "Developer")
	writeDiffFile(dir, "README.md", "# repository\n")
	runDiffGit(dir, "add", "README.md")
	runDiffGit(dir, "commit", "-qm", "initial")
	for _, file := range files {
		writeDiffFile(dir, file, "package main // "+file+"\n")
	}
	runDiffGit(dir, append([]string{"add", "--"}, files...)...)
}

func (r *fakeCommitRuns) failOn(file string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.failing[file] = true
}

func (r *fakeCommitRuns) clearFailure(file string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.failing, file)
}

func (r *fakeCommitRuns) arguments() [][]string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([][]string(nil), r.argv...)
}

func (r *fakeCommitRuns) release(file string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	close(r.gates[file])
}

func (r *fakeCommitRuns) commands() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.started...)
}

// commitQueueProjectFiles are the working-tree changes the "gavel" project
// reports to commit queue specs.
var commitQueueProjectFiles = []string{"one.go", "two.go", "three.go", "four.go"}

// setupCommitQueueServer registers the "gavel" project with commitQueueProjectFiles
// as its changes and returns a server whose current commit generation is
// cancelled and archived when the spec ends. Call it from a BeforeEach.
func setupCommitQueueServer() *Server {
	useProjectsFile(filepath.Join(GinkgoT().TempDir(), "projects.json"))
	dir := GinkgoT().TempDir()
	initStagedRepo(dir, commitQueueProjectFiles...)
	Expect(seedProjects([]projects.Project{{Name: "gavel", Dir: dir}})).To(Succeed())

	originalGather := gatherProjectStatus
	setCommitQueueProjectFiles(commitQueueProjectFiles...)
	DeferCleanup(func() {
		gatherProjectStatus = originalGather
	})

	server := &Server{}
	DeferCleanup(func() {
		queue := gavelCommitQueue(server)
		queue.mu.Lock()
		generation := queue.current
		if generation != nil {
			generation.group.Cancel()
		}
		queue.mu.Unlock()
		if generation == nil {
			return
		}
		Eventually(func() bool {
			queue.mu.Lock()
			defer queue.mu.Unlock()
			return generation.archived
		}).Should(BeTrue(), "the task generation should archive before the project directory is removed")
	})
	return server
}

// gavelCommitQueue is the commit queue of the "gavel" project's own directory.
func gavelCommitQueue(server *Server) *commitQueue {
	GinkgoHelper()
	project, err := getProject(context.Background(), "gavel")
	Expect(err).NotTo(HaveOccurred())
	return server.projectCommitQueue(project, project.ResolvedDir())
}

func setCommitQueueProjectFiles(files ...string) {
	gatherProjectStatus = func(string, status.Options) (*status.Result, error) {
		result := &status.Result{}
		for _, file := range files {
			result.Files = append(result.Files, status.FileStatus{Path: file, State: status.StateStaged, StagedKind: status.KindAdded})
		}
		return result, nil
	}
}

func postCommitQueue(server *Server, payload map[string]any) *httptest.ResponseRecorder {
	body, err := json.Marshal(payload)
	Expect(err).NotTo(HaveOccurred())
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/projects/gavel/commit-queue", bytes.NewReader(body))
	request.SetPathValue("name", "gavel")
	server.handleCommitQueue(recorder, request)
	return recorder
}

func decodeCommitRun(recorder *httptest.ResponseRecorder) projectCommitRun {
	var run projectCommitRun
	Expect(json.Unmarshal(recorder.Body.Bytes(), &run)).To(Succeed(), recorder.Body.String())
	return run
}

func commitTaskSnapshots(runID string) []clickytask.TaskSnapshot {
	var tasks []clickytask.TaskSnapshot
	for _, snapshot := range clickytask.SnapshotByID(runID) {
		if snapshot.Type == "task" {
			tasks = append(tasks, snapshot)
		}
	}
	return tasks
}

var _ = Describe("project commit task groups", func() {
	var server *Server

	BeforeEach(func() {
		server = setupCommitQueueServer()
	})

	queueCommit := func(files ...string) *httptest.ResponseRecorder {
		return postCommitQueue(server, map[string]any{"action": "commit", "files": files})
	}
	decodeRun := decodeCommitRun
	taskSnapshots := commitTaskSnapshots

	It("runs posted commits serially and exposes their metadata through the generic task snapshot", func() {
		runs := newFakeCommitRuns("one.go", "two.go")
		first := queueCommit("one.go")
		Expect(first.Code).To(Equal(http.StatusAccepted), first.Body.String())
		run := decodeRun(first)
		Eventually(runs.commands).Should(Equal([]string{"one.go"}))

		second := queueCommit("two.go")
		Expect(second.Code).To(Equal(http.StatusAccepted), second.Body.String())
		Expect(decodeRun(second).RunID).To(Equal(run.RunID))
		Consistently(runs.commands).Should(Equal([]string{"one.go"}))

		Eventually(func(g Gomega) {
			snapshots := clickytask.SnapshotByID(run.RunID)
			g.Expect(snapshots).To(HaveLen(3))
			g.Expect(snapshots[0].Kind).To(Equal("gavel-commit"))
			g.Expect(snapshots[0].Labels).To(HaveKeyWithValue("project", "gavel"))
			g.Expect(withoutIndexPatches(snapshots[0].Details)).To(Equal(projectCommitGroupDetails{Entries: []projectCommitTaskDetails{
				{TaskID: snapshots[1].ID, Action: projectActionCommit, Files: []string{"one.go"}},
				{TaskID: snapshots[2].ID, Action: projectActionCommit, Files: []string{"two.go"}},
			}}))
			g.Expect(snapshots[1].Name).To(Equal("Commit one.go"))
			g.Expect(snapshots[1].Description).To(Equal("one.go"))
			g.Expect(snapshots[1].Stdout).To(Equal("committing one.go\n"))
			g.Expect(snapshots[1].Controls).To(Equal([]clickytask.ControlAction{clickytask.ControlStop}))
			g.Expect(snapshots[2].Name).To(Equal("Commit two.go"))
			g.Expect(snapshots[2].Status).To(Equal(string(clickytask.StatusPending)))
		}).Should(Succeed())

		runs.release("one.go")
		Eventually(runs.commands).Should(Equal([]string{"one.go", "two.go"}))
		runs.release("two.go")
		Eventually(func() []string {
			return []string{taskSnapshots(run.RunID)[0].Status, taskSnapshots(run.RunID)[1].Status}
		}).Should(Equal([]string{"success", "success"}))
	})

	It("stops one task without stopping the tasks queued behind it", func() {
		runs := newFakeCommitRuns("one.go", "two.go")
		run := decodeRun(queueCommit("one.go"))
		Expect(queueCommit("two.go").Code).To(Equal(http.StatusAccepted))
		Eventually(runs.commands).Should(Equal([]string{"one.go"}))
		firstTask := taskSnapshots(run.RunID)[0]

		Expect(clickytask.ControlTask(GinkgoT().Context(), run.RunID, firstTask.ID, clickytask.ControlStop)).To(Succeed())

		Eventually(runs.commands).Should(Equal([]string{"one.go", "two.go"}))
		runs.release("two.go")
		Eventually(func() string { return taskSnapshots(run.RunID)[1].Status }).Should(Equal("success"))
	})

	It("stops the whole generation through its advertised group control", func() {
		runs := newFakeCommitRuns("one.go", "two.go")
		run := decodeRun(queueCommit("one.go"))
		Expect(queueCommit("two.go").Code).To(Equal(http.StatusAccepted))
		Eventually(runs.commands).Should(Equal([]string{"one.go"}))

		Expect(clickytask.ControlRun(GinkgoT().Context(), run.RunID, clickytask.ControlStop)).To(Succeed())

		Eventually(func() []string {
			tasks := taskSnapshots(run.RunID)
			return []string{tasks[0].Status, tasks[1].Status}
		}).Should(Equal([]string{"canceled", "canceled"}))
		Consistently(runs.commands).Should(Equal([]string{"one.go"}))
	})

	It("cancels every dependent task after a failed commit", func() {
		runs := newFakeCommitRuns("one.go", "two.go", "three.go")
		runs.failOn("one.go")
		run := decodeRun(queueCommit("one.go"))
		Expect(queueCommit("two.go").Code).To(Equal(http.StatusAccepted))
		Expect(queueCommit("three.go").Code).To(Equal(http.StatusAccepted))
		Eventually(runs.commands).Should(Equal([]string{"one.go"}))

		runs.release("one.go")

		Eventually(func() []string {
			tasks := taskSnapshots(run.RunID)
			return []string{tasks[0].Status, tasks[1].Status, tasks[2].Status}
		}).Should(Equal([]string{"failed", "canceled", "canceled"}))
		Consistently(runs.commands).Should(Equal([]string{"one.go"}))
	})

	It("rejects files already owned by an active task in the project generation", func() {
		newFakeCommitRuns("one.go")
		Expect(queueCommit("one.go").Code).To(Equal(http.StatusAccepted))

		duplicate := queueCommit("one.go")

		Expect(duplicate.Code).To(Equal(http.StatusConflict))
		Expect(duplicate.Body.String()).To(ContainSubstring("one.go"))
	})

	It("snapshots the selected working copy without changing the real index", func() {
		runs := newFakeCommitRuns("one.go")
		dir := gavelCommitQueue(server).workDir
		writeDiffFile(dir, "one.go", "working copy\n")
		before := gitText(dir, "diff", "--cached")
		run := decodeRun(queueCommit("one.go"))
		Eventually(runs.commands).Should(Equal([]string{"one.go"}))

		Expect(gitText(dir, "diff", "--cached")).To(Equal(before))
		entries := commitGroupSnapshot(run.RunID).Details.(projectCommitGroupDetails).Entries
		Expect(entries).To(HaveLen(1))
		Expect(entries[0].IndexPatch).To(BeAnExistingFile())
		Expect(os.ReadFile(entries[0].IndexPatch)).To(ContainSubstring("+working copy"))
		Expect(runs.arguments()).To(Equal([][]string{{"commit", "--work-dir", dir, "--index-patch", entries[0].IndexPatch}}))
		runs.release("one.go")
	})

	It("rejects stale line selections before starting a commit", func() {
		runs := newFakeCommitRuns()
		recorder := postCommitQueue(server, map[string]any{
			"action": "commit", "files": []string{"one.go"},
			"selections": map[string]any{"one.go": map[string]any{
				"revision": "stale", "lines": []any{map[string]any{"side": "new", "line": 1}},
			}},
		})
		Expect(recorder.Code).To(Equal(http.StatusBadRequest))
		Expect(recorder.Body.String()).To(ContainSubstring("one.go"))
		Expect(runs.commands()).To(BeEmpty())
		Expect(gitText(gavelCommitQueue(server).workDir, "diff", "--cached", "--name-only")).To(Equal("four.go\none.go\nthree.go\ntwo.go\n"))
	})

	It("rejects files that are not current project changes", func() {
		newFakeCommitRuns()
		recorder := queueCommit("missing.go")
		Expect(recorder.Code).To(Equal(http.StatusBadRequest))
		Expect(recorder.Body.String()).To(ContainSubstring("missing.go"))
	})

	It("starts a fresh generation after the previous one drains", func() {
		runs := newFakeCommitRuns("one.go", "two.go")
		first := decodeRun(queueCommit("one.go"))
		runs.release("one.go")
		Eventually(func() string { return taskSnapshots(first.RunID)[0].Status }).Should(Equal("success"))

		second := decodeRun(queueCommit("two.go"))

		Expect(second.RunID).NotTo(Equal(first.RunID))
		Eventually(runs.commands).Should(Equal([]string{"one.go", "two.go"}))
		runs.release("two.go")
	})

	It("identifies the new task within its run for optimistic staging", func() {
		newFakeCommitRuns("one.go")
		recorder := queueCommit("one.go")
		Expect(recorder.Code).To(Equal(http.StatusAccepted), recorder.Body.String())
		var response map[string]any
		Expect(json.Unmarshal(recorder.Body.Bytes(), &response)).To(Succeed())
		run := decodeRun(recorder)
		Expect(response).To(Equal(map[string]any{"runId": run.RunID, "taskId": taskSnapshots(run.RunID)[0].ID}))
	})
})
