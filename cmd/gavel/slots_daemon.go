package main

import (
	"cmp"
	"context"
	"fmt"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/slots"
	"github.com/spf13/cobra"
)

type SlotDaemonOptions struct {
	Stdio bool `json:"stdio,omitempty" flag:"stdio" help:"Serve one session over stdin and stdout instead of the socket"`
}

// slotDaemonView renders slots.DaemonState; slots itself stays free of clicky
// because gavel-go-tool links it into every compile.
type slotDaemonView slots.DaemonState

func addSlotDaemonCommands(parent *cobra.Command) {
	daemon := clicky.AddNamedCommandWithContext("daemon", parent, SlotDaemonOptions{}, runSlotDaemon)
	daemon.Short = "Serve host-pressure samples to adaptive slot clients"
	daemon.Long = "Adaptive slot clients start this daemon on first use and sample host pressure through its socket, " +
		"so sandboxed processes that cannot read the macOS memory-pressure sysctls still admit work. " +
		"Start it outside the sandbox to give sandboxed agents a working probe; --stdio serves one session over stdin and stdout. " +
		"When the daemon cannot start or sample, gavel-go-tool builds at its static limits and backs off before retrying."
	daemon.Example = "  gavel slots daemon start\n  gavel slots daemon status\n  gavel slots daemon stop\n  gavel slots daemon --stdio"
	status := clicky.AddNamedCommandWithContext("status", daemon, struct{}{}, runSlotDaemonStatus)
	status.Short = "Identify the slots daemon, its probe health and backoff, and list the slot pools"
	for _, control := range []struct {
		name, short string
		run         func(context.Context, string) (slots.DaemonState, error)
	}{
		{"start", "Start the slots daemon in the background and clear any probe backoff", slots.StartDaemon},
		{"stop", "Stop the running slots daemon", slots.StopDaemon},
	} {
		sub := clicky.AddNamedCommandWithContext(control.name, daemon, struct{}{}, func(ctx context.Context, _ struct{}) (any, error) {
			dirs, err := commandDirs(ctx, "")
			if err != nil {
				return nil, err
			}
			state, err := control.run(ctx, dirs.User.Cache)
			return slotDaemonView(state), err
		})
		sub.Short = control.short
	}
}

// slotDaemonStatus is the daemon followed by the same pools `gavel slots` lists.
type slotDaemonStatus struct {
	Daemon slotDaemonView `json:"daemon"`
	Slots  any            `json:"slots"`
}

func runSlotDaemonStatus(ctx context.Context, _ struct{}) (any, error) {
	dirs, err := commandDirs(ctx, "")
	if err != nil {
		return nil, err
	}
	state, err := slots.DaemonStatus(ctx, dirs.User.Cache)
	if err != nil {
		return slotDaemonView(state), err
	}
	pools, err := runSlots(ctx, SlotsOptions{})
	return slotDaemonStatus{Daemon: slotDaemonView(state), Slots: pools}, err
}

func (s slotDaemonStatus) Pretty() api.Text {
	text := s.Daemon.Pretty().NewLine().NewLine()
	switch pools := s.Slots.(type) {
	case api.Text:
		return text.Add(pools)
	case interface{ Pretty() api.Text }:
		return text.Add(pools.Pretty())
	}
	panic(fmt.Sprintf("gavel slots returned unrenderable %T", s.Slots))
}

func runSlotDaemon(ctx context.Context, opts SlotDaemonOptions) (any, error) {
	dirs, err := commandDirs(ctx, "")
	if err != nil {
		return nil, err
	}
	return nil, slots.ServeDaemon(ctx, slots.DaemonOptions{Cache: dirs.User.Cache, Stdio: opts.Stdio})
}

func (s slotDaemonView) Pretty() api.Text {
	text := clicky.Text("Slots daemon ", "font-bold")
	switch {
	case !s.Running:
		text = text.Append("stopped", "text-muted")
	case !s.Reachable:
		text = text.Append("running, unreachable from this process", "text-yellow-600")
	case s.ProbeError != "":
		text = text.Append("running", "text-yellow-600")
	default:
		text = text.Append("running", "text-green-600")
	}
	if s.Running {
		text = text.Append(fmt.Sprintf(" pid %d", s.PID), "text-muted")
	}
	if !s.Started.IsZero() {
		text = text.Append(fmt.Sprintf(", up %s, %d requests", time.Since(s.Started).Round(time.Second), s.Requests), "text-muted")
	}
	if s.Command != "" {
		text = text.NewLine().Append("  command: ").Append(s.Command, "font-mono")
	}
	if s.ProcessError != "" {
		text = text.NewLine().Append("  process: ").Append(s.ProcessError, "text-yellow-600")
	}
	if s.ConnectError != "" {
		text = text.NewLine().Append("  connect: ").Append(s.ConnectError, "text-red-600")
	}
	if s.ProbeError != "" {
		text = text.NewLine().Append("  probe: ").Append(s.ProbeError, "text-red-600")
	}
	if h := s.Host; h != nil {
		text = text.NewLine().Append("  host: ").Append(fmt.Sprintf("load %.2f per CPU", h.CPULoad))
		if h.MemoryLevel != "" {
			style := map[string]string{"normal": "text-green-600", "warning": "text-amber-600"}[h.MemoryLevel]
			text = text.Append(", memory pressure ").Append(h.MemoryLevel, cmp.Or(style, "text-red-600"))
		}
		if h.MemoryHeadroom != nil {
			text = text.Append(fmt.Sprintf(", %.0f%% memory free", *h.MemoryHeadroom*100))
		}
	}
	if p := s.Pressure; p != nil {
		label := *p
		label.SwapIn, label.SwapOut = 0, 0
		text = text.NewLine().Append("  admission: ").Append(fmt.Sprintf("%d/%d ", p.Effective, p.Ceiling), "font-bold").Add(slotPressure(label).Pretty())
		if p.SwapOut > 0 || p.SwapIn > 0 {
			text = text.Append(", swap out ", "text-red-600").Add(api.HumanizeBytes(int64(p.SwapOut))).Append("/s in ", "text-red-600").
				Add(api.HumanizeBytes(int64(p.SwapIn))).Append("/s", "text-red-600")
		}
	}
	text = text.NewLine().Append("  socket: ").Append(s.Socket, "font-mono").
		NewLine().Append("  log: ").Append(s.Log, "font-mono")
	if b := s.Backoff; b != nil {
		window := "expired, retried on the next compile"
		if until := time.Until(b.Until); until > 0 {
			window = fmt.Sprintf("static limits for %s more", until.Round(time.Second))
		}
		text = text.NewLine().Append("  backoff: ").Append(fmt.Sprintf("%d failures, %s", b.Failures, window), "text-yellow-600").
			NewLine().Append("  last error: ").Append(b.Error, "text-red-600")
	}
	return text
}
