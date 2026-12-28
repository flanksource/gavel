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
	"github.com/flanksource/commons-db/connection/awssdk"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/commons/properties"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/internal/database"
	ui "github.com/flanksource/gavel/pr/ui"
	"github.com/flanksource/gavel/slots"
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
		dir, err := processWorkingDir()
		if err != nil {
			return err
		}
		// The CLI's own working directory is its trusted root: the call runs
		// exactly there, never beneath some other tree.
		ctx, err := clicky.ContextWithWorkingDir(cmd.Context(), dir, dir)
		if err != nil {
			return err
		}
		dirs, err := workspace.Resolve(dir)
		if err != nil {
			return err
		}
		cmd.SetContext(workspace.With(ctx, dirs))
		return startCommandTelemetry(cmd)
	},
}

// getWorkingDir is the directory one command call runs in: the per-call
// directory on ctx (set by the root pre-run on the CLI, or by the in-process
// tool executor from a call's `cwd`), else the process's --cwd or cwd — the
// same answer the pre-run gives a tool call that pinned none.
func getWorkingDir(ctx context.Context) (string, error) {
	if dir := clicky.WorkingDirFromContext(ctx); dir != "" {
		return dir, nil
	}
	return processWorkingDir()
}

// processWorkingDir resolves the process-wide --cwd flag, else the process
// working directory. Only the root pre-run and commands that take no context
// (and so can never run in a per-call directory) read it directly.
func processWorkingDir() (string, error) {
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
// --work-dir when set, else the call's (see contextDirs).
func commandDirs(ctx context.Context, workDir string) (workspace.Dirs, error) {
	if workDir != "" {
		return workspace.Resolve(workDir)
	}
	return contextDirs(ctx)
}

// contextDirs is the workspace of the call's working directory. The Dirs on
// ctx are reused only when they were resolved for that directory: an
// in-process tool call skips the root pre-run, so ctx can carry the serving
// process's workspace while the call is pinned to another worktree.
func contextDirs(ctx context.Context) (workspace.Dirs, error) {
	dir, err := getWorkingDir(ctx)
	if err != nil {
		return workspace.Dirs{}, err
	}
	if dirs, err := workspace.From(ctx); err == nil && dirs.Invocation == dir {
		return dirs, nil
	}
	return workspace.Resolve(dir)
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
	return markServingMCP(gavelMCPBuilder().Command())
}

// gavelMCPBuilder is `gavel mcp`'s configuration over rootCmd: the exclusions
// and ignored parameters the in-process tool catalog shares.
func gavelMCPBuilder() *mcp.Builder {
	cfg := mcp.DefaultConfig()
	cfg.Name = "gavel"
	cfg.Description = "Gavel CLI as an MCP server - lint, test, commit, pr, fixtures, status, and repository workflows"
	cfg.Version = version
	// Past the 20 minutes a test run gives itself, so the run reports its own timeout.
	cfg.Security.TimeoutSeconds = 25 * 60
	cfg.Security.RequireConfirmation = false

	server := mcp.NewMcpServer(rootCmd).
		WithConfig(cfg).
		AutoExpose().
		WithExclude(gavelMCPExcludedCommands()...)
	for _, rule := range gavelMCPIgnoredParams() {
		server = server.IgnoreParams(rule.ToolGlob, rule.Params...)
	}
	return server.WithFormat(formatters.FormatOptions{Markdown: true, NoColor: true})
}

// gavelMCPIgnoredParams are the parameters hidden from each tool, keyed by a
// glob over the space-joined command path. `gavel mcp` and the dashboard's
// in-process tool catalog (newGavelToolCatalog) both read them.
func gavelMCPIgnoredParams() []mcp.IgnoredParamRule {
	return []mcp.IgnoredParamRule{
		{ToolGlob: "*", Params: gavelMCPGlobalIgnoredParams()},
		{ToolGlob: "test", Params: gavelMCPTestIgnoredParams()},
		{ToolGlob: "verify", Params: append(gavelMCPTestIgnoredParams(), refConflicts...)},
		{ToolGlob: "commit", Params: gavelMCPCommitIgnoredParams()},
		{ToolGlob: "pr create", Params: []string{"base"}},
		{ToolGlob: "pr list", Params: gavelMCPPRListIgnoredParams()},
		{ToolGlob: "pr status", Params: gavelMCPPRStatusIgnoredParams()},
		{ToolGlob: "pr logs", Params: gavelMCPFormatIgnoredParams()},
		{ToolGlob: "repomap get", Params: []string{"args"}},
		{ToolGlob: "repomap view", Params: []string{"args"}},
	}
}

// gavelMCPExcludedCommands returns regexp patterns matched against the
// space-joined cobra command path, e.g. "git amend-commits". Anchor with ^...$
// so "^git$" does not match "git summary". `gavel mcp` and the dashboard's
// in-process tool catalog both read them.
func gavelMCPExcludedCommands() []string {
	// Operations that start an agent run are no agent's tool (ui.AgentRunCommands).
	return append(ui.AgentRunCommands(),
		"^action-watchdog$",
		// The MCP server itself and the dashboard server: clicky's MCP builder
		// skips mcp and version on its own, the in-process catalog does not.
		"^mcp$", "^mcp ", "^version$", "^serve$",
		// Interactive authentication and credential mutation are not agent tools.
		"^login$", "^logout$", "^whoami$", "^org$", "^org ", "^ssh-key$", "^ssh-key ",
		"^connections$", "^connections ",
		// needs a GitHub Actions job's OIDC token, or a sandbox job's run token
		"^ci$", "^ci ", "^runner$", "^runner ",
		// long-running servers that would block the MCP request indefinitely
		"^edit$", "^credential-provider$",
		// hidden branch-landing internals (the dashboard's checkout flows run them)
		// and the hidden __ helpers gavel starts itself;
		// the in-process catalog never offers a hidden command, so neither does MCP
		"^git merge$", "^git promote$", "^__",
		// an entity's `list` subcommand is the same operation as the entity
		// command itself, which is the list tool; the catalog offers it once
		"^comments list$", "^comment-lint list$", "^todo list$", "^project list$", "^prompt list$",
		"^git worktree list$", "^git branch list$",
		"^ssh$", "^ssh ",
		"^ui$", "^ui ",
		// top-level lint/test are enough; framework/linter aliases duplicate the same options
		"^lint ",
		"^test ",
		// OS-level daemon/service installers
		"^system$", "^system ",
		// expensive AI, history-rewriting, or large-analysis workflows. The todo
		// entity's own operations are tools, permissioned by their hints; the
		// plain commands under it that run an agent in the foreground or merge
		// branches are not.
		"^todo plan ", "^todo land$", "^pr ai-fix$",
		"^bench$", "^bench ",
		// raw content on stdout, and a deletion across every organization
		"^artifacts get$", "^artifacts prune$",
		"^git amend-commits$",
		"^git analyze$",
		"^git history$",
		"^git init-config$",
		// a foreground supervisor that runs until interrupted, and captain's
		// stdin-driven fixture-runner contract: neither answers a tool call
		"^proc run$", "^fixtures run$",
	)
}

// inProcessExcludedCommands are excluded from the in-process catalog on top of
// gavelMCPExcludedCommands. Plain test and lint run in the serving process and
// write its exit code, as does verify, which is both; a call uses git_worktree_test and
// git_worktree_lint, which run them as subprocesses. `gavel mcp` is its own process and keeps them.
func inProcessExcludedCommands() []string {
	return append(gavelMCPExcludedCommands(), "^test$", "^lint$", "^verify$")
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
	if served, err := slots.ServeDaemonFromEnv(); served {
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	// AWS connections without static keys (shared profiles, SSO,
	// credential_process) resolve through the SDK chain, in the CLI and in the
	// fixture worker alike.
	awssdk.Install()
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
	// here: generate the entities into it, then wire --interactive (argument
	// forms) over all of it.
	if err := mountEntityTree(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	extensions.CobraExtensions(rootCmd).Interactive()
	if err := registerFixtureParamFlags(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	args, err := prAIFixArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	rootCmd.SetArgs(args)
	err = rootCmd.Execute()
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
