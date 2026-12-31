package types

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
)

var _ = Describe("exec step workflow commands", func() {
	run := func(body string) fixtures.FixtureResult {
		GinkgoHelper()
		results, _, err := fixtures.RunNodes(context.Background(), parseYAMLDocument(body), fixtures.RunOptions{WorkDir: GinkgoT().TempDir()})
		Expect(err).ToNot(HaveOccurred())
		Expect(results).To(HaveLen(1))
		return results[0]
	}
	children := func(result fixtures.FixtureResult) []string {
		var out []string
		for _, child := range result.Children {
			out = append(out, string(child.Results.Status)+" "+child.Name)
		}
		return out
	}

	It("fails a command that exits 0 after printing ::error, keeping only its plain output", func() {
		result := run(`
kind: Fixture
steps:
  - id: check
    kind: exec
    script: |
      echo building
      echo '::error file=main.go,line=7::undefined: foo'
`)
		Expect(result.Status).To(Equal(task.StatusFAIL))
		Expect(result.Error).To(Equal("1 error finding(s), 0 other: ::error: undefined: foo"))
		Expect(result.Stdout).To(Equal("building\n"))
		Expect(children(result)).To(Equal([]string{string(task.StatusFAIL) + " ::error: undefined: foo"}))
	})

	It("warns a command that printed ::warning, still running its cel and exports over the stripped stdout", func() {
		result := run(`
kind: Fixture
steps:
  - id: build
    kind: exec
    script: |
      echo '::group::Compile'
      echo '::warning title=Deprecated::flag -x'
      echo '::progress::1/1'
      echo 'version=1.2'
      echo '::endgroup::'
    cel: "!stdout.contains('::warning') && stdout.contains('::group::Compile')"
    export: { VERSION: "{{ .outputs.stdout | strings.TrimSpace }}" }
`)
		Expect(result.Status).To(Equal(task.StatusWarning), result.Error+result.CELTrace)
		Expect(result.Error).To(Equal("1 warning finding(s)"))
		Expect(result.CELResult).To(BeTrue())
		Expect(result.Stdout).To(Equal("::group::Compile\nversion=1.2\n::endgroup::\n"))
		Expect(result.Log).To(Equal("::group::Compile\n::warning title=Deprecated::flag -x\n::progress::1/1\nversion=1.2\n::endgroup::\n"))
		Expect(children(result)).To(Equal([]string{string(task.StatusWarning) + " Deprecated: flag -x"}))
		Expect(result.Metadata["exports"]).To(HaveKey("VERSION"))
	})

	It("reads workflow commands from a pty's output", func() {
		result := run(`
kind: Fixture
steps:
  - id: tty
    kind: exec
    terminal: pty
    script: "echo '::notice::from a terminal'; echo done"
    cel: "stdout.contains('done') && !stdout.contains('::notice')"
`)
		Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
		Expect(children(result)).To(Equal([]string{string(task.StatusPASS) + " ::notice: from a terminal"}))
	})

	It("drains a fixture command while live progress publication is blocked", func() {
		workDir := GinkgoT().TempDir()
		path := filepath.Join(workDir, "stage.fixture.yaml")
		Expect(os.WriteFile(path, []byte(`
kind: Fixture
steps:
  - id: stage
    kind: exec
    foreach: "['malawi', 'kenya', 'botswana', 'uganda']"
    concurrency: 4
    timeout: 15s
    script: |
      printf '%s\n' '::description::Reading saved result' '::progress::1/2' >&2
      while [ ! -f publisher-ready ]; do sleep 0.01; done
      printf '%s\n' '{"status":"staged"}'
      printf '%s\n' '::progress::2/2' '::status::Staged' >&2
    cel: json.status == 'staged'
`), 0o600)).To(Succeed())
		file, err := fixtures.ParseFixtureFile(path, fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		release := make(chan struct{})
		var releaseOnce sync.Once
		unblock := func() { releaseOnce.Do(func() { close(release) }) }
		DeferCleanup(unblock)
		blocked := make(chan struct{})
		var sinkBlocked bool
		var published []fixtures.ExecutionSnapshot
		sink := func(_ context.Context, snapshot fixtures.ExecutionSnapshot) error {
			published = append(published, snapshot)
			for _, item := range snapshot.Root.Children[0].Children[0].Children {
				if len(item.Output) > 0 && !sinkBlocked {
					if err := os.WriteFile(filepath.Join(workDir, "publisher-ready"), nil, 0o600); err != nil {
						return err
					}
					sinkBlocked = true
					close(blocked)
					<-release
					break
				}
			}
			return nil
		}
		type outcome struct {
			results []fixtures.FixtureResult
			err     error
		}
		finished := make(chan outcome, 1)
		go func() {
			results, _, err := fixtures.RunNodes(fixtures.WithProgressSink(context.Background(), sink), []*fixtures.FixtureNode{file}, fixtures.RunOptions{WorkDir: workDir})
			finished <- outcome{results, err}
		}()
		Eventually(blocked, 5*time.Second).Should(BeClosed())
		Consistently(finished, 2500*time.Millisecond).ShouldNot(Receive())
		unblock()
		var run outcome
		Eventually(finished, 8*time.Second).Should(Receive(&run))
		Expect(run.err).NotTo(HaveOccurred())
		Expect(run.results).To(HaveLen(1))
		Expect(run.results[0].Children).To(HaveLen(4))
		for _, child := range run.results[0].Children {
			result := child.Results
			Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
			Expect(result.CELResult).To(BeTrue())
			Expect(result.Stdout).To(Equal("{\"status\":\"staged\"}\n"))
			Expect(result.Log).To(ContainSubstring("::status::Staged"))
		}
		Expect(published[len(published)-1].Summary.Passed).To(Equal(4))
		for i := 1; i < len(published); i++ {
			Expect(published[i].Iteration).To(BeNumerically(">", published[i-1].Iteration))
		}
	})
})
