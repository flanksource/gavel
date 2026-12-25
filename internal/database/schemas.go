// The PostgreSQL schemas Gavel's and Captain's objects live in, and how Gavel's
// migration scripts and connections are pointed at them.
package database

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"regexp"
	"strings"
	"testing/fstest"

	commonsdb "github.com/flanksource/commons-db/db"
	"github.com/flanksource/commons-db/migrate"
	"github.com/lib/pq"
)

const defaultSchema = "public"

// Schemas names the schema of Gavel's own objects and the schema Captain's
// tables are in. An empty name means public.
type Schemas struct {
	Gavel   string
	Captain string
}

func schemasFromEnvironment() Schemas {
	return Schemas{
		Gavel:   strings.TrimSpace(os.Getenv(EnvSchema)),
		Captain: strings.TrimSpace(os.Getenv(EnvCaptainSchema)),
	}
}

// resolved fills in public for empty names and rejects invalid ones.
func (s Schemas) resolved() (Schemas, error) {
	for _, name := range []*string{&s.Gavel, &s.Captain} {
		if *name == "" {
			*name = defaultSchema
		}
	}
	if err := migrate.ValidateSchemaName(s.Gavel); err != nil {
		return s, fmt.Errorf("gavel database schema (%s): %w", EnvSchema, err)
	}
	if err := migrate.ValidateSchemaName(s.Captain); err != nil {
		return s, fmt.Errorf("captain database schema (%s): %w", EnvCaptainSchema, err)
	}
	return s, nil
}

func (s Schemas) gavelTable(name string) string { return pq.QuoteIdentifier(s.Gavel) + "." + name }

func (s Schemas) captainTable(name string) string { return pq.QuoteIdentifier(s.Captain) + "." + name }

// searchPath lists Gavel's schema, where new objects are created, then
// Captain's when it is a different one.
func (s Schemas) searchPath() string {
	names := pq.QuoteIdentifier(s.Gavel)
	if s.Captain != s.Gavel {
		names += ", " + pq.QuoteIdentifier(s.Captain)
	}
	return names
}

// ScopeDSN returns dsn with a search_path that finds both schemas, so queries
// need not name one. With both in public it returns dsn unchanged.
func (s Schemas) ScopeDSN(dsn string) (string, error) {
	s, err := s.resolved()
	if err != nil {
		return "", err
	}
	if s.Gavel == defaultSchema && s.Captain == defaultSchema {
		return dsn, nil
	}
	parsed, err := url.Parse(dsn)
	if err != nil || (parsed.Scheme != "postgres" && parsed.Scheme != "postgresql") {
		// Not wrapping err: it quotes the DSN, which can hold a password.
		return "", errors.New("a database schema other than public requires a postgres:// connection URL")
	}
	query := parsed.Query()
	query.Set("search_path", s.searchPath())
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

// publicOnlyScripts are one-time upgrades of databases migrated before the
// schemas were configurable, when everything was in public. They name public
// and must not be edited: sqlglot re-runs an edited script, and re-running some
// of them fails (102 narrows a CHECK that 140 has since opened) or changes data
// (185 would archive issues cancelled since). A Gavel schema other than public
// was never migrated by those versions, so there they have nothing to upgrade.
var publicOnlyScripts = map[string]bool{
	"089_drop_captain_table_hooks.sql":           true,
	"090_prepare_runtime_state.sql":              true,
	"095_tenancy_prepare.sql":                    true,
	"096_workflow_cache_prepare.sql":             true,
	"102_todo_prompt_run_step_kind.sql":          true,
	"150_drop_commit_stat_caches.sql":            true,
	"160_backfill_todo_pr_links.sql":             true,
	"180_drop_editor_file_threads.sql":           true,
	"182_reset_line_count_caches.sql":            true,
	"183_drop_comment_routes.sql":                true,
	"184_comment_agent_sessions_per_session.sql": true,
	"185_backfill_todo_archived_at.sql":          true,
	"186_named_model_keys.sql":                   true,
	"186_reroll_usage_hours_for_run_seconds.sql": true,
	"187_merge_anthropic_key_kinds.sql":          true,
}

var (
	sqlComment  = regexp.MustCompile(`--[^\n]*`)
	captainName = regexp.MustCompile(`\bcaptain_\w`)
)

// scopeBundle returns the bundle with every script run under a search_path set
// for these schemas. The path is part of what sqlglot hashes, so moving Captain
// to another schema re-creates the views and functions that read it.
func scopeBundle(bundle fs.FS, schemas Schemas) (fs.FS, error) {
	files := fstest.MapFS{}
	err := fs.WalkDir(bundle, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(bundle, name)
		if err != nil {
			return err
		}
		if path.Ext(name) == ".sql" {
			content = []byte(scopeScript(path.Base(name), string(content), schemas))
		}
		files[name] = &fstest.MapFile{Data: content}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scope Gavel migrations to schema %s: %w", schemas.Gavel, err)
	}
	return files, nil
}

func scopeScript(name, content string, schemas Schemas) string {
	header, body := splitScriptHeader(content)
	if publicOnlyScripts[name] {
		if schemas.Gavel == defaultSchema {
			return content
		}
		return header // Its directives stay, because other scripts depend on it.
	}
	// Captain's schema is searched only by scripts that read Captain. In the
	// others, a table missing from Gavel's schema must not resolve to one of the
	// same name in Captain's.
	searchPath := pq.QuoteIdentifier(schemas.Gavel)
	if captainName.MatchString(sqlComment.ReplaceAllString(body, "")) {
		searchPath = schemas.searchPath()
	}
	// pg_temp is searched first unless named, which would let a session's
	// temporary table stand in for a real one inside a function. The path is reset
	// because sqlglot records the script in its ledger in the same transaction.
	return header + "SET LOCAL search_path TO " + searchPath + ", pg_temp;\n" + body + "\n;RESET search_path;\n"
}

// splitScriptHeader separates the leading comments, where sqlglot reads the
// script's directives, from the statements.
func splitScriptHeader(content string) (header, body string) {
	rest := content
	for rest != "" {
		line, after, _ := strings.Cut(rest, "\n")
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "--") {
			break
		}
		rest = after
	}
	return content[:len(content)-len(rest)], rest
}

