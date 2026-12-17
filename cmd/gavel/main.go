package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/extensions"
	"github.com/flanksource/clicky/formatters"
	"github.com/flanksource/clicky/mcp"
	"github.com/flanksource/clicky/shutdown"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/commons/properties"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/workspace"
	"github.com/spf13/cobra"
	"gorm.io/gorm"
)

var (
	version    = "dev"
	commit     = "unknown"
	date       = "unknown"
	workingDir string
	exitCode   int
)

var rootCmd = &cobra.Command{
	Use:           "gavel",
	Short:         "Gavel CLI",
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		clicky.Flags.UseFlags()
		dir, err := getWorkingDir()
		if err != nil {
			return err
		}
		dirs, err := workspace.Resolve(dir)
		if err != nil {
			return err
		}
		cmd.SetContext(workspace.With(cmd.Context(), dirs))
		return startCommandTelemetry(cmd)
	},
}

func getWorkingDir() (string, error) {
	if workingDir != "" {
		if workingDir == "~" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", fmt.Errorf("failed to get home directory: %w", err)
			}
			return home, nil
		}
		absPath, err := filepath.Abs(workingDir)
		if err != nil {
			return "", fmt.Errorf("failed to resolve working directory: %w", err)
		}
		info, err := os.Stat(absPath)
		if err != nil {
			return "", fmt.Errorf("working directory does not exist: %w", err)
		}
		if !info.IsDir() {
			return "", fmt.Errorf("working directory is not a directory: %s", absPath)
		}
		return absPath, nil
	}
	return os.Getwd()
}

// commandDirs is the command's resolved Dirs: re-resolved from its own
// --work-dir when set, else the ones the root command resolved from --cwd.
func commandDirs(ctx context.Context, workDir string) (workspace.Dirs, error) {
	if workDir != "" {
		return workspace.Resolve(workDir)
	}
	return workspace.From(ctx)
}

func init() {
	const defaultTaskConcurrency = 6
	flags := clicky.BindAllFlags(rootCmd.PersistentFlags(), "format", "tasks")
	setGavelUsage(rootCmd)
	flags.MaxConcurrent = defaultTaskConcurrency
	rootCmd.PersistentFlags().Lookup("max-concurrent").DefValue = strconv.Itoa(defaultTaskConcurrency)
	properties.BindFlags(rootCmd.PersistentFlags())
	database.BindDatabaseURLFlag(rootCmd.PersistentFlags())
	bindTelemetryFlags(rootCmd.PersistentFlags())
	// A fixture's `setup:` resolves `connection://…` references against the
	// process database. Wired here rather than imported by fixtures, which must
	// stay free of internal/database.
	fixtures.SetupDBProvider = func(ctx context.Context) *gorm.DB {
		db, err := database.Shared(ctx)
		if err != nil {
			logger.V(2).Infof("fixture setup: database unavailable: %v", err)
			return nil
		}
		return db.Gorm()
	}
	logger.Configure(logger.Flags{LogToStderr: true, Color: true})
	rootCmd.PersistentFlags().StringVar(&workingDir, "cwd", "", "Working directory")

	rootCmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("gavel %s (commit: %s, built: %s, go: %s)\n",
				version, commit, date, runtime.Version())
		},
	})

	rootCmd.AddCommand(newGavelMCPCommand())
}

func newGavelMCPCommand() *cobra.Command {
	cfg := mcp.DefaultConfig()
	cfg.Name = "gavel"
	cfg.Description = "Gavel CLI as an MCP server - lint, test, commit, pr, fixtures, status, and repository workflows"
	cfg.Version = version
	cfg.Security.TimeoutSeconds = 600
	cfg.Security.RequireConfirmation = false

	return mcp.NewMcpServer(rootCmd).
		WithConfig(cfg).
		AutoExpose().
		WithExclude(gavelMCPExcludedCommands()...).
		IgnoreParams("*", gavelMCPGlobalIgnoredParams()...).
		IgnoreParams("test", gavelMCPTestIgnoredParams()...).
		IgnoreParams("commit", gavelMCPCommitIgnoredParams()...).
		IgnoreParams("pr create", "base").
		IgnoreParams("pr list", gavelMCPPRListIgnoredParams()...).
		IgnoreParams("pr status", gavelMCPPRStatusIgnoredParams()...).
		IgnoreParams("pr logs", gavelMCPFormatIgnoredParams()...).
		IgnoreParams("repomap get", "args").
		IgnoreParams("repomap view", "args").
		WithFormat(formatters.FormatOptions{Markdown: true, NoColor: true}).
		Command()
}

