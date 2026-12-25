package database

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"path"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// publicOnlyHashes pins the scripts that must never run again on a database
// that already ran them. Do not update a hash: add a new script instead.
var publicOnlyHashes = map[string]string{
	"089_drop_captain_table_hooks.sql":           "036fdba81d7e6a132d3c8af7c2d316642d2ec35f8f2d4fda23522fe01b12c30b",
	"090_prepare_runtime_state.sql":              "5308919523ebef2b12cadaef2e0f87f393201e4e6b11cce53b86f00d8794bda7",
	"095_tenancy_prepare.sql":                    "a9e4f39e662d35c8eac5acf8b8bf8a445edcf14e0b00d754088d77c0a60b3213",
	"096_workflow_cache_prepare.sql":             "8b12ee0e2220b37f247f91446729c8f0d80de5d0043d20f6f349e9e12fd9ac2e",
	"102_todo_prompt_run_step_kind.sql":          "94da51bf91a5a6f01f73a3518c7d604256b23ca270725f9ea1080298b966ffaa",
	"150_drop_commit_stat_caches.sql":            "05349b985072fe6674e213ea98d794152c39c474b4f529b7c55126ce4c825911",
	"160_backfill_todo_pr_links.sql":             "27bdbbbb971c08c7d422b845bc9cac74e398b650829e00f0c297c7246da54998",
	"180_drop_editor_file_threads.sql":           "54d74ddf26e9daebd837b853638c0e51aff4aa0abafe62f41aed2d4614e874de",
	"182_reset_line_count_caches.sql":            "44ada0333671d7a335441f90e6a83de0d95bd02336f3f805f64daf0f65691092",
	"183_drop_comment_routes.sql":                "06f91ff464079b2175d60add47f521787a9113f636525288ac51f2550454c14c",
	"184_comment_agent_sessions_per_session.sql": "5568dc65f5c8bc5fd19ccfc790bb33a5435343eca617b11648f5fe37dada35e9",
	"185_backfill_todo_archived_at.sql":          "60b0d2d12c81fb3219a47ad53a80ab62147c4083708c4f67c5e023863c75687a",
	"186_named_model_keys.sql":                   "f55d0392c2489770c886fb9980081e621406f436a443b47de65875c66657d1fa",
	"186_reroll_usage_hours_for_run_seconds.sql": "33726cc017dbfb79741a9393e9565092688f7f3fbb2196f0ca90027955cbe26a",
	"187_merge_anthropic_key_kinds.sql":          "99780187eafb5c17755471d34901cd9836487b093ff5b29855a2545e15aed3fe",
}

func TestPublicOnlyScriptsAreUnchanged(t *testing.T) {
	assert.Len(t, publicOnlyHashes, len(publicOnlyScripts))
	for name := range publicOnlyScripts {
		sum := sha256.Sum256([]byte(readEmbeddedSchemaFile(t, "schema/"+name)))
		assert.Equal(t, publicOnlyHashes[name], hex.EncodeToString(sum[:]),
			"%s re-runs on every existing database when edited; add a new script instead", name)
	}
}

var (
	publicWord       = regexp.MustCompile(`(?i)\bpublic\b`)
	fixedSearchPath  = regexp.MustCompile(`(?i)search_path\s*(=|TO\b)|'search_path'`)
	createFunction   = regexp.MustCompile(`(?i)CREATE\s+(OR\s+REPLACE\s+)?FUNCTION`)
	currentPathSaved = regexp.MustCompile(`SET search_path FROM CURRENT`)
	// HCL declares its tables in schema.public, which sqlglot maps to the
	// configured schema. SQL inside an HCL string is not mapped.
	qualifiedInHCL = regexp.MustCompile(`(^|[^.\w])public\.\w`)
)

