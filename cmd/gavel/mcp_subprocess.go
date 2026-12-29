package main

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// operationSurfaceEnv tells a gavel started for a tool call which surface asked for it, so checks
// that only a human may pass still see an agent.
const operationSurfaceEnv = "GAVEL_OPERATION_SURFACE"

// servingMCP is set while this process is `gavel mcp serve`.
var servingMCP bool

const (
	// mcpLogTail caps the log a tool call answers with.
	mcpLogTail = 16 * 1024
	// mcpStopDelay is how long a cancelled run has to stop its subprocesses before it is killed.
	mcpStopDelay = 20 * time.Second
)

// markServingMCP notes in servingMCP that command's serve subcommand is running.
func markServingMCP(command *cobra.Command) *cobra.Command {
	for _, sub := range command.Commands() {
		if sub.Name() == "serve" {
			run := sub.RunE
			sub.RunE = func(cmd *cobra.Command, args []string) error {
				servingMCP = true
				return run(cmd, args)
			}
		}
	}
	return command
}

// Clicky executes a childless copy. Only that copy has the request's Changed
// flags, and only the registered command has the full command path.
func isolateMCP(cmd *cobra.Command) {
	run := cmd.RunE
	cmd.RunE = func(request *cobra.Command, paths []string) error {
		if !servingMCP {
			return run(request, paths)
		}
		args, err := commandLine(cmd.CommandPath(), request, paths)
		if err != nil {
			return err
		}
		return runMCPChild(request.Context(), args)
	}
}

// A test or lint run ends by waiting for every clicky task of its process, and
// a tool call is one of them, so in the server's process it would wait for itself. It would also
// leave its exit code, captured output and UI server to the next call.
func runMCPChild(ctx context.Context, args []string) error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve the gavel executable: %w", err)
	}
	child := exec.CommandContext(ctx, executable, args...)
	// SIGINT lets the run stop its own subprocesses and remove a --ref checkout.
	child.Cancel = func() error { return child.Process.Signal(os.Interrupt) }
	child.WaitDelay = mcpStopDelay
	child.Env = append(os.Environ(), operationSurfaceEnv+"=mcp")
	var stdout, stderr bytes.Buffer
	child.Stdout, child.Stderr = &stdout, &stderr
	runErr := child.Run()
	// The tool's result is what the command prints, and the server captures this process's stdout.
	if stdout.Len() > 0 {
		fmt.Print(stdout.String())
	}
	var exit *exec.ExitError
	switch {
	case runErr == nil && stdout.Len() == 0:
		// A dry run only logs.
		fmt.Print(tail(stderr.String(), mcpLogTail))
	case errors.As(runErr, &exit) && stdout.Len() > 0:
		return fmt.Errorf("gavel %s failed (exit code %d)", args[0], exit.ExitCode())
	case runErr != nil:
		return fmt.Errorf("gavel %s: %w\n%s", args[0], runErr, tail(stderr.String(), mcpLogTail))
	}
	return nil
}

// commandLine is the command line of a tool call of cmd: its path below gavel, the flags the call
// sets and its paths.
func commandLine(commandPath string, cmd *cobra.Command, paths []string) ([]string, error) {
	args := strings.Fields(commandPath)[1:]
	var errs []error
	seen := map[string]bool{}
	add := func(flag *pflag.Flag) {
		// The format is the server's own, markdown, which spells out the raw output of passing tests
		// too; what gavel prints by default leads with the failures.
		if !flag.Changed || seen[flag.Name] || flag.Name == "format" {
			return
		}
		seen[flag.Name] = true
		slice, ok := flag.Value.(pflag.SliceValue)
		if !ok {
			args = append(args, "--"+flag.Name+"="+flag.Value.String())
			return
		}
		for _, value := range slice.GetSlice() {
			encoded, err := csvValue(value)
			if err != nil {
				errs = append(errs, fmt.Errorf("--%s: %w", flag.Name, err))
			}
			args = append(args, "--"+flag.Name+"="+encoded)
		}
	}
	cmd.Flags().VisitAll(add)
	cmd.InheritedFlags().VisitAll(add)
	for _, path := range paths {
		if strings.HasPrefix(path, "-") {
			errs = append(errs, fmt.Errorf("%q is an option, not a path", path))
		}
	}
	return append(args, paths...), errors.Join(errs...)
}

// csvValue quotes one value of a comma-separated flag.
func csvValue(value string) (string, error) {
	var out strings.Builder
	writer := csv.NewWriter(&out)
	if err := writer.Write([]string{value}); err != nil {
		return "", err
	}
	writer.Flush()
	return strings.TrimSuffix(out.String(), "\n"), writer.Error()
}

func tail(text string, limit int) string {
	if len(text) > limit {
		text = text[len(text)-limit:]
	}
	return text
}
