package main

import (
	"cmp"
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/slots"
	"github.com/flanksource/gavel/verify"
)

type SlotsOptions struct {
	All     bool `json:"all,omitempty" flag:"all" help:"Include idle pools"`
	Verbose bool `json:"verbose,omitempty" flag:"verbose" help:"Show each individual slot"`
	Project bool `json:"project,omitempty" flag:"project" help:"Show only machine-wide pools and this repository's"`
}

func init() {
	cmd := clicky.AddNamedCommandWithContext("slots", rootCmd, SlotsOptions{}, runSlots)
	cleanup := clicky.AddNamedCommandWithContext("cleanup", cmd, slots.CleanupOptions{}, runSlotsCleanup)
	cleanup.Short = "Remove stale project slot metadata"
	cleanup.Example = "  gavel slots cleanup --dry-run"
	configure := clicky.AddNamedCommandWithContext("configure", cmd, SlotConfigureOptions{}, runSlotConfigure)
	configure.Short = "Interactively configure machine-wide limits or this repository's share"
	configure.Example = "  gavel slots configure\n  gavel slots configure --project"
	addSlotDaemonCommands(cmd)
	cmd.Short = "List the machine-wide slots every gavel process holds or waits for"
	cmd.Long = "Lists global, tool, linter and repository pools with the processes holding or waiting for slots. " +
		"Running gavel processes also publish their test and lint progress, which `telltale top` shows live."
}

func runSlots(ctx context.Context, opts SlotsOptions) (any, error) {
	dirs, err := commandDirs(ctx, "")
	if err != nil {
		return nil, err
	}
	config, err := verify.LoadGavelConfig(dirs.Invocation)
	if err != nil {
		return nil, err
	}
	limits, err := config.SlotLimits()
	if err != nil {
		return nil, err
	}
	pools, err := slots.Inspect(dirs.User.Cache, limits)
	if err != nil {
		return nil, err
	}
	if opts.Project {
		_, id, err := slots.ProjectDir(ctx, dirs.Invocation)
		if err != nil {
			return nil, err
		}
		pools = projectPools(pools, "project/"+id)
	}
	if len(pools) > 0 && pools[0].Name == "global" {
		if !limits.Adaptive {
			pools[0].Pressure = nil
		}
		if limits.Global > 0 {
			pools[0].Limit = limits.Global
		} else if len(pools[0].Held)+len(pools[0].Waiting) == 0 {
			pools = pools[1:]
		}
	}
	if limits.Global > 0 && (len(pools) == 0 || pools[0].Name != "global") {
		pools = append([]slots.PoolStatus{{Name: "global", Limit: limits.Global}}, pools...)
	}
	var usage api.Text
	if clicky.Flags.ResolveFormat() != "json" {
		usage = slotUsage(slots.ReadHostUsage(ctx), max(10, min(60, api.GetTerminalWidth()/3))).NewLine()
	}
	if len(pools) > 0 {
		d := newSlotDashboard(pools, opts, time.Now())
		d.summary = usage.Add(d.summary)
		return d, nil
	}
	if !limits.Enabled() {
		return usage.Append("No slots configured. Run gavel slots configure."), nil
	}
	return usage.Append("No slot taken yet"), nil
}

func projectPools(pools []slots.PoolStatus, project string) []slots.PoolStatus {
	resolveSlotProjects(pools)
	var kept []slots.PoolStatus
	for _, pool := range pools {
		if !strings.HasPrefix(pool.Name, "project/") || pool.Name == project {
			kept = append(kept, pool)
		}
	}
	return kept
}

// slotRow is one held slot, one queued process, or an idle pool.
type slotRow struct {
	label    string
	lease    string
	started  time.Time
	Pool     string                `json:"pool"`
	Use      string                `json:"use"`
	Project  string                `json:"project,omitempty"`
	Slot     string                `json:"slot"`
	State    string                `json:"state"`
	PID      int                   `json:"pid,omitempty"`
	Age      string                `json:"age,omitempty"`
	Command  string                `json:"command,omitempty"`
	Pressure *slots.PressureStatus `json:"pressure,omitempty"`
	Reason   string                `json:"reason,omitempty"`
}

func (slotRow) Columns() []api.ColumnDef {
	var columns []api.ColumnDef
	for _, name := range []string{"Pool", "Use", "Project", "Slot", "State", "PID", "Age", "Pressure", "Command"} {
		columns = append(columns, clicky.Column(name).Label(name).Build())
	}
	return columns
}

func (r slotRow) Row() map[string]any {
	pool, project := r.Pool, r.Project
	if strings.HasPrefix(pool, "project/") && project != "" {
		pool = "project"
	}
	if project != "" {
		project = cmp.Or(r.label, filepath.Base(project))
	}
	style := map[string]string{"held": "text-green-500", "idle": "text-gray-500", "waiting": "text-amber-500", "stopping": "text-red-500 font-bold"}
	use := strings.Replace(r.Use, " +", "\n+", 1)
	row := map[string]any{
		"Pool": clicky.Text(pool, "font-bold"), "Use": use, "Slot": r.Slot,
		"Project": clicky.Text(project, "text-blue-500"), "State": clicky.Text(r.State, style[r.State]),
		"Age": clicky.Text(r.Age, "text-gray-500"), "Command": r.Command, "PID": "",
	}
	if r.PID > 0 {
		// A string, or the table abbreviates it as a quantity (70K).
		row["PID"] = strconv.Itoa(r.PID)
	}
	row["Pressure"] = clicky.Text(r.Reason, "warning")
	if r.Pressure != nil {
		row["Pressure"] = slotPressure(*r.Pressure).Pretty()
	}
	return row
}

