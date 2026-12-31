package remote

import (
	"github.com/flanksource/gavel/builder/workspace"
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = DescribeTable("says what a runner does", func(phase Phase, state, sentence string) {
	Expect([]string{phase.State(), phase.Sentence("builder")}).To(Equal([]string{state, sentence}))
},
	Entry("connecting", Phase{Name: PhaseConnect, Detail: "builder.lan:22"}, testui.RemotePreparing, "Connecting to builder"),
	Entry("connected", Phase{Name: PhaseHandshake}, testui.RemotePreparing, "Connecting to builder"),
	Entry("pushing", Phase{Name: PhasePush}, testui.RemotePreparing, "Sending your changes to builder"),
	Entry("syncing", Phase{Name: PhaseSync, Detail: "git"}, testui.RemotePreparing, "Sending your changes to builder"),
	Entry("next in line", Phase{Name: PhaseQueue, Queue: &workspace.Queue{Limit: 2}}, testui.RemoteQueued, "Waiting for builder: 2 of 2 slots busy, you're next"),
	Entry("further back", Phase{Name: PhaseQueue, Queue: &workspace.Queue{Ahead: 3, Limit: 2}}, testui.RemoteQueued, "Waiting for builder: 2 of 2 slots busy, 3 ahead of you"),
	Entry("queued on a builder that does not say where", Phase{Name: PhaseQueue}, testui.RemoteQueued, "Waiting for a free slot on builder"),
	Entry("preparing", Phase{Name: PhasePrepare}, testui.RemotePreparing, "Preparing the workspace on builder"),
	Entry("preparing for long", Phase{Name: PhasePrepare, Detail: "Downloading image layer 3 of 9: 120 of 812 MB"}, testui.RemotePreparing, "Preparing the workspace on builder: Downloading image layer 3 of 9: 120 of 812 MB"),
	Entry("running", Phase{Name: PhaseRunning}, testui.RemoteRunning, "Running on builder"),
	Entry("sending the result", Phase{Name: PhaseResult, Detail: "3KB"}, testui.RemoteRunning, "Running on builder"),
	Entry("stopping", Phase{Name: PhaseShutdown}, testui.RemoteRunning, "Running on builder"),
	Entry("done", Phase{Name: PhaseDone}, testui.RemoteDone, "Finished on builder"),
	Entry("failed", Phase{Name: PhaseFailed}, testui.RemoteFailed, "Failed on builder"),
)
