package runner

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/builder/client"
	builderapi "github.com/flanksource/gavel/builder/workspace"
	"github.com/flanksource/gavel/remote/provision"
)

var _ = Describe("StatusSource", func() {
	It("reads a builder over the connection it kept, and over a new one when that has ended", func() {
		f := startBuilder()
		api := f.serveAPI()
		source := NewStatusSource(f.resolver(localRepo()))
		opts, err := source.Options()
		Expect(err).NotTo(HaveOccurred())
		read := func() provision.BuilderReading {
			GinkgoHelper()
			reading, err := opts.Builder(context.Background(), "builder")
			Expect(err).NotTo(HaveOccurred())
			return reading
		}
		Expect(read()).To(Equal(provision.BuilderReading{Slots: provision.BuilderSlots{Limit: 2}, Resources: &provision.BuilderResources{CPUs: 9, HostCPUs: 16}}))
		kept := source.builders["builder"].builder
		Expect(read().Slots.Limit).To(Equal(2))
		Expect(source.builders["builder"].builder).To(BeIdenticalTo(kept))

		// The transport itself repeats the first, which it lost on a used connection.
		api.lose(lostExchange{method: "GET", end: "/builder", times: 2})
		Expect(read().Slots.Limit).To(Equal(2))
		Expect(source.builders["builder"].builder).NotTo(BeIdenticalTo(kept))
		Expect(source.Close()).To(Succeed())
		Expect(source.builders).To(BeEmpty())
	})

	It("lists the user's jobs of every repository when the builder tells them", func() {
		f := startBuilder()
		f.serveAPI().elsewhere = []client.Job{{ID: "a", Repo: "acme/other", State: client.StateRunning, Description: "gavel lint"}}
		source := NewStatusSource(f.resolver(localRepo()))
		DeferCleanup(source.Close)
		opts, err := source.Options()
		Expect(err).NotTo(HaveOccurred())
		reading, err := opts.Builder(context.Background(), "builder")
		Expect(err).NotTo(HaveOccurred())
		Expect(reading.Jobs).To(Equal([]provision.BuilderJob{{ID: "a", Repo: "acme/other", State: provision.JobRunning, Description: "gavel lint"}}))
	})
})

var _ = Describe("StatusJob", func() {
	started := time.Now()
	DescribeTable("says what a job does and which state it is in", func(job client.Job, want provision.BuilderJob) {
		Expect(StatusJob(job)).To(Equal(want))
	},
		Entry("a test run", client.Job{ID: "a", State: client.StateRunning, Command: "gavel __run-job --stdio", Description: "gavel test git", Repo: "acme/app", Started: &started},
			provision.BuilderJob{ID: "a", State: provision.JobRunning, Command: "gavel __run-job --stdio", Description: "gavel test git", Repo: "acme/app", Started: &started}),
		Entry("one the builder could not describe, in line", client.Job{State: client.StateQueued, Command: "gavel __run-job --stdio", Description: "gavel __run-job --stdio", Queue: &builderapi.Queue{Ahead: 1, Limit: 2}},
			provision.BuilderJob{State: provision.JobQueued, Command: "gavel __run-job --stdio", Description: "gavel test or lint", Queue: &provision.JobQueue{Ahead: 1, Limit: 2}}),
		Entry("a preparation", client.Job{State: client.StateRunning, Command: "gavel __prepare", Description: "gavel __prepare"},
			provision.BuilderJob{State: provision.JobPreparing, Command: "gavel __prepare", Description: "Prepare workspace"}),
	)
})
