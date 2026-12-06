package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/sdk/status"
	"github.com/flanksource/gavel/slots"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Adaptive slots", func() {
	It("uses only the execution user's adaptive configuration", func() {
		home, repo := GinkgoT().TempDir(), GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
		GinkgoT().Setenv("XDG_CACHE_HOME", GinkgoT().TempDir())
		Expect(os.WriteFile(filepath.Join(home, ".gavel.yaml"), []byte("slots: {adaptive: true, global: 8}\n"), 0o600)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(repo, ".gavel.yaml"), []byte("slots: {adaptive: false, global: 99, project: 3}\n"), 0o600)).To(Succeed())
		config, err := verify.LoadGavelConfig(repo)
		Expect(err).NotTo(HaveOccurred())
		limits, err := config.SlotLimits()
		Expect(err).NotTo(HaveOccurred())
		Expect(limits).To(Equal(slots.Limits{Adaptive: true, Global: 8, Project: 3}))
	})

	It("reserves the runner's home, cache and inherited lease values in the shared transport decoder", func() {
		for _, name := range []string{"HOME", "XDG_CACHE_HOME", slots.HeldEnv} {
			payload, err := json.Marshal(map[string]string{name: "/client"})
			Expect(err).NotTo(HaveOccurred())
			_, err = remote.DecodeEnv(payload, []string{name})
			Expect(err).To(MatchError(ContainSubstring("reserved by the runner")))
		}
	})

	It("reports effective capacity and the stopping lease", func() {
		pressure := &slots.PressureStatus{Ceiling: 8, Effective: 0, Reason: slots.HostSwapping, SampleAge: "1s", SwapOut: 4096, Stopping: "victim"}
		pool := slots.PoolStatus{Name: "global", Pressure: pressure, Held: []slots.Slot{
			{Index: 1, Owner: slots.Owner{LeaseID: "victim"}},
			{Index: 2, Owner: slots.Owner{LeaseID: "peer"}},
		}}
		rows := slotRows([]slots.PoolStatus{pool}, time.Now())
		Expect(rows).To(HaveExactElements(
			And(HaveField("Use", "2/0 (max 8)"), HaveField("State", "stopping"), HaveField("Reason", slots.HostSwapping)),
			HaveField("State", "held"),
		))
		report, err := json.Marshal(rows)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(report)).To(ContainSubstring(`"swap_out_bytes_per_second":4096`))
	})
})

var _ = Describe("gavel slots rows", func() {
	now := time.Date(2026, 11, 6, 12, 0, 0, 0, time.UTC)
	project := "/src/acme/.git"
	pools := []slots.PoolStatus{
		{Name: "global", Limit: 2, Held: []slots.Slot{
			{Index: 0, Owner: slots.Owner{PID: 101, Command: "go test ./a", Started: now.Add(-90 * time.Second)}},
		}},
		{Name: "project/abc", Project: project, Limit: 1,
			Held:    []slots.Slot{{Index: 0, Owner: slots.Owner{PID: 101, Command: "go test ./a", Project: project, Started: now.Add(-90 * time.Second)}}},
			Waiting: []slots.Waiter{{PID: 202, Lease: status.Lease{Pool: "project/abc", Command: "golangci-lint run", Since: now.Add(-5 * time.Second)}}},
		},
		{Name: "project/def", Project: "/srv/bare.git", Limit: 4},
	}

	It("lists each holder and waiter under its pool's use, and idle pools once", func() {
		Expect(slotRows(pools, now)).To(Equal([]slotRow{
			{Pool: "global", Use: "1/2", Slot: "0", State: "held", PID: 101, Age: "1m30s", Command: "go test ./a"},
			{Pool: "project/abc", Use: "1/1 +1 waiting", Project: "/src/acme", Slot: "0", State: "held", PID: 101, Age: "1m30s", Command: "go test ./a"},
			{Pool: "project/abc", Use: "1/1 +1 waiting", Project: "/src/acme", Slot: "-", State: "waiting", PID: 202, Age: "5s", Command: "golangci-lint run"},
			{Pool: "project/def", Use: "0/4", Project: "/srv/bare.git", Slot: "-", State: "idle"},
		}))
	})

	It("keeps the global pool and the current repository's with --project", func() {
		Expect(projectPools(pools, "project/def")).To(HaveExactElements(HaveField("Name", "global"), HaveField("Name", "project/def")))
	})
})
