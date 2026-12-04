package jira

import (
	"context"
	"fmt"

	"github.com/flanksource/clicky/task"
)

type CatalogOptions struct {
	NoCache bool
	Store   CatalogStore
}

func (c *Client) Catalog(ctx context.Context, options CatalogOptions) (map[string]FieldDefinition, error) {
	return runJiraTask(ctx, "Load Jira field catalog", func(ctx context.Context, progress *task.Task) (map[string]FieldDefinition, error) {
		progress.SetDescription("Resolving Jira account")
		account, err := c.api.Account(ctx)
		if err != nil {
			return nil, err
		}
		progress.SetDescription("Reading field catalog cache")
		fields, err := options.Store.Resolve(ctx, CatalogScope{Site: c.Site, Account: account}, options.NoCache, func(ctx context.Context) ([]FieldDefinition, error) {
			progress.SetDescription("Refreshing field catalog from Jira")
			return c.api.Fields(ctx)
		})
		if err != nil {
			return nil, err
		}
		progress.SetDescription(fmt.Sprintf("Loaded %d field definitions", len(fields)))
		return fields, nil
	})
}