// gavelMCPExcludedCommands returns regexp patterns matched against the
// space-joined cobra command path, e.g. "git amend-commits". Anchor with ^...$
// so "^git$" does not match "git summary".
func gavelMCPExcludedCommands() []string {
	return []string{
		"^action-watchdog$",
		// Interactive authentication and credential mutation are not agent tools.
		"^login$", "^logout$", "^whoami$", "^org$", "^org ", "^ssh-key$", "^ssh-key ",
		"^connections$", "^connections ",
		// needs a GitHub Actions job's OIDC token, or a sandbox job's run token
		"^ci$", "^ci ", "^runner$", "^runner ",
		// long-running servers that would block the MCP request indefinitely
		"^edit$",
		"^ssh$", "^ssh ",
		"^ui$", "^ui ",
		// top-level lint/test are enough; framework/linter aliases duplicate the same options
		"^lint ",
		"^test ",
		// OS-level daemon/service installers
		"^system$", "^system ",
		// expensive AI, history-rewriting, or large-analysis workflows
		"^todos$", "^todos ",
		"^bench$", "^bench ",
		"^git amend-commits$",
		"^git analyze$",
		"^git history$",
		"^git init-config$",
		"^status$",
	}
}

func gavelMCPGlobalIgnoredParams() []string {
	return []string{
		"--format",
		"--no-color",
		"--no-progress",
		"--timestamps",
		"--loglevel",
		"--ui",
		"--triage",
		"--baseline",
		"--work-dir",
		"--db-url",
	}
}

func gavelMCPTestIgnoredParams() []string {
	return []string{
		"addr",
		"bench",
		"detach",
		"diagnostics",
		"process-facets",
		"fixture-files",
		"fixtures",
		"idle-timeout",
		"lint",
		"lint-timeout",
		"nodes",
		"recursive",
		"skip-hooks",
		"auto-stop",
		"cache",
		"framework",
	}
}

func gavelMCPCommitIgnoredParams() []string {
	return []string{
		"batch",
		"force",
		"interactive",
		"lint",
		"lint-secrets",
		"model",
		"precommit",
		"push",
		"tree",
	}
}

func gavelMCPPRListIgnoredParams() []string {
	return []string{
		"all",
		"interval",
		"menu-bar",
		"open",
		"persist-port",
		"port",
	}
}

func gavelMCPPRStatusIgnoredParams() []string {
	return append(gavelMCPFormatIgnoredParams(), "interval")
}

func gavelMCPFormatIgnoredParams() []string {
	return []string{
		"csv",
		"dump-schema",
		"filter",
		"html",
		"json",
		"markdown",
		"output",
		"pdf",
		"pretty",
		"slack",
		"table",
		"tree",
		"yaml",
	}
}

func main() {
	if len(os.Args) >= 2 && len(os.Args) <= 3 && os.Args[1] == fixtures.WorkerCommand {
		wio, err := fixtureWorkerIO(os.Args[2:])
		if err == nil {
			err = fixtures.RunWorker(wio)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	// os.Exit skips deferred functions, so the hooks have to be drained here
	// rather than via a defer in execute — otherwise every non-zero exit leaves
	// hooks unrun and the terminal unrestored.
	code := execute()
	shutdown.Shutdown()
	os.Exit(code)
}

// fixtureWorkerIO is the protocol of the hidden fixture worker command: fds 3
// and 4 by default, stdio with --stdio (a worker on a remote runner). The
// local worker resolves its steps' runsOn targets itself, as the run that
// started it would have.
func fixtureWorkerIO(args []string) (wio fixtures.WorkerIO, err error) {
	switch {
	case len(args) == 0 || len(args) == 1 && args[0] == fixtures.WorkerMutationsFlag:
		if wio, err = fixtures.WorkerProcessIO(); err != nil {
			return wio, err
		}
		wio.AllowPRMutations = len(args) == 1
		resolver, err := newRunnerResolver(".")
		if err != nil {
			return wio, fmt.Errorf("remote runners: %w", err)
		}
		wio.Runners = resolver
		return wio, nil
	case len(args) == 1 && args[0] == fixtures.WorkerStdioFlag:
		return fixtures.WorkerStdIO()
	}
	return fixtures.WorkerIO{}, fmt.Errorf("%s: unknown arguments %q; want none, %s or %s", fixtures.WorkerCommand, args, fixtures.WorkerStdioFlag, fixtures.WorkerMutationsFlag)
}

func execute() int {
	defer shutdown.RecoverAndShutdown()
	// Commands register in init() across files, so the tree is only complete
	// here: wire --interactive (argument forms) over all of it.
	extensions.CobraExtensions(rootCmd).Interactive()
	if err := registerFixtureParamFlags(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	err := rootCmd.Execute()
	flushCommandTelemetry(err)
	if err != nil {
		printCommandError(os.Stderr, err)
		return 1
	}
	return exitCode
}

// reportedError keeps the cause for snapshots, telemetry and exit status when
// a task or the parent runner already owns the terminal diagnostic.
type reportedError struct{ error }

func (e reportedError) Unwrap() error { return e.error }

func printCommandError(w io.Writer, err error) {
	if _, reported := errors.AsType[reportedError](err); reported {
		switch e := err.(type) {
		case reportedError:
			return
		case testRunFailure:
			printCommandError(w, e.Unwrap())
			return
		case interface{ Unwrap() []error }:
			for _, cause := range e.Unwrap() {
				printCommandError(w, cause)
			}
			return
		}
	}
	fmt.Fprintln(w, err)
}
