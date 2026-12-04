package serve

import (
	"context"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("gavel-run phases", func() {
	const source = "package main\n\nfunc main() {}\n"
	canned := testui.Snapshot{Tests: []parsers.Test{{Name: "TestOffloaded", Package: "example.com/acme", Passed: true}}}

	DescribeTable("reports each phase of an offloaded run as it starts, up to the one that failed",
		func(child *fakeChild, wantErr bool, want []string) {
			f := newRunFixture()
			f.serve(Options{RepoDir: GinkgoT().TempDir(), GavelPath: "/opt/gavel/bin/gavel", RunCommand: child.run})
			gitRoot, sha := committedRepo(source)
			var phases []string
			_, _, err := remote.Run(context.Background(), remote.RunOptions{
				Runner: f.runner(), Name: "local", ClientVersion: testVersion, GitRoot: gitRoot, Stderr: GinkgoWriter,
				Job:     remote.Job{Kind: remote.KindTest, SHA: sha, Frameworks: []string{"go"}},
				OnPhase: func(phase remote.Phase) { phases = append(phases, phase.Name+" "+phase.Detail) },
			})
			Expect(err != nil).To(Equal(wantErr), "run error: %v", err)
			Expect(phases).To(HaveLen(len(want)))
			for i, prefix := range want {
				Expect(phases[i]).To(HavePrefix(prefix))
			}
		},
		Entry("a run that delivers its result", newFakeChild(&canned, 0), false,
			[]string{"connect 127.0.0.1:", "handshake " + testVersion, "push ", "running ", "result ", "shutdown "}),
		Entry("a child that exits without a result", newFakeChild(nil, 2), true,
			[]string{"connect 127.0.0.1:", "handshake " + testVersion, "push ", "running "}),
	)
})
