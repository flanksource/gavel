package router_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/flanksource/gavel/remote/router"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("history", func() {
	var path string
	var warnings []string
	warn := func(message string) { warnings = append(warnings, message) }
	took := func(units ...router.Unit) router.Report {
		report := router.Report{Durations: map[string]time.Duration{}}
		for _, unit := range units {
			report.Durations[unit.Key()] = 40 * time.Second
		}
		return report
	}

	BeforeEach(func() {
		path = filepath.Join(GinkgoT().TempDir(), "route", "project.json")
		warnings = nil
	})

	It("estimates from the best evidence it has", func() {
		history := router.OpenHistory(path, warn)
		a, b, c := goUnit("a"), goUnit("b"), goUnit("c")
		a.Fingerprint = "v1"
		Expect(history.Estimate(here, a)).To(Equal(router.Estimate{Duration: 10 * time.Second}), "nothing known")

		history.Record(here, []router.Unit{a}, router.Report{Durations: map[string]time.Duration{a.Key(): 40 * time.Second}})
		history.Record("builder", []router.Unit{b}, router.Report{Durations: map[string]time.Duration{b.Key(): 20 * time.Second}})
		Expect(history.Estimate(here, a)).To(Equal(router.Estimate{Duration: 100 * time.Millisecond, Warm: true}), "same fingerprint here")
		Expect(history.Estimate("builder", a)).To(Equal(router.Estimate{Duration: 40 * time.Second}), "average elsewhere")
		Expect(history.Estimate(here, c)).To(Equal(router.Estimate{Duration: 30 * time.Second}), "median of the framework")

		a.Fingerprint = "v2"
		Expect(history.Estimate(here, a)).To(Equal(router.Estimate{Duration: 40 * time.Second}), "average here")
		history.Record(here, []router.Unit{a}, router.Report{Durations: map[string]time.Duration{a.Key(): 20 * time.Second}, Uncached: []string{a.Key()}})
		Expect(history.Estimate(here, a)).To(Equal(router.Estimate{Duration: 30 * time.Second}), "moving average, and a failure is not warm")
		history.Record(here, []router.Unit{a}, router.Report{})
		Expect(history.Estimate(here, a)).To(Equal(router.Estimate{Duration: 100 * time.Millisecond, Warm: true}), "a cached run keeps the average")
	})

	It("learns from the shards a run finishes", func() {
		history, unit := router.OpenHistory(path, warn), goUnit("a", here)
		local := newFake(here, 1, 0)
		local.takes = func(router.Unit) time.Duration { return 25 * time.Second }
		bubble(func() {
			Expect(run(context.Background(), history, []router.Unit{unit}, local).err).NotTo(HaveOccurred())
		})
		Expect(history.Estimate(here, unit)).To(Equal(router.Estimate{Duration: 25 * time.Second}))
	})

	It("merges concurrent writers", func() {
		var writers sync.WaitGroup
		errs := make([]error, 8)
		histories := make([]*router.History, len(errs))
		for i := range histories {
			histories[i] = router.OpenHistory(path, warn)
		}
		for i, history := range histories {
			writers.Go(func() {
				unit := goUnit(fmt.Sprintf("pkg%d", i))
				history.Record(here, []router.Unit{unit}, router.Report{Durations: map[string]time.Duration{unit.Key(): time.Duration(i+1) * time.Second}})
				errs[i] = history.Save()
			})
		}
		writers.Wait()
		Expect(errs).To(HaveEach(BeNil()))
		merged := router.OpenHistory(path, warn)
		for i := range errs {
			Expect(merged.Estimate(here, goUnit(fmt.Sprintf("pkg%d", i))).Duration).To(Equal(time.Duration(i+1) * time.Second))
		}
		Expect(warnings).To(BeEmpty())
	})

	It("warns about a corrupt file and starts over", func() {
		Expect(os.MkdirAll(filepath.Dir(path), 0o700)).To(Succeed())
		Expect(os.WriteFile(path, []byte(`{"targets":`), 0o600)).To(Succeed())
		history := router.OpenHistory(path, warn)
		Expect(warnings).To(ConsistOf(ContainSubstring(path)))
		unit := goUnit("a")
		history.Record(here, []router.Unit{unit}, took(unit))
		Expect(history.Save()).To(Succeed())
		Expect(router.OpenHistory(path, warn).Estimate(here, unit).Duration).To(Equal(40 * time.Second))
		Expect(warnings).To(HaveLen(1))
	})

	It("drops units unused for 30 days, on other targets too", func() {
		age := func(days int) string { return time.Now().AddDate(0, 0, -days).Format(time.RFC3339) }
		stored := fmt.Sprintf(`{"targets":{"builder":{"test|go|old":{"lastRun":%q}},"local":{"test|go|old":{"lastRun":%q},"test|go|kept":{"lastRun":%q}}}}`,
			age(31), age(40), age(29))
		Expect(os.MkdirAll(filepath.Dir(path), 0o700)).To(Succeed())
		Expect(os.WriteFile(path, []byte(stored), 0o600)).To(Succeed())
		history, unit := router.OpenHistory(path, warn), goUnit("new")
		history.Record(here, []router.Unit{unit}, took(unit))
		Expect(history.Save()).To(Succeed())

		data, err := os.ReadFile(path)
		Expect(err).NotTo(HaveOccurred())
		var saved struct{ Targets map[string]map[string]any }
		Expect(json.Unmarshal(data, &saved)).To(Succeed())
		Expect(saved.Targets).To(And(HaveLen(1), HaveKeyWithValue(here, And(HaveLen(2), HaveKey("test|go|kept"), HaveKey("test|go|new")))))
	})
})
