package database

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/clicky/shutdown"
	artifactschema "github.com/flanksource/commons-db/artifact/schema"
	commonsdb "github.com/flanksource/commons-db/db"
	"github.com/flanksource/commons-db/migrate"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/service"
	"github.com/flanksource/gavel/tenant"
	"github.com/spf13/pflag"
	"github.com/zclconf/go-cty/cty"
	"gorm.io/gorm"
)

const (
	// EnvDSN is the preferred PostgreSQL connection string for all Gavel data.
	EnvDSN = "GAVEL_DB_DSN"
	// EnvDisable disables all database-backed caches when set to "off".
	EnvDisable = "GAVEL_DB"

	// LegacyEnvDSN and LegacyEnvDisable remain supported for compatibility.
	LegacyEnvDSN     = "GAVEL_GITHUB_CACHE_DSN"
	LegacyEnvDisable = "GAVEL_GITHUB_CACHE"
	databaseURLFlag  = "db-url"

	// EnvSchema and EnvCaptainSchema name the PostgreSQL schemas holding Gavel's
	// and Captain's objects. Both default to public.
	EnvSchema        = "GAVEL_DB_SCHEMA"
	EnvCaptainSchema = "GAVEL_CAPTAIN_DB_SCHEMA"

	// migrationAdvisoryLockID is the ASCII encoding of "GavelDBM". A stable
	// PostgreSQL session lock serializes independently started Gavel processes
	// across the complete Captain-then-Gavel migration lifecycle.
	migrationAdvisoryLockID int64 = 0x476176656c44424d
	migrationUnlockTimeout        = 5 * time.Second
)

var databaseURL string

// BindDatabaseURLFlag exposes the shared process database as a root persistent
// flag. The explicit CLI value wins over environment variables and db.json.
func BindDatabaseURLFlag(flags *pflag.FlagSet) {
	flags.StringVar(&databaseURL, databaseURLFlag, "", "PostgreSQL database URL (overrides environment and db.json)")
}

//go:embed schema/*.hcl schema/*.sql schema/150_local/*.sql
var schemaFS embed.FS

//go:embed schema/*.hcl schema/*.sql
var hostedSchemaFS embed.FS

// DB owns one application database pool and the metadata used by status views.
// A disabled DB is a valid handle with no underlying connection.
type DB struct {
	gorm          *gorm.DB
	disabled      bool
	shared        bool
	migrated      bool
	dsn           string
	dsnSource     string
	disableSource string
}

// Option configures a Gavel database open.
type Option func(*openOptions)

type openOptions struct {
	migrate bool
	schemas *Schemas
}

// WithMigrations applies Captain's and Gavel's schemas before opening.
func WithMigrations() Option {
	return func(options *openOptions) { options.migrate = true }
}

// WithSchemas selects the schemas instead of EnvSchema and EnvCaptainSchema.
func WithSchemas(schemas Schemas) Option {
	return func(options *openOptions) { options.schemas = &schemas }
}

func resolveOpenOptions(optionFns ...Option) openOptions {
	var options openOptions
	for _, option := range optionFns {
		if option != nil {
			option(&options)
		}
	}
	return options
}

type openDependencies struct {
	disabled func() (string, bool)
	resolve  func() (string, string, error)
	migrate  func(context.Context, string, Schemas) error
	open     func(string, *gorm.Config) (*gorm.DB, error)
}

var defaultOpenDependencies = openDependencies{
	disabled: disabledByEnvironment,
	resolve:  resolveDSN,
	migrate:  migrateDatabase,
	open:     commonsdb.NewGorm,
}

// Open resolves and opens the configured PostgreSQL backend. It does not run
// migrations unless WithMigrations is supplied. With no configuration it
// returns a disabled handle so commands can continue without caching.
func Open(ctx context.Context, options ...Option) (*DB, error) {
	return open(ctx, defaultOpenDependencies, options...)
}

