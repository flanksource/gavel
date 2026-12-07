package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/flanksource/commons-db/connection"
	dbcontext "github.com/flanksource/commons-db/context"
	catalog "github.com/flanksource/gavel/connections"
	"github.com/flanksource/gavel/externalissues/jira"
	"github.com/flanksource/gavel/internal/statecache"
	"github.com/flanksource/gavel/tenant"
	"github.com/flanksource/gavel/verify"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func startJiraStateCache(ctx context.Context, db *gorm.DB, hosted bool) error {
	if !statecache.Enabled() {
		return nil
	}
	config, err := verify.LoadGlobalGavelConfig()
	if err != nil {
		return err
	}
	jiraConfig := config.ExternalIssues.Jira
	for _, options := range jiraConfig.CacheScopes {
		if (options.Tenant == "local") == hosted {
			continue
		}
		scope := tenant.Local()
		if hosted {
			scope.OrgID, err = uuid.Parse(options.Tenant)
			if err != nil || scope.OrgID == uuid.Nil || scope.IsLocal() {
				return fmt.Errorf("jira cache scope requires a hosted organization UUID")
			}
		}
		if db == nil || strings.TrimSpace(options.Connection) == "" || strings.TrimSpace(options.JQL) == "" {
			return fmt.Errorf("jira cache scope requires a database, connection, and JQL")
		}
		go statecache.PollScope(tenant.WithScope(ctx, scope), statecache.ScopePoll{
			Domain: statecache.Jira, Group: "jira-search:" + statecache.Identity(options),
			Interval: 2 * time.Minute, Overlap: 5 * time.Minute, FullEvery: 24 * time.Hour,
			Poll: func(ctx context.Context, since time.Time) error {
				return pollJiraStateCache(ctx, db, options, jiraConfig.IgnoreFields, since)
			},
		})
	}
	return nil
}

func pollJiraStateCache(ctx context.Context, db *gorm.DB, options verify.JiraCacheScope, ignoreFields []string, since time.Time) (returnErr error) {
	store, close, err := catalog.OpenStore(ctx, catalog.Options{DB: db, Scope: tenant.FromContext(ctx)})
	if err != nil {
		return err
	}
	defer func() { returnErr = errors.Join(returnErr, close()) }()
	conn := connection.JiraConnection{ConnectionName: options.Connection}
	if err := conn.Hydrate(dbcontext.NewContext(ctx).WithConnectionResolver(store.ResolveConnection)); err != nil {
		return err
	}
	if err := conn.ValidateResolved(); err != nil {
		return err
	}
	client, err := jira.NewClient(ctx, jira.ClientOptions{Site: conn.URL, IgnoreFields: ignoreFields,
		Credentials: jira.Credentials{Username: conn.Username.ValueStatic, APIToken: conn.Password.ValueStatic,
			AccessToken: conn.Bearer.ValueStatic, CloudID: conn.CloudID}})
	if err != nil {
		return err
	}
	return client.WarmCacheScope(ctx, jira.SearchOptions{JQL: options.JQL, Fields: options.Fields}, since)
}
