package fixturerun

import (
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("run records", func() {
	started := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	alive := func(pids ...int) func(Record) bool {
		return func(r Record) bool {
			for _, p := range pids {
				if p == r.PID {
					return true
				}
			}
			return false
		}
	}

	It("reads back what it wrote, newest first, with each run's state", func() {
		dir := GinkgoT().TempDir()
		code := 0
		Expect(WriteRecord(dir, Record{ID: "a", PID: 10, Port: 4000, Started: started})).To(Succeed())
		Expect(WriteRecord(dir, Record{ID: "b", PID: 11, Started: started.Add(time.Minute)})).To(Succeed())
		Expect(WriteRecord(dir, Record{ID: "c", PID: 12, Started: started.Add(2 * time.Minute), ExitCode: &code})).To(Succeed())
		Expect(WriteRecord(dir, Record{ID: "d", PID: 13, Port: 4001, Started: started.Add(3 * time.Minute)})).To(Succeed())

		records, err := ReadRecords(dir, alive(10, 11, 12))
		Expect(err).NotTo(HaveOccurred())
		Expect(records).To(Equal([]Record{
			{ID: "d", PID: 13, Port: 4001, Started: started.Add(3 * time.Minute), State: StateLost},
			{ID: "c", PID: 12, Started: started.Add(2 * time.Minute), ExitCode: &code, State: StateExited},
			{ID: "b", PID: 11, Started: started.Add(time.Minute), State: StateStarting},
			{ID: "a", PID: 10, Port: 4000, Started: started, State: StateRunning},
		}))
	})

	It("has no runs in a directory that does not exist yet", func() {
		records, err := ReadRecords(GinkgoT().TempDir()+"/missing", alive())
		Expect(err).NotTo(HaveOccurred())
		Expect(records).To(BeEmpty())
	})

	It("refuses a run id that is not a plain file name", func() {
		Expect(WriteRecord(GinkgoT().TempDir(), Record{ID: "../x"})).To(MatchError(ContainSubstring("run id")))
	})

	Describe("Select", func() {
		records := []Record{{ID: "new", Started: started.Add(time.Hour)}, {ID: "old", Started: started}}

		It("takes the newest run without an id", func() {
			Expect(Select(records, "")).To(HaveField("ID", "new"))
		})

		It("takes the run the id names", func() {
			Expect(Select(records, "old")).To(HaveField("ID", "old"))
		})

		It("fails naming the runs it has", func() {
			_, err := Select(records, "gone")
			Expect(err).To(MatchError(ContainSubstring(`no detached fixture run "gone" (runs: new, old)`)))
			_, err = Select(nil, "")
			Expect(err).To(MatchError(ContainSubstring("no detached fixture runs")))
		})
	})
})
