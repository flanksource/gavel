package fixtures_test

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/traces"

	// Registers the step connection catalog a setup without a database
	// resolves its references through.
	_ "github.com/flanksource/gavel/fixtures/kinds/dbconn"
	// Registers the exec kind.
	_ "github.com/flanksource/gavel/fixtures/types"
)

// copyRunner is a remote runner rooted at its own directory: SyncUp copies
// the host tree into it, SyncDown copies its out/ back, and Exec runs the real
// stdio worker in this process.
type copyRunner struct {
	runnerapi.Runner
	root string
}

func (t copyRunner) Name() string { return "box" }
func (t copyRunner) Platform() runnerapi.Platform {
	return runnerapi.Platform{OS: "linux", Arch: "amd64"}
}
func (t copyRunner) SourceDir() string { return t.root }
func (t copyRunner) GavelPath() string { return "gavel" }
func (t copyRunner) Syncer() string    { return "copy" }
func (t copyRunner) SyncUp(_ context.Context, local string, _ []string) error {
	if err := copyTree(local, t.root); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(t.root, ".runner"), []byte("on-box"), 0o600)
}
func (t copyRunner) SyncDown(_ context.Context, local string, paths []string) error {
	if paths != nil {
		for _, p := range paths {
			if err := copyTree(filepath.Join(t.root, p), filepath.Join(local, p)); err != nil {
				return err
			}
		}
		return nil
	}
	return copyTree(filepath.Join(t.root, "out"), filepath.Join(local, "out"))
}
func (t copyRunner) CopyFile(_ context.Context, local, remote string, mode os.FileMode) error {
	data, err := os.ReadFile(local)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(remote), 0o700); err != nil {
		return err
	}
	return os.WriteFile(remote, data, mode)
}
func (t copyRunner) RemoveAll(_ context.Context, remote string) error {
	return safefs.SafeRemove(remote, safefs.RemoveContext{AllowedRoot: t.root})
}
func (t copyRunner) Exec(_ context.Context, req runnerapi.ExecRequest) (int, error) {
	if err := fixtures.RunWorker(fixtures.WorkerIO{Input: req.Stdin, Output: req.Stdout, Stdio: true}); err != nil {
		fmt.Fprintln(req.Stderr, err)
		return 1, nil
	}
	return 0, nil
}

type oneRunner struct{ runner runnerapi.Runner }

func (o oneRunner) Has(name string) bool { return name == o.runner.Name() }
func (o oneRunner) Resolve(context.Context, string) (runnerapi.Runner, error) {
	return o.runner, nil
}

func copyTree(from, to string) error {
	return filepath.WalkDir(from, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return os.MkdirAll(filepath.Join(to, rel), 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(to, rel), data, 0o600)
	})
}

const remoteFixture = `kind: Fixture
steps:
  - id: prep
    exec: printf hello > in.txt
  - id: build
    runsOn: box
    exec: mkdir -p out && cat in.txt > out/x && cat .runner
  - id: check
    exec: printf '%s/' "{{ .steps.build.stdout }}" && cat out/x
`

const remoteSyncFixture = `kind: Fixture
steps:
  - id: prep
    kind: exec
    env: {PRIVATE_INPUT: "{{.tmp}}/context"}
    script: |
      mkdir -p .tmp/input
      mkdir "$PRIVATE_INPUT"
      printf context > "$PRIVATE_INPUT/environment.yaml"
      printf hello > .tmp/input/message
      printf '{"directory":".tmp/input"}'
  - id: build
    runsOn: box
    sync:
      up: ["{{.prep.json.directory}}"]
      down: [.tmp/output]
      private: "{{.tmp}}/context"
    exec: mkdir -p .tmp/output out && cat .tmp/input/message "$GAVEL_SYNC_PRIVATE/environment.yaml" > .tmp/output/result && touch out/excluded
  - id: check
    exec: cat .tmp/output/result
    cel: stdout == 'hellocontext'
`

