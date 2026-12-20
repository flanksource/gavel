package main

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/slots"
)

type slotDashboard struct {
	summary      api.Text
	rows, detail []slotRow
}

func (d slotDashboard) MarshalJSON() ([]byte, error) { return json.Marshal(d.detail) }

func (d slotDashboard) Pretty() api.Text {
	if len(d.rows) == 0 {
		return d.summary.NewLine().Append("No active slots", "text-gray-500")
	}
	return d.summary.NewLine().Add(api.NewTableFrom(d.rows))
}

func slotSummary(pools []slots.PoolStatus) api.Text {
	processes := map[int]bool{}
	waiting := 0
	var pressure *slots.PressureStatus
	t := api.Text{}
	for _, p := range pools {
		for _, h := range p.Held {
			if h.Owner.PID > 0 {
				processes[h.Owner.PID] = true
			}
		}
		waiting += len(p.Waiting)
		if strings.HasPrefix(p.Name, "project/") {
			continue
		}
		use := fmt.Sprintf("%d/%d", len(p.Held), p.Limit)
		if p.Pressure != nil {
			pressure = p.Pressure
			use = fmt.Sprintf("%d/%d (max %d)", len(p.Held), pressure.Effective, pressure.Ceiling)
		}
		t = t.Append(strings.TrimPrefix(p.Name, "go/")+" ", "font-bold").Append(use + "  ")
	}
	t = t.Append(fmt.Sprintf("%d running  ", len(processes)))
	style := "text-gray-500"
	if waiting > 0 {
		style = "text-amber-500"
	}
	t = t.Append(fmt.Sprintf("%d waiting", waiting), style)
	if pressure != nil {
		t = t.NewLine().Append("Pressure ", "font-bold").Add(slotPressure(*pressure).Pretty())
	}
	return t
}

func newSlotDashboard(pools []slots.PoolStatus, opts SlotsOptions, now time.Time) slotDashboard {
	d := slotDashboard{summary: slotSummary(pools), detail: slotRows(pools, now)}
	type group struct{ index, global, project int }
	groups := map[string]*group{}
	for _, r := range d.detail {
		if r.State == "idle" && !opts.All {
			continue
		}
		if opts.Verbose {
			d.rows = append(d.rows, r)
			continue
		}
		r.Slot = ""
		if r.Pressure != nil {
			r.Pressure = nil
			r.Reason = ""
		}
		r.Use, _, _ = strings.Cut(r.Use, " ")
		if r.State == "idle" || r.State == "waiting" || r.PID == 0 {
			d.rows = append(d.rows, r)
			continue
		}
		key := r.lease
		if key == "" {
			key = fmt.Sprintf("%d/%s/%s", r.PID, r.Command, r.started.UTC().Format(time.RFC3339Nano))
		}
		g := groups[key]
		if g == nil {
			g = &group{index: len(d.rows)}
			groups[key] = g
			d.rows = append(d.rows, r)
		}
		row := &d.rows[g.index]
		if strings.HasPrefix(r.Pool, "project/") {
			g.project++
			row.Pool = r.Pool
		} else {
			g.global++
		}
		_, limit, _ := strings.Cut(r.Use, "/")
		row.Use = fmt.Sprintf("%d/%s", max(g.global, g.project), limit)
	}
	labelProjects(d.rows)
	return d
}

func labelProjects(rows []slotRow) {
	counts := map[string]int{}
	paths := map[string][]string{}
	for _, r := range rows {
		if _, ok := paths[r.Project]; ok || r.Project == "" {
			continue
		}
		parts := strings.Split(filepath.Clean(r.Project), string(filepath.Separator))
		for i := len(parts) - 1; i >= 0; i-- {
			suffix := strings.Join(parts[i:], string(filepath.Separator))
			counts[suffix]++
			paths[r.Project] = append(paths[r.Project], suffix)
		}
	}
	for i, r := range rows {
		for _, suffix := range paths[r.Project] {
			rows[i].label = suffix
			if counts[suffix] == 1 {
				break
			}
		}
	}
}

type cleanupReport struct {
	DryRun     bool              `json:"dryRun"`
	Candidates []slots.Candidate `json:"candidates"`
}

func (r cleanupReport) Pretty() api.Text {
	action := "Removed"
	if r.DryRun {
		action = "Would remove"
	}
	t := clicky.Text(fmt.Sprintf("%s %d project pools", action, len(r.Candidates)), "font-bold")
	for _, p := range r.Candidates {
		t = t.NewLine().Append(p.Project, "text-blue-500").Append("  " + p.Reason)
	}
	return t
}

func runSlotsCleanup(ctx context.Context, opts slots.CleanupOptions) (any, error) {
	dirs, err := commandDirs(ctx, "")
	if err != nil {
		return nil, err
	}
	candidates, err := slots.Cleanup(dirs.User.Cache, opts)
	if err != nil {
		return nil, err
	}
	if candidates == nil {
		candidates = []slots.Candidate{}
	}
	return cleanupReport{DryRun: opts.DryRun, Candidates: candidates}, nil
}
