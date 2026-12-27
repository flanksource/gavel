package main

import (
	"fmt"
	"math"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/slots"
)

type usageShare struct {
	percent float64
	style   string
}

func usageBar(width int, shares ...usageShare) api.Text {
	bar := clicky.Text("[")
	remaining := width
	for _, s := range shares {
		cells := max(0, min(remaining, int(math.Round(s.percent*float64(width)/100))))
		bar = bar.Append(strings.Repeat("█", cells), s.style)
		remaining -= cells
	}
	return bar.Append(strings.Repeat("░", remaining), "text-gray-500").Append("] ")
}

func slotUsage(h slots.HostUsage, width int) api.Text {
	const user, kernel = "text-sky-500", "text-red-400"
	t := clicky.Text("CPU ", "font-bold")
	if h.CPUErr != nil {
		t = t.Append(h.CPUErr.Error(), "text-red-500")
	} else {
		t = t.Add(usageBar(width, usageShare{h.User, user}, usageShare{h.Kernel, kernel})).
			Append(fmt.Sprintf("%.1f%% user  ", h.User), user).
			Append(fmt.Sprintf("%.1f%% kernel  ", h.Kernel), kernel).
			Append(fmt.Sprintf("%.1f%% idle", h.Idle), "text-gray-500")
	}
	for _, row := range []struct {
		label, style string
		usage        slots.MemoryUsage
	}{{"MEM ", "text-green-400", h.Memory}, {"SWP ", "text-amber-500", h.Swap}} {
		t = t.NewLine().Append(row.label, "font-bold")
		u := row.usage
		switch {
		case u.Err != nil:
			t = t.Append(u.Err.Error(), "text-red-500")
		case u.Total == 0:
			t = t.Append("no swap", "text-gray-500")
		default:
			t = t.Add(usageBar(width, usageShare{100 * float64(u.Used) / float64(u.Total), row.style})).
				Add(api.HumanizeBytes(int64(u.Used))).Append(" / ").Add(api.HumanizeBytes(int64(u.Total)))
		}
	}
	return t
}
