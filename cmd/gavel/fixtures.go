package main

import (
	"fmt"
	"os"
	"time"

	"github.com/flanksource/gavel/cmd/gavel/fixtureargs"
	"github.com/flanksource/gavel/fixtures"
	_ "github.com/flanksource/gavel/fixtures/kinds/all"
	_ "github.com/flanksource/gavel/pr/verification"
	"github.com/spf13/cobra"
)

var (
	fixturesUpdateGolden    bool
	fixturesAllowWrites     bool
	fixturesShowPassed      bool
	fixturesShowStdout      string
	fixturesShowStderr      string
	fixturesSchema          bool
	fixturesTraces          string
	fixturesBenchmark       bool
	fixturesBaseline        string
	fixturesProfile         bool
	fixturesMaxDeviationPct float64
	fixturesMaxTime         time.Duration
	fixturesMaxMemory       string
	fixturesMaxIORead       string
	fixturesMaxIOWrite      string
	fixturesMaxSQLTime      time.Duration
	fixturesMaxSQLQuery     time.Duration
	fixturesMaxSQLQueries   int
	fixturesMaxSlowSQL      int
	fixturesRecords         string
	fixturesFacetRuntime    string
	fixturesIncludes        []string
)

var fixturesCmd = &cobra.Command{
	Use:          "fixtures [fixture-files...]",
	Short:        "Run fixture-based tests from YAML, JSON, and Markdown",
	Args:         fixturesArgs,
	RunE:         runFixtures,
	SilenceUsage: true,
}

func fixturesArgs(cmd *cobra.Command, args []string) error {
	if fixturesSchema || fixturesUI.Edit || fixturesRemote.managesRuns() {
		return nil
	}
	return cobra.MinimumNArgs(1)(cmd, args)
}

func init() {
	fixturesCmd.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		// Cobra inherits a help func down the tree, so without this guard
		// `gavel fixtures outline --help` would print the parent's page and the
		// subcommand's own description would never be reachable. Delegating to
		// the parent chain resolves to cobra's default renderer.
		if cmd != fixturesCmd {
			fixturesCmd.Parent().HelpFunc()(cmd, args)
			return
		}
		if len(fixtureFiles) > 0 {
			fmt.Fprintln(os.Stderr, fixtureFilesHelp(cmd, fixtureFiles).ANSI())
			return
		}
		fmt.Fprintln(os.Stderr, fixturesHelp(cmd).ANSI())
	})
	fixturesCmd.Flags().BoolVar(&fixturesUpdateGolden, "update-golden", false,
		"Rewrite @file stdout/stderr expectations with actual output instead of failing on mismatch")
	fixturesCmd.Flags().BoolVar(&fixturesShowPassed, "show-passed", false, "Show passed fixture results in output")
	fixturesCmd.Flags().StringVar(&fixturesShowStdout, "show-stdout", string(fixtures.OutputOnFailure),
		"When to show stdout: Never, OnFailure, Always")
	fixturesCmd.Flags().StringVar(&fixturesShowStderr, "show-stderr", string(fixtures.OutputOnFailure),
		"When to show stderr: Never, OnFailure, Always")
	fixturesCmd.Flags().BoolVar(&fixturesSchema, "schema", false, "Print the YAML/JSON document and Markdown frontmatter and fence schema bundle and exit")
	fixturesCmd.Flags().StringVar(&fixturesTraces, "traces", "",
		"Trace kinds armed, test-scoped with default params, for fixtures that declare no `traces:` of their own: http_proxy, pg_proxy, terminal, http, sql_statements, process_tree, process_samples (comma-separated)")
	fixturesCmd.Flags().BoolVar(&fixturesBenchmark, "benchmark", false, "Record and show fixture and prerequisite durations in .gavel/benchmarks/fixtures/run-<timestamp>.json")
	fixturesCmd.Flags().StringVar(&fixturesBaseline, "baseline", "", "Compare benchmark metrics with a saved fixture benchmark JSON report (see --max-deviation-pct)")
	fixturesCmd.Flags().BoolVar(&fixturesProfile, "profile", false, "Record the fixture process tree's CPU, memory and disk I/O, and ingest declared goProfiles pprof files into the run's goprof trace")
	fixturesCmd.Flags().Float64Var(&fixturesMaxDeviationPct, "max-deviation-pct", 0, "Fail fixtures whose measured metrics regress beyond this percentage from --baseline")
	fixturesCmd.Flags().DurationVar(&fixturesMaxTime, "max-time", 0, "Fail fixtures taking longer than this duration")
	fixturesCmd.Flags().StringVar(&fixturesMaxMemory, "max-memory", "", "Fail fixtures exceeding this peak RSS byte size (for example 512MiB)")
	fixturesCmd.Flags().StringVar(&fixturesMaxIORead, "max-io-read", "", "Fail fixtures exceeding this observed disk read byte size")
	fixturesCmd.Flags().StringVar(&fixturesMaxIOWrite, "max-io-write", "", "Fail fixtures exceeding this observed disk write byte size")
	fixturesCmd.Flags().DurationVar(&fixturesMaxSQLTime, "max-sql-time", 0, "Fail fixtures exceeding this total SQL duration")
	fixturesCmd.Flags().DurationVar(&fixturesMaxSQLQuery, "max-sql-query", 0, "Fail fixtures exceeding this longest SQL query duration")
	fixturesCmd.Flags().IntVar(&fixturesMaxSQLQueries, "max-sql-queries", 0, "Fail fixtures exceeding this SQL statement count")
	fixturesCmd.Flags().IntVar(&fixturesMaxSlowSQL, "max-slow-sql", 0, "Fail fixtures exceeding this slow SQL statement count")
	fixturesCmd.Flags().StringVar(&fixturesRecords, "records", "", "Record query steps' rows into the named record store .gavel/records/<name>, over each fixture's records:, so a re-run reopens it (default each run's own store)")
	fixturesCmd.Flags().BoolVar(&fixturesAllowWrites, "allow-pr-mutations", false, "Authorize pull_request steps to commit, push and resolve review threads")
	fixturesCmd.Flags().StringVar(&fixturesFacetRuntime, "facet-runtime", "", "Page runtime for every form page and facet runtime-mode step, over each step's runtime: (clicky-ui, facet, facet@<version> or a runtime folder)")
	fixturesCmd.Flags().StringArrayVar(&fixturesIncludes, fixtureargs.IncludeFlag, nil, "Partial fixture file (path relative to the current directory, like the fixture paths, or gavel:<name>) merged under every fixture document, below its own include: (repeatable)")
	rootCmd.AddCommand(fixturesCmd)
}