func open(ctx context.Context, deps openDependencies, optionFns ...Option) (*DB, error) {
	options := resolveOpenOptions(optionFns...)
	if source, disabled := deps.disabled(); disabled {
		logger.Debugf("gavel database disabled via %s=off", source)
		return &DB{disabled: true, disableSource: source}, nil
	}

	dsn, source, err := deps.resolve()
	if err != nil {
		return nil, err
	}
	if dsn == "" {
		logger.Debugf("gavel database disabled: %s not set and no db config", EnvDSN)
		return &DB{disabled: true}, nil
	}

	schemas := schemasFromEnvironment()
	if options.schemas != nil {
		schemas = *options.schemas
	}
	if schemas, err = schemas.resolved(); err != nil {
		return nil, err
	}
	scopedDSN, err := schemas.ScopeDSN(dsn)
	if err != nil {
		return nil, err
	}

	if options.migrate {
		if err := deps.migrate(ctx, dsn, schemas); err != nil {
			return nil, err
		}
	}

	// commonsdb.NewGorm installs its SQL statement plugin, which publishes each
	// statement as the own database's (connection.OwnDatabase) while an
	// `sql_statements` trace observes it — how a fixture traces gavel's queries.
	config := commonsdb.DefaultGormConfig()
	config.Logger = queryLog{config.Logger}
	// Name columns instead of SELECT *: Captain and Gavel migrate this shared
	// database while other pools stay open, and an added column would otherwise
	// change the result type of statements those pools already prepared.
	config.QueryFields = true

	gormDB, err := deps.open(scopedDSN, config)
	if err != nil {
		return nil, fmt.Errorf("open gavel database: %w", err)
	}
	return &DB{gorm: gormDB, migrated: options.migrate, dsn: scopedDSN, dsnSource: source}, nil
}

// Migrate applies Captain's and Gavel's schemas (comments included) to dsn,
// as WithMigrations does on open, for hosts and tests that own their DSN. It
// uses public unless WithSchemas is given, and does not read the environment:
// such a host opens its own pool, which Schemas.ScopeDSN points at the schemas.
func Migrate(ctx context.Context, dsn string, optionFns ...Option) error {
	var schemas Schemas
	if options := resolveOpenOptions(optionFns...); options.schemas != nil {
		schemas = *options.schemas
	}
	schemas, err := schemas.resolved()
	if err != nil {
		return err
	}
	return migrateDatabase(ctx, dsn, schemas)
}

func migrateDatabase(ctx context.Context, dsn string, schemas Schemas) error {
	return withMigrationAdvisoryLock(ctx, dsn, func() error {
		if err := checkCaptainSchema(ctx, dsn, schemas); err != nil {
			return err
		}
		// Captain owns its schema and must migrate before Gavel's projection
		// functions (which read Captain tables) exist and before Gavel registers
		// its delete guards through Captain's API. Gavel installs no DDL on
		// Captain's tables. All of it runs under one cross-process lifecycle lock.
		if err := captaindb.Migrate(ctx, dsn, captaindb.WithSchema(schemas.Captain)); err != nil {
			return err
		}
		if err := artifactschema.Migrate(ctx, dsn, migrate.WithSchema(schemas.Gavel), migrate.WithExclude("artifacts.artifacts_tenant_fk")); err != nil {
			return fmt.Errorf("migrate artifact store: %w", err)
		}
		// Before the schema drops job_log_caches.logs_gz.
		if err := moveInlineJobLogs(ctx, dsn, schemas); err != nil {
			return err
		}
		if err := applyGavelSchema(ctx, dsn, schemas); err != nil {
			return err
		}
		if err := registerCaptainDeleteGuards(ctx, dsn, schemas); err != nil {
			return err
		}
		return sweepOwnershipOrphans(ctx, dsn, schemas)
	})
}

