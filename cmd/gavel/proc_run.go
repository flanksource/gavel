package main

import (
	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/internal/telemetry"
	"github.com/flanksource/gavel/procfile"
)

type ProcRunOptions struct {
	Procfile string   `json:"procfile,omitempty" flag:"procfile" help:"Path to the Procfile (default: nearest Procfile up to the git root)"`
	Profile  string   `json:"profile,omitempty" flag:"profile" help:"Active profile; entries with 'profiles' auto-start only when it matches (default: .gavel.yaml procfile.profile)"`
	Detached bool     `json:"-" flag:"detached" help:"Internal: supervise without multiplexing output (used by 'proc start')"`
	Names    []string `json:"-" args:"true"`
}

func (ProcRunOptions) Help() api.Textable {
	return clicky.Text(`Run the Procfile's processes in the foreground (foreman-style).

Each process's output is streamed to the terminal with a coloured "name |"
prefix and also captured to .gavel/proc/<name>.log. Press Ctrl-C to stop every
process and exit.

Pass process names to run only a subset:
  gavel proc run web worker`)
}

func init() {
	cmd := clicky.AddNamedCommand("run", procCmd, ProcRunOptions{}, runProcRun)
	cmd.Use = "run [process...]"
	_ = cmd.Flags().MarkHidden("detached")
}

func runProcRun(opts ProcRunOptions) (any, error) {
	workDir, err := processWorkingDir()
	if err != nil {
		return nil, err
	}
	// A detached supervisor runs for days, so it can be profiled in place.
	stopTelltale, err := telemetry.StartTelltale(opts.Detached, version)
	if err != nil {
		return nil, err
	}
	defer stopTelltale()
	return nil, procfile.Run(workDir, opts.Procfile, opts.Names, opts.Profile, !opts.Detached)
}
