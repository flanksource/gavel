package main

import (
	"context"
	"fmt"

	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/clicky"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/statecache"
	"github.com/spf13/cobra"
)

type sessionListOptions struct {
	Project string `flag:"project" help:"Limit the list to a project"`
	Limit   int    `flag:"limit" help:"Maximum summaries to return (default 100)"`
	Cursor  string `flag:"cursor" help:"Continue from a previous session list page"`
}

func init() {
	root := &cobra.Command{Use: "sessions", Short: "Read Captain session summaries"}
	rootCmd.AddCommand(root)
	clicky.AddNamedCommandWithContext("list", root, sessionListOptions{}, listSessions)
}

func listSessions(ctx context.Context, options sessionListOptions) (captaindb.SessionListPage, error) {
	if options.Limit == 0 {
		options.Limit = statecache.SessionPageSize
	}
	shared, err := database.Shared(ctx)
	if err != nil {
		return captaindb.SessionListPage{}, err
	}
	if shared.Disabled() {
		return captaindb.SessionListPage{}, fmt.Errorf("session summaries require a Captain database")
	}
	captain, err := captaindb.Use(shared.Gorm())
	if err != nil {
		return captaindb.SessionListPage{}, err
	}
	return statecache.SessionSummaries(statecache.ReportCLI(ctx), captain, captaindb.SessionListFilter{
		Project: options.Project, Limit: options.Limit, Cursor: options.Cursor,
		ExcludeSubagents: true, ExcludeInactiveEmpty: true,
	})
}
