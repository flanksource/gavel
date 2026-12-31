package main

import (
	"context"

	"github.com/flanksource/clicky"
	clickytask "github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/router"
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/types"
)

var _ = It("follows tests that wait for others to free this machine's slots, on the page too, until they have run", func() {
	previous := localWaitNotice
	localWaitNotice = 0
	DeferCleanup(func() { localWaitNotice = previous; clicky.ClearGlobalTasks() })
	server := testui.NewServer()
	r := &offloadRouter{offload: &remoteOffload{ui: server}, groups: map[string]*clickytask.Group{}}
	shown := func() []testui.RemoteWork { return server.Snapshot().Status.RemoteWork }
	var waiting, running []testui.RemoteWork
	here := &localTarget{router: r, kind: job.KindTest, route: func(shard int) int { return shard + 5 }}
	here.run = func(context.Context, router.Shard) (router.Report, error) {
		if running == nil {
			running = shown()
		}
		here.observe(true) // held by this run itself
		here.observe(true)
		return router.Report{}, nil
	}
	lines := plainLines(func() {
		for range 3 {
			here.observe(true)
		}
		waiting = shown()
		here.observe(false)
		for range 2 {
			_, err := here.Run(context.Background(), router.Shard{ID: 2, Units: []router.Unit{{Kind: job.KindTest, Name: "vitest", Path: "web"}}})
			Expect(err).NotTo(HaveOccurred())
		}
	})
	Expect(lines).To(Equal([]string{"Waiting for a free slot on this machine", "Running on this machine (vitest web)", "Finished on this machine (vitest web)"}))
	row := func(state string, route int) types.GomegaMatcher {
		return HaveExactElements(And(HaveField("ID", "local/shard-1"), HaveField("Runner", "local"), HaveField("State", state), HaveField("Route", route)))
	}
	Expect(waiting).To(row(testui.RemoteQueued, 0))
	Expect(running).To(row(testui.RemoteRunning, 7))
	Expect(shown()).To(row(testui.RemoteDone, 7))

	here.observe(true)
	here.observe(true)
	Expect(shown()).To(HaveLen(2))
	here.giveUp()
	Expect(shown()).To(row(testui.RemoteDone, 7), "work that went elsewhere waits here no more")
})
