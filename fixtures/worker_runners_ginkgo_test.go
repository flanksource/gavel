package fixtures

import (
	"bytes"
	"encoding/json"
	"path/filepath"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("isolated worker runners", func() {
	BeforeEach(func() { DeferCleanup(DefaultKinds.Replace(hostProbeKind{})) })

	run := func(wio WorkerIO) workerEvent {
		dir := GinkgoT().TempDir()
		test := &FixtureTest{Name: "host_probe", SourceDir: dir, Step: &StepSpec{position: 2, Kind: "host_probe", RunsOn: "linux", Config: json.RawMessage(`{}`)}}
		request, err := json.Marshal(workerRequest{Nodes: []*FixtureNode{{Name: test.Name, Type: TestNode, Test: test, Origin: &FixtureOrigin{Kind: "step", RowIndex: 2}}},
			NodeOptions: &RunOptions{WorkDir: dir, Runners: runnerSet{"linux": &inProcessRunner{name: "linux", root: filepath.Join(dir, "box")}}}})
		Expect(err).NotTo(HaveOccurred())
		Expect(string(request)).NotTo(ContainSubstring(`"position"`))
		var output bytes.Buffer
		wio.Input, wio.Output = bytes.NewReader(request), &output
		Expect(RunWorker(wio)).To(Succeed())
		decoder := json.NewDecoder(&output)
		for {
			var event workerEvent
			Expect(decoder.Decode(&event)).To(Succeed())
			if event.Kind == "result" {
				Expect(event.Results).To(HaveLen(1))
				return event
			}
		}
	}

	It("resolves a step's runsOn through the worker's own runners, since RunOptions.Runners does not cross the process", func() {
		event := run(WorkerIO{Runners: runnerSet{"linux": &inProcessRunner{name: "linux"}}})
		Expect(event.Results[0].Status).To(Equal(task.StatusPASS), event.Results[0].Error)
		Expect(event.Snapshot.Root.Children[0].Step).To(Equal(&StepRef{Kind: "host_probe", Position: 2}))
		Expect(event.Results[0].Metadata["step"]).To(HaveKeyWithValue("position", float64(2)))
	})

	It("fails the step when the worker was given no runners", func() {
		event := run(WorkerIO{})
		Expect(event.Results[0].Error).To(ContainSubstring("this run has no remote runners"))
	})
})