// schemaExclusions are objects Atlas must not inspect: Captain's tables, and
// constraints and views installed by the SQL scripts instead of the HCL.
var schemaExclusions = []string{
	"captain_*",
	"artifacts", // Managed by commons-db/artifact/schema.
	// Installed by 151_tenancy_local_org.sql.
	"todo_workspaces.todo_workspaces_org_id_fkey",
	"todo_labels.todo_labels_org_id_fkey",
	"session_owners.session_owners_org_id_fkey",
	"api_token_owners.api_token_owners_org_id_fkey",
	"runtime_profile_owners.runtime_profile_owners_org_id_fkey",
	"runtime_preset_owners.runtime_preset_owners_org_id_fkey",
	"git_agent_task_owners.git_agent_task_owners_org_id_fkey",
	"http_cache_entries", // Retired response cache. Leave existing installations untouched.
	"workflow_run_caches.workflow_run_caches_org_id_fkey",
	"job_log_caches.job_log_caches_org_id_fkey",
	"workflow_def_caches.workflow_def_caches_org_id_fkey",
	"seen_prs.seen_prs_org_id_fkey",
	"pull_requests.pull_requests_org_id_fkey",
	"test_run_caches.test_run_caches_org_id_fkey",
	"test_run_cursors.test_run_cursors_org_id_fkey",
	"file_scans.file_scans_org_id_fkey",
	"violations.violations_org_id_fkey",
	"linter_executions.linter_executions_org_id_fkey",
	"debounce_metadata.debounce_metadata_org_id_fkey",
	"task_run_history.task_run_history_org_id_fkey",
	"git_repos.git_repos_org_id_fkey",
	"todo_issue_plan_revision_details",
	"todo_issue_runtime",
	// Installed by 170_git_worktree_overview.sql and 171_git_repo_overview.sql.
	"git_repo_generation_seq",
	"git_repo_overview",
	"git_worktree_overview",
}

func applyGavelSchema(ctx context.Context, dsn string, schemas Schemas) error {
	bundle := schemaFS
	if tenant.Hosted() {
		bundle = hostedSchemaFS
	}
	scoped, err := scopeBundle(bundle, schemas)
	if err != nil {
		return err
	}
	if err := migrate.Apply(ctx, dsn, scoped,
		migrate.WithSchema(schemas.Gavel),
		migrate.WithVariables(map[string]cty.Value{"hosted": cty.BoolVal(tenant.Hosted())}),
		migrate.WithDir("schema"),
		migrate.WithName("gavel"),
		migrate.WithExclude(schemaExclusions...),
	); err != nil {
		return fmt.Errorf("migrate gavel database: %w", err)
	}
	return nil
}

// captainDeleteGuards are the Gavel link columns that hold Captain row ids.
// Captain rejects deleting a referenced run or plan (SQLSTATE 23503,
// constraint captain_delete_guard) until Gavel unlinks it, as the foreign keys
// Gavel used to add onto Captain's tables did. HostTable is qualified with
// Gavel's schema on registration.
var captainDeleteGuards = []captaindb.DeleteGuard{
	{Table: captaindb.DeleteGuardPromptRuns, HostTable: "todo_issue_prompt_runs", HostColumn: "prompt_run_id", Owner: "gavel"},
	{Table: captaindb.DeleteGuardPlans, HostTable: "todo_issue_plans", HostColumn: "plan_id", Owner: "gavel"},
}

// registerCaptainDeleteGuards runs after Gavel's schema exists, because
// Captain refuses a guard whose host column it cannot resolve.
func registerCaptainDeleteGuards(ctx context.Context, dsn string, schemas Schemas) (returnErr error) {
	captain, err := captaindb.Open(ctx, captaindb.WithDSN(dsn), captaindb.WithSchema(schemas.Captain))
	if err != nil {
		return fmt.Errorf("open Captain database to register Gavel delete guards: %w", err)
	}
	defer func() {
		if err := captain.Close(); err != nil {
			returnErr = errors.Join(returnErr, err)
		}
	}()
	for _, guard := range captainDeleteGuards {
		guard.HostTable = schemas.gavelTable(guard.HostTable)
		if err := captain.RegisterDeleteGuard(ctx, guard); err != nil {
			return err
		}
	}
	return nil
}