// checkCaptainSchema stops a migration whose EnvCaptainSchema is not where
// Captain's tables are. With a second Captain in Gavel's schema, unqualified
// names would find that one. With an empty new Captain next to Gavel rows that
// point into the old one, sweepOwnershipOrphans would delete those rows.
func checkCaptainSchema(ctx context.Context, dsn string, schemas Schemas) (returnErr error) {
	pool, err := commonsdb.NewDB(dsn)
	if err != nil {
		return fmt.Errorf("open Gavel database to find Captain: %w", err)
	}
	defer func() { returnErr = errors.Join(returnErr, pool.Close()) }()
	exists := func(query string, args ...any) (found bool, err error) {
		if err := pool.QueryRowContext(ctx, query, args...).Scan(&found); err != nil {
			return false, fmt.Errorf("find Captain in schema %s: %w", schemas.Captain, err)
		}
		return found, nil
	}
	const tableExists = `SELECT to_regclass($1) IS NOT NULL`
	if schemas.Captain != schemas.Gavel {
		if found, err := exists(tableExists, schemas.gavelTable("captain_sessions")); err != nil {
			return err
		} else if found {
			return fmt.Errorf("%s is %s, but Gavel's schema %s also has Captain's tables and Gavel would use those: move them to %s, or set %s to %s",
				EnvCaptainSchema, schemas.Captain, schemas.Gavel, schemas.Captain, EnvCaptainSchema, schemas.Gavel)
		}
	}
	if found, err := exists(tableExists, schemas.captainTable("captain_sessions")); err != nil || found {
		return err
	}
	var links []string
	for _, guard := range captainDeleteGuards {
		links = append(links, guard.HostTable)
	}
	for _, sweep := range ownershipSweeps {
		links = append(links, sweep.Sidecar)
	}
	for _, link := range links {
		table := schemas.gavelTable(link)
		if found, err := exists(tableExists, table); err != nil {
			return err
		} else if !found {
			continue
		}
		if found, err := exists(`SELECT EXISTS (SELECT 1 FROM ` + table + `)`); err != nil {
			return err
		} else if found {
			return fmt.Errorf("captain has no tables in schema %s, but %s holds rows that point to Captain: set %s to the schema Captain's tables are in, or move them first",
				schemas.Captain, table, EnvCaptainSchema)
		}
	}
	return nil
}
