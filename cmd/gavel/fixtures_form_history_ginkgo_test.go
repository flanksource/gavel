package main

import (
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/form"
	"github.com/flanksource/gavel/snapshots"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

var _ = Describe("fixture form history", func() {
	const file = "purge.fixture.yaml"
	started := time.Date(2026, 12, 1, 8, 0, 0, 0, time.UTC)
	var stateRoot string
	save := func(minute int, file, step, state string, values map[string]any) string {
		at := started.Add(time.Duration(minute) * time.Minute)
		path, err := snapshots.SavePerRun(stateRoot, &testui.Snapshot{
			Metadata: &testui.SnapshotMetadata{Started: at, Ended: at.Add(time.Second), Rerun: &fixtures.RerunBase{Cwd: stateRoot}},
			Tests: []parsers.Test{{Name: file, Framework: parsers.Fixture, File: file, Children: []parsers.Test{{
				Name: step, Framework: parsers.Fixture, File: file, Passed: true,
				Detail: map[string]any{"step": map[string]any{"id": step}, "form": map[string]any{"state": state, "values": values}},
			}}}},
		}, at, "")
		Expect(err).NotTo(HaveOccurred())
		return snapshots.SnapshotStem(filepath.Base(path))
	}
	history := func(step string) []testui.FormAnswers {
		answers, err := fixtureFormHistory(stateRoot)(testui.FormHistoryRequest{File: filepath.Join(stateRoot, file), Step: step})
		Expect(err).NotTo(HaveOccurred())
		return answers
	}
	BeforeEach(func() { stateRoot = GinkgoT().TempDir() })

	It("offers each distinct answer once, newest first, named by the newest run that used it", func() {
		save(0, file, "params", form.FormAnswered, map[string]any{"db": "lab"})
		uat := save(1, file, "params", form.FormSupplied, map[string]any{"db": "uat"})
		lab := save(2, file, "params", form.FormAnswered, map[string]any{"db": "lab"})

		Expect(history("params")).To(Equal([]testui.FormAnswers{
			{RunID: lab, Started: started.Add(2 * time.Minute), Values: map[string]any{"db": "lab"}},
			{RunID: uat, Started: started.Add(time.Minute), Values: map[string]any{"db": "uat"}},
		}))
	})

	It("leaves out unanswered and rejected forms, other steps and other files", func() {
		save(0, file, "params", form.FormUnanswered, map[string]any{"db": "a"})
		save(1, file, "params", form.FormRejected, map[string]any{"db": "b"})
		save(2, file, "approval", form.FormAnswered, map[string]any{"db": "c"})
		save(3, "nested/"+file, "params", form.FormAnswered, map[string]any{"db": "d"})
		save(4, "other.fixture.yaml", "params", form.FormAnswered, map[string]any{"db": "e"})

		Expect(history("params")).To(BeEmpty())
	})

	It("finds an answer beyond the first page of runs and stops at the limit", func() {
		for i := range formHistoryPage + 2 {
			save(i+20, "other.fixture.yaml", "params", form.FormAnswered, map[string]any{"db": "x"})
		}
		for i := range formHistoryAnswers + 2 {
			save(i, file, "params", form.FormAnswered, map[string]any{"n": float64(i)})
		}

		answers := history("params")

		Expect(answers).To(HaveLen(formHistoryAnswers))
		Expect(answers[0].Values).To(Equal(map[string]any{"n": float64(formHistoryAnswers + 1)}))
	})

	It("is empty in a workspace that never ran", func() {
		Expect(history("params")).To(BeEmpty())
	})
})