func TestSchemaBundleHardCodesNoSchema(t *testing.T) {
	require.NoError(t, fs.WalkDir(schemaFS, "schema", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || publicOnlyScripts[path.Base(name)] {
			return err
		}
		content := readEmbeddedSchemaFile(t, name)
		if path.Ext(name) == ".hcl" {
			assert.NotRegexp(t, qualifiedInHCL, content, "%s: leave the schema out of SQL expressions", name)
			return nil
		}
		sql := sqlComment.ReplaceAllString(content, "")
		assert.NotRegexp(t, publicWord, sql, "%s: name objects without a schema; scopeBundle sets the search_path", name)
		assert.NotRegexp(t, fixedSearchPath, sql, "%s: use SET search_path FROM CURRENT", name)
		assert.Len(t, currentPathSaved.FindAllString(sql, -1), len(createFunction.FindAllString(sql, -1)),
			"%s: every function needs SET search_path FROM CURRENT, or it depends on its caller's", name)
		return nil
	}))
}

func TestScopeScript(t *testing.T) {
	const script = "-- phase: post\n-- runs: always\n\nCREATE VIEW v AS SELECT 1 FROM captain_plans;\n"
	const gavelOnly = "-- phase: post\n\n-- captain_plans is only mentioned here.\nDELETE FROM todo_issues;\n"
	schemas := Schemas{Gavel: "gavel", Captain: "captain"}

	t.Run("sets the path below the directives and restores it", func(t *testing.T) {
		assert.Equal(t, "-- phase: post\n-- runs: always\n\n"+
			"SET LOCAL search_path TO \"gavel\", \"captain\", pg_temp;\n"+
			"CREATE VIEW v AS SELECT 1 FROM captain_plans;\n\n;RESET search_path;\n", scopeScript("1.sql", script, schemas))
	})
	t.Run("searches Captain's schema only for scripts that read Captain", func(t *testing.T) {
		assert.Contains(t, scopeScript("1.sql", gavelOnly, schemas), `SET LOCAL search_path TO "gavel", pg_temp;`)
	})
	t.Run("runs a public-only script verbatim in public and not at all elsewhere", func(t *testing.T) {
		const name = "102_todo_prompt_run_step_kind.sql"
		content := readEmbeddedSchemaFile(t, "schema/"+name)
		assert.Equal(t, content, scopeScript(name, content, Schemas{Gavel: "public", Captain: "captain"}))
		skipped := scopeScript(name, content, schemas)
		assert.Contains(t, skipped, "-- phase: post")
		assert.Empty(t, strings.TrimSpace(sqlComment.ReplaceAllString(skipped, "")))
	})
}

func TestSchemasScopeDSN(t *testing.T) {
	const url = "postgres://u:secret@host/db?sslmode=disable"
	for name, test := range map[string]struct {
		schemas   Schemas
		dsn, want string
	}{
		"unset leaves the DSN alone":              {Schemas{}, url, url},
		"public leaves a keyword DSN alone":       {Schemas{"public", "public"}, "host=h dbname=d", "host=h dbname=d"},
		"both in one schema":                      {Schemas{"apps", "apps"}, url, `postgres://u:secret@host/db?search_path=%22apps%22&sslmode=disable`},
		"Gavel's schema comes first":              {Schemas{"gavel", "captain"}, url, `postgres://u:secret@host/db?search_path=%22gavel%22%2C+%22captain%22&sslmode=disable`},
		"only Captain's schema is set":            {Schemas{"", "captain"}, url, `postgres://u:secret@host/db?search_path=%22public%22%2C+%22captain%22&sslmode=disable`},
		"replaces a search_path already in there": {Schemas{"gavel", "gavel"}, "postgres://host/db?search_path=x", `postgres://host/db?search_path=%22gavel%22`},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := test.schemas.ScopeDSN(test.dsn)
			require.NoError(t, err)
			assert.Equal(t, test.want, got)
		})
	}

	_, err := Schemas{Gavel: "gavel"}.ScopeDSN("host=h password=secret")
	require.ErrorContains(t, err, "requires a postgres:// connection URL")
	assert.NotContains(t, err.Error(), "secret")
	_, err = Schemas{Captain: `x"; DROP`}.ScopeDSN(url)
	require.ErrorContains(t, err, EnvCaptainSchema)
}
