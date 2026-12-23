package fixtures

import (
	"context"
	"encoding/json"
	"io"
	"time"

	"github.com/flanksource/gavel/remote/runnerapi"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

type rejectingWorker struct {
	inProcessRunner
	stdin io.Reader
}

func (w *rejectingWorker) Exec(_ context.Context, req runnerapi.ExecRequest) (int, error) {
	w.stdin = req.Stdin
	_, err := io.WriteString(req.Stderr, "fixture worker input rejected")
	return 1, err
}

var _ = Describe("fixture step icons", func() {
	It("keeps presentation fields out of the strict remote request", func() {
		spec := StepSpec{ID: "ping", Kind: "go", Icon: "pulse", RunsOn: "linux"}
		step := &StepContext{Spec: spec, Test: FixtureTest{Name: "ping", Step: &spec}}
		remote := remoteStep{step: step}
		node, err := remote.node(context.Background())
		Expect(err).NotTo(HaveOccurred())
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		input, err := (&Runner{}).workerInput(ctx, workerRequest{Nodes: []*FixtureNode{node}})
		Expect(err).NotTo(HaveOccurred())
		Expect(string(input)).NotTo(ContainSubstring(`"icon"`))
		Expect(string(input)).NotTo(ContainSubstring(`"Deadline"`))
		Expect(step.Test.Step.Icon).To(Equal("pulse"))
	})

	It("ends stdin cleanly for a delayed copy after the worker rejects its request", func() {
		worker := &rejectingWorker{}
		_, err := (&Runner{}).runWorker(context.Background(), []byte("{}"), &runnerWorker{runner: worker})
		Expect(err).To(MatchError(ContainSubstring("fixture worker input rejected")))
		input, err := io.ReadAll(worker.stdin)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(input)).To(Equal("{}"))
	})

	It("carries the authored icon through queued and completed step metadata", func() {
		spec, err := splitStep(json.RawMessage(`{"id":"ping","icon":"pulse","exec":"true"}`))
		Expect(err).NotTo(HaveOccurred())
		Expect(spec.Config).To(MatchJSON(`{"exec":"true"}`))
		child := &FixtureNode{Name: "ping", Type: TestNode, Test: &FixtureTest{Step: &spec}}
		tracker := newExecutionTracker(&FixtureNode{Children: []*FixtureNode{child}}, GinkgoT().TempDir(), nil, nil)
		want := StepRef{ID: "ping", Kind: "exec", Icon: "pulse"}
		Expect(tracker.root.Children[0].Step).To(Equal(&want))
		var result FixtureResult
		stampStepMetadata(&result, spec, nil, nil, nil, nil)
		Expect(result.Metadata["step"]).To(Equal(want))
	})
})
