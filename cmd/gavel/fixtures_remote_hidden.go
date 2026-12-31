package main

import (
	"errors"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/flanksource/gavel/remote/fixturerun"
)

func init() {
	rootCmd.AddCommand(newFixtureRunCommand())
}

// newFixtureRunCommand is `gavel __fixture-run`, which `gavel fixtures
// --remote` execs on a runner to start, list and stop detached fixture runs;
// start runs supervise in its own session. Each prints JSON on stdout.
func newFixtureRunCommand() *cobra.Command {
	cmd := &cobra.Command{Use: fixturerun.Command, Hidden: true, SilenceUsage: true}
	var dir, id, private string
	var timeout, wait time.Duration
	cmd.PersistentFlags().StringVar(&dir, "dir", "", "Run records dir")
	start := &cobra.Command{Use: "start --dir <dir> --id <id> [--private <dir>] -- <fixture command...>", Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			self, err := os.Executable()
			if err != nil {
				return err
			}
			record, err := fixturerun.Start(cmd.Context(), fixturerun.StartOptions{Timeout: timeout,
				SuperviseOptions: fixturerun.SuperviseOptions{Gavel: self, Dir: dir, ID: id, Private: private, Argv: args}})
			return printRunJSON(record, err)
		}}
	start.Flags().DurationVar(&timeout, "timeout", 5*time.Minute, "How long to wait for the run's UI to serve")
	supervise := &cobra.Command{Use: "supervise --dir <dir> --id <id> [--private <dir>] -- <fixture command...>", Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, stop := signal.NotifyContext(cmd.Context(), syscall.SIGTERM, syscall.SIGINT)
			defer stop()
			return fixturerun.Supervise(ctx, fixturerun.SuperviseOptions{Dir: dir, ID: id, Private: private, Argv: args})
		}}
	for _, c := range []*cobra.Command{start, supervise} {
		c.Flags().StringVar(&id, "id", "", "Run id")
		c.Flags().StringVar(&private, "private", "", "Private dir removed once the fixture exits")
	}
	list := &cobra.Command{Use: "list --dir <dir>", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		return printRunJSON(fixturerun.ReadRecords(dir, fixturerun.Alive))
	}}
	stopCmd := &cobra.Command{Use: "stop --dir <dir> <id>", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		return printRunJSON(fixturerun.Stop(cmd.Context(), dir, args[0], wait))
	}}
	stopCmd.Flags().DurationVar(&wait, "wait", 2*time.Minute, "How long to wait for the fixture's teardown to finish")
	cmd.AddCommand(start, supervise, list, stopCmd)
	return cmd
}

// printRunJSON writes value as JSON on stdout, even beside err, so the host
// reads the record a failed start left.
func printRunJSON(value any, err error) error {
	return errors.Join(err, printJSON(os.Stdout, value))
}
