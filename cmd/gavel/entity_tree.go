package main

import (
	"fmt"
	"sync"

	"github.com/flanksource/clicky"
	"github.com/flanksource/gavel/pr/ui"
	"github.com/spf13/cobra"
)

// mountEntityTree generates every registered entity into rootCmd, once, making
// it the process's one command tree: the CLI, `gavel mcp`, the in-process tool
// catalog and the dashboard's /api/v1 are all derived from it. It runs after
// every init() has registered its commands and RegisterSubCommandFn children.
var mountEntityTree = sync.OnceValue(func() error {
	if err := ui.RegisterEntities(); err != nil {
		return fmt.Errorf("register the dashboard entities: %w", err)
	}
	clicky.GenerateCLI(rootCmd)
	failOnBulkFailures()
	if err := adaptCommentsCommand(rootCmd); err != nil {
		return err
	}
	if err := rejectStrayArgs(rootCmd, "todo", "project", "pr"); err != nil {
		return err
	}
	if err := describeTodoCommands(rootCmd); err != nil {
		return err
	}
	if err := describePRCommands(rootCmd); err != nil {
		return err
	}
	if err := keepCommandLines(rootCmd); err != nil {
		return err
	}
	ui.SetEntityRoot(rootCmd)
	return nil
})

// rejectStrayArgs makes each named entity command, whose own run is its list,
// refuse a positional argument: the list takes only flags, so a word there is
// a mistyped or removed subcommand (`todo verify`) and must not list instead.
func rejectStrayArgs(root *cobra.Command, names ...string) error {
	for _, name := range names {
		command, _, err := root.Find([]string{name})
		if err != nil || command == root {
			return fmt.Errorf("the %s entity was not generated into %s: %v", name, root.Name(), err)
		}
		command.Args = cobra.NoArgs
	}
	return nil
}
