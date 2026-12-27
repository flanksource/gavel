package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/clicky/api"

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
		Expect(limits).To(Equal(slots.Limits{Adaptive: true, Global: 8, Project: 3, CPUTarget: slots.DefaultCPUTarget}))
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
		Expect(rows[0].Row()["Pressure"]).To(BeAssignableToTypeOf(api.Text{}))
		Expect(rows[0].Row()["Pressure"].(api.Text).String()).To(And(ContainSubstring("swapping"), ContainSubstring("\n↑"), ContainSubstring("/s")))
		d := newSlotDashboard([]slots.PoolStatus{pool}, SlotsOptions{}, time.Now())
		Expect(strings.Count(d.Pretty().String(), "max 8")).To(Equal(1))
		Expect(d.Pretty().String()).To(ContainSubstring("stopping"))
	})
})

var _ = Describe("gavel slots rows", func() {
	It("shows named pool limits in the home form only", func() {
		values := map[string]any{"tools.example.exe": "2", "linters.custom-check": "50%"}
		for _, project := range []bool{false, true} {
			form, err := slotForm(project, values)
			Expect(err).NotTo(HaveOccurred())
			var schema struct {
				Properties map[string]any `json:"properties"`
				Order      []string       `json:"x-order"`
			}
			Expect(json.Unmarshal(form, &schema)).To(Succeed())
			for key := range values {
				_, present := schema.Properties[key]
				Expect(present).To(Equal(!project))
			}
			Expect(schema.Properties).To(HaveLen(len(schema.Order)))
		}
	})
	It("renders the host CPU split, memory and swap as bounded bars", func() {
		host := slots.HostUsage{User: 30, Kernel: 20, Idle: 50, Memory: slots.MemoryUsage{Used: 8 << 30, Total: 16 << 30}, Swap: slots.MemoryUsage{Used: 1 << 30, Total: 4 << 30}}
		rendered := slotUsage(host, 10).String()
		Expect(rendered).To(And(ContainSubstring("CPU [█████░░░░░]"), ContainSubstring("30.0% user"), ContainSubstring("20.0% kernel"), ContainSubstring("50.0% idle"), ContainSubstring("MEM [█████░░░░░]"), ContainSubstring("SWP [███░░░░░░░]")))
		host.Swap = slots.MemoryUsage{}
		host.Memory.Err = fmt.Errorf("memory unavailable")
		Expect(slotUsage(host, 10).String()).To(And(ContainSubstring("SWP no swap"), ContainSubstring("MEM memory unavailable")))
	})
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
			{Pool: "global", Use: "1/2", Project: "/src/acme", Slot: "0", State: "held", PID: 101, Age: "1m30s", Command: "go test ./a", started: now.Add(-90 * time.Second)},
			{Pool: "project/abc", Use: "1/1 +1 waiting", Project: "/src/acme", Slot: "0", State: "held", PID: 101, Age: "1m30s", Command: "go test ./a", started: now.Add(-90 * time.Second)},
			{Pool: "project/abc", Use: "1/1 +1 waiting", Project: "/src/acme", Slot: "-", State: "waiting", PID: 202, Age: "5s", Command: "golangci-lint run"},
			{Pool: "project/def", Use: "0/4", Project: "/srv/bare.git", Slot: "-", State: "idle"},
		}))
	})

	It("keeps the global pool and the current repository's with --project", func() {
		Expect(projectPools(pools, "project/def")).To(HaveExactElements(HaveField("Name", "global"), HaveField("Name", "project/def")))
	})
	It("resolves global holders before filtering out their project pool", func() {
		owner := slots.Owner{PID: 321, Command: "go test"}
		sample := []slots.PoolStatus{
			{Name: "global", Held: []slots.Slot{{Owner: owner}}},
			{Name: "project/abc", Project: project, Held: []slots.Slot{{Owner: owner}}},
		}
		Expect(projectPools(sample, "project/def")[0].Held[0].Owner.Project).To(Equal("/src/acme"))
	})

	It("summarizes leases, retains queue counts and keeps the detailed JSON", func() {
		d := newSlotDashboard(pools, SlotsOptions{}, now)
		Expect(d.rows).To(HaveLen(2))
		Expect(d.Pretty().String()).To(And(ContainSubstring("1 waiting"), ContainSubstring("acme"), Not(ContainSubstring("bare.git"))))
		raw, err := json.Marshal(d)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(raw)).To(And(ContainSubstring("project/def"), ContainSubstring("/src/acme")))
		Expect(newSlotDashboard(pools, SlotsOptions{All: true, Verbose: true}, now).rows).To(HaveLen(4))
	})

	It("keeps distinct legacy starts even inside one displayed second", func() {
		a := slots.Owner{PID: 123, Command: "go test", Started: now}
		b := a
		b.Started = now.Add(-time.Millisecond)
		p := slots.PoolStatus{Name: "global", Limit: 4, Held: []slots.Slot{{Owner: a}, {Owner: b}}}
		Expect(newSlotDashboard([]slots.PoolStatus{p}, SlotsOptions{}, now).rows).To(HaveLen(2))
	})
	It("distinguishes identical commands and worktrees by lease and shortest unique path", func() {
		a := slots.Owner{PID: 123, Command: "go test", Project: "/one/widget", LeaseID: "a"}
		b := a
		b.Project, b.LeaseID = "/two/widget", "b"
		p := slots.PoolStatus{Name: "global", Limit: 4, Held: []slots.Slot{{Owner: a}, {Owner: a}, {Owner: b}}}
		d := newSlotDashboard([]slots.PoolStatus{p}, SlotsOptions{}, now)
		Expect(d.rows).To(HaveLen(2))
		Expect(d.Pretty().String()).To(And(ContainSubstring("one/widget"), ContainSubstring("two/widget"), ContainSubstring("2/4")))
	})
})