// remoteCredsFixture prepares an AWS connection on the host (runsOn: local,
// the default) whose credentials file a remote step reads.
const remoteCredsFixture = `kind: Fixture
setup:
  connections:
    aws: {accessKey: {value: example-access}, secretKey: {value: example-secret}, region: eu-west-1}
steps:
  - id: creds
    runsOn: box
    exec: mkdir -p out && echo "$AWS_SHARED_CREDENTIALS_FILE" && cat "$AWS_SHARED_CREDENTIALS_FILE"
`

// remoteParamsSetupFixture renders its setup from params on the host: the AWS
// connection is prepared there (runsOn: local, the default), the OpenSearch
// one is left for the runner to resolve from its own .connections catalog.
const remoteParamsSetupFixture = `kind: Fixture
params: {type: object, properties: {region: {type: string}}, required: [region]}
setup:
  connections:
    aws: {accessKey: {value: example-access}, secretKey: {value: example-secret}, region: "{{.params.region}}"}
    opensearch: {connection: connection://box-search, runsOn: remote}
steps:
  - id: search
    runsOn: box
    exec: mkdir -p out && printenv AWS_DEFAULT_REGION && printenv OPENSEARCH_URLS && cat "$AWS_SHARED_CREDENTIALS_FILE"
`

// boxSearchConnection is the OpenSearch connection only the runner's
// .connections catalog defines.
const boxSearchConnection = `apiVersion: mission-control.flanksource.com/v1
kind: Connection
metadata:
  name: box-search
spec:
  type: opensearch
  url:
    value: https://search.box:9200
`

