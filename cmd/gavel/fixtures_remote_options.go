package main

import (
	"fmt"
	"slices"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// attachNewest is --attach given without a run id: the newest run.
const attachNewest = "newest"

var fixturesRemote fixtureRemoteOptions

// fixtureRemoteOptions are `gavel fixtures --remote <runner>` and the flags
// that manage its detached runs.
type fixtureRemoteOptions struct {
	Runner string
	Attach string
	List   bool
	Stop   string
}

// active reports whether the command line asked for a detached run or one of
// its management modes.
func (o fixtureRemoteOptions) active() bool {
	return o.Runner != "" || o.managesRuns()
}

// managesRuns is --attach, --list or --stop, which take no fixture file.
func (o fixtureRemoteOptions) managesRuns() bool {
	return o.Attach != "" || o.List || o.Stop != ""
}

// attachID is the run --attach names: its value, or the one argument after a
// bare --attach; "" for the newest run.
func (o fixtureRemoteOptions) attachID(args []string) string {
	if o.Attach != attachNewest {
		return o.Attach
	}
	if len(args) == 1 {
		return args[0]
	}
	return ""
}

// fixtureRemoteFlags are the fixtures flags a detached run honours: the
// runner gets the fixture, its params and nothing else.
var fixtureRemoteFlags = []string{"remote", "attach", "list", "stop", "param", "params", "ui"}

// fixtureRemoteCheck is one --remote command line: its options, arguments,
// the fixtures flags it set and the fixture's own param flags.
type fixtureRemoteCheck struct {
	Options    fixtureRemoteOptions
	Args       []string
	Changed    []string
	ParamFlags []string
}

func (c fixtureRemoteCheck) validate() error {
	o := c.Options
	if o.Runner == "" {
		return fmt.Errorf("--attach, --list and --stop need --remote <runner>")
	}
	modes := 0
	for _, set := range []bool{o.Attach != "", o.List, o.Stop != ""} {
		if set {
			modes++
		}
	}
	switch {
	case modes > 1:
		return fmt.Errorf("give only one of --attach, --list and --stop")
	case o.List && len(c.Args) > 0, o.Stop != "" && len(c.Args) > 0:
		return fmt.Errorf("--list and --stop take no fixture files, got %v", c.Args)
	case o.Attach != "" && len(c.Args) > 1:
		return fmt.Errorf("--attach takes one run id, got %v", c.Args)
	case modes == 0 && len(c.Args) != 1:
		return fmt.Errorf("--remote runs one fixture file detached on the runner, got %d", len(c.Args))
	}
	for _, name := range c.Changed {
		if !slices.Contains(fixtureRemoteFlags, name) && !slices.Contains(c.ParamFlags, name) {
			return fmt.Errorf("--%s is not supported with --remote: the runner runs the fixture with --ui, given only its params (--param, --params)", name)
		}
	}
	return nil
}

// changedLocalFlags are the fixtures command's own flags the command line set.
func changedLocalFlags(cmd *cobra.Command) []string {
	var names []string
	cmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
		if f.Changed {
			names = append(names, f.Name)
		}
	})
	return names
}

func init() {
	flags := fixturesCmd.Flags()
	flags.StringVar(&fixturesRemote.Runner, "remote", "", "Run the fixture on this docker or kubernetes runner, detached from this process: its UI (forms included) is served on the runner and forwarded here; Ctrl-C stops only the forward. "+
		"`gavel remote stop|update` deletes a kubernetes runner's pod (and recreates a docker runner's container), killing its detached runs")
	flags.StringVar(&fixturesRemote.Attach, "attach", "", "With --remote, forward the UI of a detached run: --attach=<run-id>, or the newest without one")
	flags.Lookup("attach").NoOptDefVal = attachNewest
	flags.BoolVar(&fixturesRemote.List, "list", false, "With --remote, list the runner workspace's detached fixture runs and their state")
	flags.StringVar(&fixturesRemote.Stop, "stop", "", "With --remote, stop a detached run gracefully (its teardown and cleanups run)")
}