// ownershipSweep names a Gavel ownership sidecar, its Captain ID column, and the
// Captain table that column points into.
type ownershipSweep struct {
	Sidecar, Column, Resource string
}

// ownershipSweeps are the sidecars that hold Captain IDs without foreign keys,
// because Gavel installs no DDL on Captain's tables.
var ownershipSweeps = []ownershipSweep{
	{Sidecar: "session_owners", Column: "session_id", Resource: "captain_sessions"},
	{Sidecar: "api_token_owners", Column: "token_id", Resource: "captain_api_tokens"},
	{Sidecar: "git_agent_task_owners", Column: "task_id", Resource: "captain_git_agent_tasks"},
	{Sidecar: "runtime_profile_owners", Column: "profile_id", Resource: "captain_runtime_profiles"},
	{Sidecar: "runtime_preset_owners", Column: "preset_id", Resource: "captain_runtime_presets"},
}

// sweepOwnershipOrphans deletes sidecar rows whose Captain resource was deleted:
// such a row owns nothing. It runs on every migration, after the schema exists.
func sweepOwnershipOrphans(ctx context.Context, dsn string, schemas Schemas) (returnErr error) {
	pool, err := commonsdb.NewDB(dsn)
	if err != nil {
		return fmt.Errorf("open Gavel database to sweep ownership rows: %w", err)
	}
	defer func() {
		if err := pool.Close(); err != nil {
			returnErr = errors.Join(returnErr, err)
		}
	}()
	for _, sweep := range ownershipSweeps {
		if _, err := pool.ExecContext(ctx, fmt.Sprintf(
			`DELETE FROM %[1]s AS o WHERE NOT EXISTS (SELECT 1 FROM %[3]s AS r WHERE r.id = o.%[2]s)`,
			schemas.gavelTable(sweep.Sidecar), sweep.Column, schemas.captainTable(sweep.Resource),
		)); err != nil {
			return fmt.Errorf("sweep orphaned %s rows: %w", sweep.Sidecar, err)
		}
	}
	return nil
}

// withMigrationAdvisoryLock holds one PostgreSQL session-level advisory lock
// on a dedicated sql.Conn for the entire callback. The connection never
// returns to the pool while the lock is held, and closing it is a final lock
// release safeguard if the explicit unlock fails.
func withMigrationAdvisoryLock(ctx context.Context, dsn string, callback func() error) (returnErr error) {
	pool, err := commonsdb.NewDB(dsn)
	if err != nil {
		return fmt.Errorf("open Gavel migration lock database: %w", err)
	}
	defer func() {
		if err := pool.Close(); err != nil {
			returnErr = errors.Join(returnErr, fmt.Errorf("close Gavel migration lock database: %w", err))
		}
	}()

	conn, err := pool.Conn(ctx)
	if err != nil {
		return fmt.Errorf("open Gavel migration lock connection: %w", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			returnErr = errors.Join(returnErr, fmt.Errorf("close Gavel migration lock connection: %w", err))
		}
	}()

	if _, err := conn.ExecContext(ctx, `SELECT pg_advisory_lock($1)`, migrationAdvisoryLockID); err != nil {
		return fmt.Errorf("acquire Gavel migration lock: %w", err)
	}
	defer func() {
		unlockCtx, cancel := context.WithTimeout(context.Background(), migrationUnlockTimeout)
		defer cancel()

		var unlocked bool
		if err := conn.QueryRowContext(unlockCtx,
			`SELECT pg_advisory_unlock($1)`, migrationAdvisoryLockID,
		).Scan(&unlocked); err != nil {
			returnErr = errors.Join(returnErr, fmt.Errorf("release Gavel migration lock: %w", err))
		} else if !unlocked {
			returnErr = errors.Join(returnErr, errors.New("release Gavel migration lock: lock was not held by the dedicated connection"))
		}
	}()

	return callback()
}

