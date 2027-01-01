package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/testrunner"
)

var _ = Describe("a UI's fixtures that events start", func() {
	var dir, plain, triggered string
	BeforeEach(func() {
		dir = GinkgoT().TempDir()
		plain, triggered = filepath.Join(dir, "plain.fixture.yaml"), filepath.Join(dir, "on.fixture.yaml")
		steps := "steps:\n  - {id: check, kind: exec, script: exit 0}\n"
		Expect(os.WriteFile(plain, []byte("kind: Fixture\n"+steps), 0600)).To(Succeed())
		Expect(os.WriteFile(triggered, []byte("kind: Fixture\non:\n  sources:\n    - {id: hook, kind: webhook, path: deploys}\n"+steps), 0600)).To(Succeed())
	})
	options := func(paths ...string) testrunner.RunOptions {
		opts, _ := fixtureUIRunOptions(fixtureUIRunRequest{Runner: &fixtures.RunnerOptions{Context: context.Background(), Paths: paths, WorkDir: dir}})
		return opts
	}

	It("are left out of its own run", func() {
		opts := options(plain, triggered)
		Expect(splitEventFixtures(&opts, false)).To(Succeed())
		Expect(opts.FixtureRunner.Paths).To(Equal([]string{plain}))
		Expect(opts.FixtureEvents).To(Equal([]string{triggered}))
	})

	It("leave a UI without any as it was", func() {
		opts := options("*.fixture.yaml")
		opts.FixtureRunner.Paths = []string{plain}
		Expect(splitEventFixtures(&opts, true)).To(Succeed())
		Expect(opts.FixtureEvents).To(BeEmpty())
	})

	It("cannot be detached", func() {
		opts := options(triggered)
		Expect(splitEventFixtures(&opts, true)).To(MatchError(ContainSubstring("--detach")))
	})

	It("cannot be run on a remote runner", func() {
		_, err := detachedRuns{}.start(context.Background(), detachedStart{Fixture: triggered, Cwd: dir})
		Expect(err).To(MatchError(ContainSubstring("--remote")))
	})

	It("rerun the batch on screen", func() {
		batch := &fixtures.EventBatch{ID: "b1"}
		runs := &eventRuns{}
		opts := options(plain)
		Expect(runs.again(opts).FixtureRunner).To(Equal(opts.FixtureRunner))
		runs.last.Store(&eventRun{file: triggered, batch: batch})
		again := runs.again(opts)
		Expect(again.FixtureRunner.Paths).To(Equal([]string{triggered}))
		Expect(again.FixtureRunner.Events).To(BeIdenticalTo(batch))
		Expect(opts.FixtureRunner.Paths).To(Equal([]string{plain}))
	})

	DescribeTable("--port", func(options fixtureUIOptions, want string) {
		if want == "" {
			Expect(options.validate()).To(Succeed())
			return
		}
		Expect(options.validate()).To(MatchError(ContainSubstring(want)))
	},
		Entry("is served by --ui", fixtureUIOptions{UI: true, Port: 9444}, ""),
		Entry("needs --ui", fixtureUIOptions{Port: 9444}, "needs --ui"),
		Entry("is a port", fixtureUIOptions{UI: true, Port: 70000}, "from 1 to 65535"),
	)
})

var _ = Describe("--event", func() {
	now := time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC)

	It("makes one batch of every event given", func() {
		batch, err := fixtureRunEvents([]string{`{"a":1}`, `[2]`}, now)
		Expect(err).NotTo(HaveOccurred())
		Expect(batch).To(Equal(&fixtures.EventBatch{ID: "cli-20261231T100000.000Z", Attempt: 1, Events: []fixtures.TriggerEvent{
			{ID: "1", Source: "cli", Time: now, JSON: json.RawMessage(`{"a":1}`), Content: `{"a":1}`},
			{ID: "2", Source: "cli", Time: now, JSON: json.RawMessage(`[2]`), Content: `[2]`},
		}}))
	})

	It("is no batch without events", func() {
		Expect(fixtureRunEvents(nil, now)).To(BeNil())
	})

	It("refuses what is not JSON", func() {
		_, err := fixtureRunEvents([]string{"event.json"}, now)
		Expect(err).To(MatchError(ContainSubstring("want a JSON document")))
	})
})