var _ = Describe("remote fixture steps", func() {
	const region = "eu-west-1"

	run := func(fixture string, local, remote string) []fixtures.FixtureResult {
		file := filepath.Join(local, "remote.fixture.yaml")
		Expect(os.WriteFile(file, []byte(fixture), 0o600)).To(Succeed())
		tree, err := fixtures.ParseFixtureFile(file, fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		results, _, err := fixtures.RunNodes(context.Background(), []*fixtures.FixtureNode{tree},
			fixtures.RunOptions{WorkDir: local, Runners: oneRunner{copyRunner{root: remote}}, Params: map[string]any{"region": region}})
		Expect(err).NotTo(HaveOccurred())
		return results
	}
	resultOf := func(results []fixtures.FixtureResult, name string) fixtures.FixtureResult {
		GinkgoHelper()
		for _, result := range results {
			if result.Name == name {
				return result
			}
		}
		Fail("no result named " + name)
		return fixtures.FixtureResult{}
	}

	It("renders extra paths on the host and downloads only the step's selected output", func() {
		local, remote := GinkgoT().TempDir(), GinkgoT().TempDir()
		results := run(remoteSyncFixture, local, remote)
		Expect(resultOf(results, "check").Status).To(Equal(task.StatusPASS))
		Expect(os.ReadFile(filepath.Join(local, ".tmp/output/result"))).To(Equal([]byte("hellocontext")))
		Expect(filepath.Join(local, "out/excluded")).NotTo(BeAnExistingFile())
		Expect(os.ReadDir(filepath.Join(remote, ".gavel", "creds"))).To(BeEmpty())
	})

	Describe("a setup rendered from params", func() {
		BeforeEach(func() { GinkgoT().Setenv("XDG_CONFIG_HOME", GinkgoT().TempDir()) })

		It("prepares its local connections on the host and hands its runsOn: remote ones to the runner, which resolves them from its own catalog", func() {
			local, remote := GinkgoT().TempDir(), GinkgoT().TempDir()
			Expect(os.MkdirAll(filepath.Join(remote, ".connections"), 0o700)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(remote, ".connections", "box-search.yaml"), []byte(boxSearchConnection), 0o600)).To(Succeed())

			search := resultOf(run(remoteParamsSetupFixture, local, remote), "search")
			Expect(search.Status).To(Equal(task.StatusPASS), search.Error)
			Expect(search.Stdout).To(HavePrefix(region + "\n" + `["https://search.box:9200"]` + "\n"))
			Expect(search.Stdout).To(ContainSubstring("aws_access_key_id = example-access"))
		})

		It("fails a runsOn: remote reference the runner cannot resolve, naming it and the ways to provide it", func() {
			// The step never runs to create out/, which the copy runner syncs down.
			local := GinkgoT().TempDir()
			Expect(os.Mkdir(filepath.Join(local, "out"), 0o700)).To(Succeed())
			search := resultOf(run(remoteParamsSetupFixture, local, GinkgoT().TempDir()), "search")
			Expect(search.Status).To(Equal(task.StatusERR))
			Expect(search.Error).To(And(ContainSubstring(`connection "connection://box-search"`),
				ContainSubstring("ship a .connections catalog file"), ContainSubstring("runsOn: local")))
		})
	})

	It("hands a remote step the host-prepared setup connection's credentials, copied to the runner and removed after", func() {
		local, remote := GinkgoT().TempDir(), GinkgoT().TempDir()
		results := run(remoteCredsFixture, local, remote)

		Expect(results).NotTo(BeEmpty())
		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error)
		Expect(results[0].Stdout).To(MatchRegexp(`^` + regexp.QuoteMeta(local) + `/\.gavel/creds/[0-9a-f]+/AWS_SHARED_CREDENTIALS_FILE/`))
		Expect(results[0].Stdout).To(ContainSubstring("aws_access_key_id = example-access"))
		Expect(filepath.Join(remote, ".gavel", "creds")).To(BeADirectory())
		entries, err := os.ReadDir(filepath.Join(remote, ".gavel", "creds"))
		Expect(err).NotTo(HaveOccurred())
		Expect(entries).To(BeEmpty())
	})

	It("traces a remote step on the runner and lands its trace in the host's store", func() {
		local, remote := GinkgoT().TempDir(), GinkgoT().TempDir()
		server := traceServer()
		// The copy runner syncs the whole work dir up: a live store there would
		// hand it the store's socket.
		host, err := traces.Open(GinkgoT().TempDir(), traces.RunID(time.Now()))
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { _ = host.Close(context.Background()) })
		file := filepath.Join(local, "remote.fixture.yaml")
		Expect(os.WriteFile(file, []byte(fmt.Sprintf(`kind: Fixture
steps:
  - id: call
    runsOn: box
    traces: [{kind: http_proxy}]
    exec: curl -sS -o /dev/null %s/on-runner && mkdir -p out
    cel: http_proxy.entries == 1
`, server.URL)), 0o600)).To(Succeed())
		runner, err := fixtures.NewRunner(fixtures.RunnerOptions{Paths: []string{file}, WorkDir: local,
			Runners: oneRunner{copyRunner{root: remote}}, TraceHost: host})
		Expect(err).NotTo(HaveOccurred())
		tree, _ := runner.Run()
		Expect(tree).NotTo(BeNil())
		var result fixtures.FixtureResult
		tree.Walk(func(node *fixtures.FixtureNode) {
			if node.Test != nil && node.Test.Name == "call" && node.Results != nil {
				result = *node.Results
			}
		})
		Expect(result.Status).To(Equal(task.StatusPASS), result.Error)
		Expect(result.Traces).To(ConsistOf(HaveField("RunID", host.RunID())))
		Expect(requestPaths(result)).To(Equal([]string{"/on-runner"}))
		summary, err := host.Summarize(context.Background(), result.Traces[0].TraceRef)
		Expect(err).NotTo(HaveOccurred())
		Expect(summary).To(HaveKeyWithValue("count", BeNumerically("==", 1)))
	})

	It("runs a step on its runner between local steps and lands its stdout and synced-back files", func() {
		local, remote := GinkgoT().TempDir(), GinkgoT().TempDir()
		results := run(remoteFixture, local, remote)

		Expect(results).To(HaveLen(3))
		for _, result := range results {
			Expect(result.Status).To(Equal(task.StatusPASS), result.Name+": "+result.Error)
		}
		report := results[1].Metadata["runsOn"].(fixtures.RunsOnReport)
		Expect([]string{report.Runner, report.Syncer}).To(Equal([]string{"box", "copy"}))
		Expect(report.Phases).To(ContainElement(HaveField("Name", "Downloading results")))
		Expect(results[2].Stdout).To(Equal("on-box/hello"))
		Expect(filepath.Join(local, ".runner")).NotTo(BeAnExistingFile())
	})
})