func disabledByEnvironment() (string, bool) {
	if value, ok := os.LookupEnv(EnvDisable); ok && strings.TrimSpace(value) != "" {
		return EnvDisable, strings.EqualFold(strings.TrimSpace(value), "off")
	}
	return LegacyEnvDisable, strings.EqualFold(strings.TrimSpace(os.Getenv(LegacyEnvDisable)), "off")
}

func resolveDSN() (string, string, error) {
	if dsn := strings.TrimSpace(databaseURL); dsn != "" {
		return dsn, "--" + databaseURLFlag, nil
	}
	if dsn := strings.TrimSpace(os.Getenv(EnvDSN)); dsn != "" {
		return dsn, EnvDSN, nil
	}
	if dsn := strings.TrimSpace(os.Getenv(LegacyEnvDSN)); dsn != "" {
		return dsn, LegacyEnvDSN, nil
	}

	cfg, err := service.LoadDBConfig()
	if err != nil {
		return "", "", fmt.Errorf("load db config: %w", err)
	}
	switch cfg.Mode {
	case "":
		return "", "", nil
	case service.DBModeDSN:
		if cfg.DSN == "" {
			return "", "", fmt.Errorf("db config: mode=dsn but DSN is empty")
		}
		return cfg.DSN, "db.json (dsn)", nil
	case service.DBModeEmbedded:
		return resolveEmbeddedDSN()
	default:
		return "", "", fmt.Errorf("unknown db mode %q (expected %q or %q)", cfg.Mode, service.DBModeDSN, service.DBModeEmbedded)
	}
}

func resolveEmbeddedDSN() (string, string, error) {
	if running, err := service.FindRunningEmbeddedPostgres(); err != nil {
		logger.V(1).Infof("probe running embedded postgres: %v", err)
	} else if running != nil {
		logger.Debugf("reusing embedded postgres (pid=%d, port=%d)", running.PID, running.Port)
		dsn := service.EmbeddedDSN(running.Port)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := commonsdb.EnsurePerformanceDiagnostics(ctx, dsn); err != nil {
			return "", "", fmt.Errorf("validate reused Gavel embedded PostgreSQL: %w", err)
		}
		return dsn, "db.json (embedded, reused)", nil
	}

	embeddedConfig, err := service.EmbeddedPostgresConfig()
	if err != nil {
		return "", "", err
	}
	dsn, stop, err := commonsdb.StartEmbedded(embeddedConfig)
	if err != nil {
		return "", "", fmt.Errorf("start embedded postgres: %w", err)
	}
	shutdown.AddHookWithPriority("embedded-postgres", shutdown.PriorityCritical, func() {
		if err := stop(); err != nil {
			logger.Warnf("stop embedded postgres: %v", err)
		}
	})
	return dsn, "db.json (embedded)", nil
}

// Disabled reports whether persistence is unavailable by configuration.
func (db *DB) Disabled() bool { return db == nil || db.disabled || db.gorm == nil }

// Gorm returns the application connection, or nil for a disabled database.
func (db *DB) Gorm() *gorm.DB {
	if db == nil {
		return nil
	}
	return db.gorm
}

// DSN returns the resolved connection string. Callers must redact it before display.
func (db *DB) DSN() string {
	if db == nil {
		return ""
	}
	return db.dsn
}

// DSNSource names the environment variable or config source selected by Open.
func (db *DB) DSNSource() string {
	if db == nil {
		return ""
	}
	return db.dsnSource
}

// DisableSource names the environment variable that disabled the database.
func (db *DB) DisableSource() string {
	if db == nil {
		return ""
	}
	return db.disableSource
}

// Close releases the underlying SQL pool.
func (db *DB) Close() error {
	if db.Disabled() {
		return nil
	}
	if db.shared {
		return nil
	}
	return db.closeUnderlying()
}

func (db *DB) closeUnderlying() error {
	if db == nil || db.gorm == nil {
		return nil
	}
	sqlDB, err := db.gorm.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