type slotPressure slots.PressureStatus

func (p slotPressure) Pretty() api.Text {
	if p.Error != "" {
		return clicky.Text(p.Error, "text-red-500")
	}
	style := "text-amber-500"
	switch p.Reason {
	case "":
		style = "text-green-500"
	case slots.HostSwapping, "probe-unavailable":
		style = "text-red-500 font-bold"
	case "recovering", "on-target":
		style = "text-blue-500"
	}
	label := map[string]string{
		"": "healthy", slots.HostSwapping: "swapping", "cpu-pressure": "CPU", "memory-pressure": "memory",
		"kernel-pressure": "kernel", "on-target": "on target", "waiting-for-sample": "sampling", "probe-unavailable": "no probe",
	}
	t := clicky.Text(cmp.Or(label[p.Reason], p.Reason), style)
	if p.SampleAge != "" {
		t = t.Space().Append(p.SampleAge, "text-gray-500")
	}
	if p.Target > 0 {
		t = t.Append(fmt.Sprintf(" CPU %.0f%% (kernel %.0f%%) target %.0f%%", 100*p.Busy, 100*p.Kernel, 100*p.Target), "text-gray-500")
	}
	if p.SwapOut > 0 {
		t = t.NewLine().Append("↑", "text-red-500").Add(api.HumanizeBytes(int64(p.SwapOut))).Append("/s")
	}
	if p.SwapIn > 0 {
		t = t.NewLine().Append("↓", "text-amber-500").Add(api.HumanizeBytes(int64(p.SwapIn))).Append("/s")
	}
	return t
}

func resolveSlotProjects(pools []slots.PoolStatus) {
	type process struct {
		pid     int
		command string
	}
	projects := map[process]string{}
	for _, pool := range pools {
		if strings.HasPrefix(pool.Name, "project/") {
			for _, held := range pool.Held {
				projects[process{held.Owner.PID, held.Owner.Command}] = repoOf(pool.Project)
			}
			for _, waiter := range pool.Waiting {
				projects[process{waiter.PID, waiter.Lease.Command}] = repoOf(pool.Project)
			}
		}
	}
	for _, pool := range pools {
		for i := range pool.Held {
			o := &pool.Held[i].Owner
			if o.PID > 0 {
				o.Project = cmp.Or(o.Project, pool.Project, projects[process{o.PID, o.Command}])
			}
		}
		for i := range pool.Waiting {
			w := &pool.Waiting[i]
			if w.PID > 0 {
				w.Lease.Project = cmp.Or(w.Lease.Project, pool.Project, projects[process{w.PID, w.Lease.Command}])
			}
		}
	}
}

func slotRows(pools []slots.PoolStatus, now time.Time) []slotRow {
	resolveSlotProjects(pools)
	var rows []slotRow
	for _, pool := range pools {
		base := slotRow{Pool: pool.Name, Use: fmt.Sprintf("%d/%d", len(pool.Held), pool.Limit), Project: repoOf(pool.Project)}
		if p := pool.Pressure; p != nil {
			base.Use = fmt.Sprintf("%d/%d (max %d)", len(pool.Held), p.Effective, p.Ceiling)
			base.Pressure = p
		}
		if len(pool.Waiting) > 0 {
			base.Use += fmt.Sprintf(" +%d waiting", len(pool.Waiting))
		}
		for _, held := range pool.Held {
			row := base
			row.Slot, row.State, row.PID, row.Command = fmt.Sprint(held.Index), "held", held.Owner.PID, held.Owner.Command
			row.Age = age(now, held.Owner.Started)
			row.Project = cmp.Or(held.Owner.WorkDir, repoOf(held.Owner.Project))
			row.lease = held.Owner.LeaseID
			row.started = held.Owner.Started
			if p := pool.Pressure; p != nil && p.Stopping != "" && held.Owner.LeaseID == p.Stopping {
				row.State = "stopping"
				row.Reason = slots.HostSwapping
			}
			rows = append(rows, row)
		}
		for _, waiter := range pool.Waiting {
			row := base
			row.Slot, row.State, row.PID, row.Command = "-", "waiting", waiter.PID, waiter.Lease.Command
			row.Age = age(now, waiter.Lease.Since)
			row.Project = repoOf(waiter.Lease.Project)
			row.Reason = waiter.Lease.Reason
			rows = append(rows, row)
		}
		if len(pool.Held)+len(pool.Waiting) == 0 {
			row := base
			row.Slot, row.State = "-", "idle"
			rows = append(rows, row)
		}
	}
	return rows
}

// repoOf is the checkout a git common directory belongs to.
func repoOf(common string) string {
	if filepath.Base(common) == ".git" {
		return filepath.Dir(common)
	}
	return common
}

func age(now, since time.Time) string {
	if since.IsZero() {
		return ""
	}
	return now.Sub(since).Round(time.Second).String()
}
