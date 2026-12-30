package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"golang.org/x/sys/unix"

	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/slots"
	"github.com/flanksource/gavel/verify"
)

func init() {
	rootCmd.AddCommand(newRunJobCommand(), newDialCommand())
}

// newRunJobCommand is `gavel __run-job --stdio`, which an exec-capable runner
// runs a test or lint job with: the job and then the client's commands on
// stdin, the job's events on stdout, the child's output on stderr. It runs
// in the synced source, its working directory.
func newRunJobCommand() *cobra.Command {
	var stdio bool
	cmd := &cobra.Command{
		Use: runner.RunJobCommand + " --stdio", Hidden: true, SilenceUsage: true, Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !stdio {
				return fmt.Errorf("%s runs only over --stdio", runner.RunJobCommand)
			}
			events, err := protocolStdout()
			if err != nil {
				return err
			}
			defer events.Close()
			dir, err := os.Getwd()
			if err != nil {
				return err
			}
			self, err := os.Executable()
			if err != nil {
				return fmt.Errorf("find the gavel executable: %w", err)
			}
			// gavel-exec SIGTERMs this process when its client goes away:
			// cancelling the job stops the child's process group too.
			ctx, stop := signal.NotifyContext(cmd.Context(), syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP)
			code := job.Serve(ctx, os.Stdin, job.Options{SourceDir: dir, GavelPath: self, Host: "127.0.0.1",
				Events: events, Stderr: os.Stderr, SlotLimits: func() (slots.Limits, error) { return runnerSlotLimits(dir) }})
			stop()
			os.Exit(code)
			return nil
		},
	}
	cmd.Flags().BoolVar(&stdio, "stdio", false, "Read the job on stdin and write its events on stdout")
	return cmd
}

// runnerSlotLimits are the limits a gavel run in dir would take slots under:
// this machine's own, with the synced repository's share.
func runnerSlotLimits(dir string) (slots.Limits, error) {
	config, err := verify.LoadGavelConfig(dir)
	if err != nil {
		return slots.Limits{}, err
	}
	return config.SlotLimits()
}

// protocolStdout takes stdout for the event stream and points fd 1 at
// stderr, so nothing else the process writes to stdout corrupts the events.
func protocolStdout() (*os.File, error) {
	protocol, err := unix.Dup(int(os.Stdout.Fd()))
	if err != nil {
		return nil, fmt.Errorf("%s: duplicate stdout: %w", runner.RunJobCommand, err)
	}
	if err := unix.Dup2(int(os.Stderr.Fd()), int(os.Stdout.Fd())); err != nil {
		_ = unix.Close(protocol)
		return nil, fmt.Errorf("%s: point stdout at stderr: %w", runner.RunJobCommand, err)
	}
	return os.NewFile(uintptr(protocol), runner.RunJobCommand+"-events"), nil
}

// newDialCommand is `gavel __dial <host:port>`: it relays its stdio to a TCP
// port on the runner, which is how a client reaches a job's live UI through
// the runner's exec.
func newDialCommand() *cobra.Command {
	return &cobra.Command{
		Use: runner.DialCommand + " <host:port>", Hidden: true, SilenceUsage: true, Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runner.RunDialCommand(cmd.Context(), args[0], os.Stdin, os.Stdout)
		},
	}
}
