package fixtures

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/flanksource/clicky/shutdown"
	"github.com/flanksource/commons-db/connection"
	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/commons-db/models"
	"github.com/flanksource/commons-db/shell"
	"github.com/flanksource/commons-db/types"
	flanksourceContext "github.com/flanksource/commons/context"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/connectionuse/prepare"
	"github.com/flanksource/gavel/sdk/status"
	ghodss "github.com/ghodss/yaml"
	"gorm.io/gorm"
)

// SetupSpec is the fixture-frontmatter carrier for commons-db's shell.Setup: the
// dotenv files, env vars, cloud/k8s connections and git checkout a markdown file
// declares before any of its tests run.
//
// It exists only to route decoding through ghodss/yaml (YAML → JSON →
// encoding/json). Fixture frontmatter is parsed by goccy, but the connection
// types underneath Setup are tagged for JSON only — connection.KubernetesConnection
// spells its field `json:"connection"` with no yaml tag, and the embedded
// credentials are `json:",inline"`. Handed to goccy those bind by lowercased field
// name and nest rather than inline, so `connections:` would silently mis-decode.
// goccy honours the BytesUnmarshaler/BytesMarshaler interfaces, which is the seam
// this uses to hand the raw bytes to a decoder that reads json tags.
//
// A setup that reads `{{.params.…}}` or holds a `{$cel: …}` value is also kept
// as authored (raw): it is rendered once the params form answered. Under
// `connections:`, a string names that connection kind's reference
// (`kubernetes: connection://acme`), and a null leaves it unconfigured. A
// connection's `runsOn: remote` leaves it for a remote step's target to
// prepare: the host's setup goes without it.
type SetupSpec struct {
	shell.Setup `json:",inline" yaml:",inline"`
	raw         json.RawMessage
	// connectionRunsOn is the runsOn the connections declare, by kind.
	connectionRunsOn map[string]string
	// uses is `connections:` as a list: the connections every process of the
	// file is given, as a step's own list gives its processes.
	uses *ConnectionUses
}

// UnmarshalYAML implements goccy's BytesUnmarshaler.
func (s *SetupSpec) UnmarshalYAML(data []byte) error {
	encoded, err := ghodss.YAMLToJSON(data)
	if err != nil {
		return fmt.Errorf("setup: %w", err)
	}
	return s.UnmarshalJSON(encoded)
}

// UnmarshalJSON strictly decodes the setup, keeping it as authored when its
// values come from the params form.
func (s *SetupSpec) UnmarshalJSON(data []byte) error {
	tree, err := decodeOrderedJSON(data)
	if err != nil {
		return fmt.Errorf("setup: %w", err)
	}
	tree, s.uses, err = takeConnectionUses(expandConnectionShorthand(tree))
	if err != nil {
		return fmt.Errorf("setup: %w", err)
	}
	encoded, err := encodeOrderedJSON(tree)
	if err != nil {
		return fmt.Errorf("setup: %w", err)
	}
	shape := tree
	if isDeferredSetup(tree, encoded) {
		s.raw = encoded
		shape = withoutDeferredValues(tree)
	}
	if s.Setup, s.connectionRunsOn, err = decodeSetup(shape); err != nil {
		return fmt.Errorf("setup: %w", err)
	}
	return nil
}

// MarshalJSON is the setup as authored when it is rendered from the params
// form, so a worker it is handed to renders the same setup; otherwise the
// setup with its connections' runsOn.
func (s SetupSpec) MarshalJSON() ([]byte, error) {
	encoded := []byte(s.raw)
	if s.raw == nil {
		var err error
		if encoded, err = json.Marshal(s.Setup); err != nil {
			return nil, err
		}
		if encoded, err = withConnectionRunsOn(encoded, s.connectionRunsOn); err != nil {
			return nil, err
		}
	}
	if s.uses == nil {
		return encoded, nil
	}
	var setup map[string]any
	if err := json.Unmarshal(encoded, &setup); err != nil {
		return nil, fmt.Errorf("setup: %w", err)
	}
	setup["connections"] = s.uses
	return json.Marshal(setup)
}

// MarshalYAML implements goccy's BytesMarshaler.
func (s SetupSpec) MarshalYAML() ([]byte, error) {
	encoded, err := s.MarshalJSON()
	if err != nil {
		return nil, err
	}
	return ghodss.JSONToYAML(encoded)
}

// declares reports whether the authored setup sets any of keys at its top level.
func (s *SetupSpec) declares(keys ...string) (bool, error) {
	if s.raw == nil {
		return false, nil
	}
	tree, err := decodeOrderedJSON(s.raw)
	if err != nil {
		return false, err
	}
	root, _ := tree.(orderedObject)
	for _, member := range root {
		if member.Value != nil && slices.Contains(keys, member.Key) {
			return true, nil
		}
	}
	return false, nil
}

// applyWorktreeDefaults fills in the worktree defaults a fixture didn't spell out
// and returns any downgrade warnings the caller should log. It is the single place
// the JSON-schema `default:` values, the docs and the runtime agree.
//
// Order matters: `base` defaults to HEAD first, because whether `uncommitted`
// defaults to clone is derived from it — uncommitted work is a diff against *your*
// HEAD, so replaying it onto a worktree branched elsewhere applies to the wrong
// context.
func applyWorktreeDefaults(setup *shell.Setup) []string {
	if setup == nil || setup.Checkout == nil {
		return nil
	}
	return setup.Checkout.Worktree.ApplyDefaults()
}

// PreparedSetup is what one markdown file's `setup:` block produced: the
// directory its tests run in, the environment they inherit, and how to undo it.
//
// One per file, not one per test. Every test in a file shares this tree and they
// run concurrently in the same task group, so a worktree isolates the file from
// the rest of the repo — it does not isolate the file's tests from each other.
type PreparedSetup struct {
	File  string            // markdown file that declared it
	Cwd   string            // where the prepared tree landed
	Env   map[string]string // prepared environment, split on the first '='
	Extra map[string]any    // commit, worktree, path, dirtyFiles

	// remoteConnections are the setup's runsOn: remote connections, rendered
	// when the setup reads params: a remote step's target prepares them.
	remoteConnections connection.ExecConnections
	// hostAzure reports whether the host prepared an Azure connection.
	hostAzure bool
	// pathVars are the variables of Env that name a private file of a
	// connection, which a remote step gets a copy of.
	pathVars []string
	// given is what the setup's connections list was given, whose variables
	// are also in Env.
	given *prepare.Prepared
	// fileEnv are the references of the file's `env:` that Env holds the values of.
	fileEnv map[string]any
	// secrets are the credentials in Env, given's aside.
	secrets []string

	cleanup func() error
	once    sync.Once
}

// Dir returns where a command belonging to this setup should run, falling back
// to fallback when no setup relocated the run. Nil-safe.
func (p *PreparedSetup) Dir(fallback string) string {
	if p == nil || p.Cwd == "" {
		return fallback
	}
	return p.Cwd
}

// Environ returns the environment for a command belonging to this setup, or nil
// to inherit unchanged. It layers the prepared variables over os.Environ()
// rather than replacing it: os/exec and clicky/exec both start from the process
// environment, so a setup is additive and overriding, never hermetic.
func (p *PreparedSetup) Environ() []string {
	if p == nil || len(p.Env) == 0 {
		return nil
	}
	env := os.Environ()
	for k, v := range p.Env {
		env = append(env, k+"="+v)
	}
	return env
}

// Cleanup tears the setup down exactly once, however it is reached — the
// runner's defer on the happy path, the shutdown hook when the process is
// interrupted, and whichever loses the race does nothing.
func (p *PreparedSetup) Cleanup() error {
	if p == nil {
		return nil
	}
	var err error
	p.once.Do(func() {
		if p.cleanup != nil {
			err = p.cleanup()
		}
	})
	return err
}

// SetupDBProvider supplies the database that `connection://…` references in a
// fixture's `setup:` resolve against. Left nil — the default, and what every
// test binary gets — those references fail loud instead of silently resolving to
// nothing. It is a hook so this package never imports internal/database.
var SetupDBProvider func(context.Context) *gorm.DB

// prepareSetup resolves one file's setup against the directory its markdown
// lives in and hands it to commons-db, keeping its runsOn: remote connections
// aside for a remote step's target. A non-nil catalog resolves the setup's
// connection references (a params-reading setup, see StepConnectionCatalog);
// nil resolves them against the process database (setupContext).
func prepareSetup(ctx flanksourceContext.Context, mdPath, sourceDir string, spec *SetupSpec, catalog *dbcontext.Context) (*PreparedSetup, error) {
	resolved, err := spec.Resolve(sourceDir)
	if err != nil {
		return nil, fmt.Errorf("%s: setup: resolve: %w", mdPath, err)
	}

	// Never leave Cwd blank. commons-db's defaultCommandDir invents a scratch
	// <baseDir>/tmp/<uuid> when it is, so a setup that declares nothing but
	// `dotenv:` would silently relocate the file's tests into an empty directory.
	if resolved.Cwd == "" {
		resolved.Cwd = sourceDir
	}
	// A runsOn: remote connection is the target's to prepare, never the host's.
	var remote connection.ExecConnections
	resolved.Connections, remote = splitConnections(resolved.Connections, spec.connectionRunsOn)
	if spec.BaseDir == "" {
		base, err := setupBaseDir(mdPath)
		if err != nil {
			return nil, fmt.Errorf("%s: setup: baseDir: %w", mdPath, err)
		}
		resolved.BaseDir = base
	}
	for _, warning := range applyWorktreeDefaults(&resolved) {
		logger.Warnf("%s: setup: %s", mdPath, warning)
	}

	dbCtx, err := setupContext(ctx, sourceDir, &resolved, catalog)
	if err != nil {
		return nil, fmt.Errorf("%s: setup: %w", mdPath, err)
	}
	prepared, err := finishSetup(mdPath, &resolved, dbCtx)
	if err != nil {
		return nil, err
	}
	prepared.remoteConnections, prepared.hostAzure = remote, resolved.Connections.Azure != nil
	return prepared, nil
}

// setupContext is the context a setup's connection references resolve in:
// catalog when given, else the process database. Without a database they
// resolve through the step connection catalog of sourceDir (its .connections
// files), as a remote step's target, which has none, resolves its runsOn:
// remote connections.
func setupContext(ctx flanksourceContext.Context, sourceDir string, resolved *shell.Setup, catalog *dbcontext.Context) (dbcontext.Context, error) {
	if catalog != nil {
		return *catalog, nil
	}
	dbCtx := dbcontext.NewContext(ctx)
	if resolved.Checkout == nil && reflect.DeepEqual(resolved.Connections, connection.ExecConnections{}) {
		// Variables read with valueFrom name no stored connection.
		return dbCtx, nil
	}
	var db *gorm.DB
	if SetupDBProvider != nil {
		if db = SetupDBProvider(ctx); db != nil {
			dbCtx = dbCtx.WithDB(db, nil)
		}
	}
	if db == nil && setupReferencesConnection(resolved) {
		if StepConnectionCatalog == nil {
			return dbcontext.Context{}, errors.New("resolving a connection:// reference needs a database or the step connection catalog (import fixtures/kinds/dbconn), but neither is configured")
		}
		files, err := StepConnectionCatalog(ctx, CatalogRequest{WorkDir: sourceDir})
		if err != nil {
			return dbcontext.Context{}, fmt.Errorf("open the connection catalog of %s: %w", sourceDir, err)
		}
		return explainUnresolved(files, sourceDir), nil
	}
	if SetupConnectionResolver != nil {
		dbCtx = dbCtx.WithConnectionResolver(SetupConnectionResolver)
	}
	return dbCtx, nil
}

// explainUnresolved is catalog failing a reference it does not define with
// the reference named and the two ways to provide it.
func explainUnresolved(catalog dbcontext.Context, sourceDir string) dbcontext.Context {
	next := catalog.ConnectionResolver()
	return catalog.WithConnectionResolver(func(ctx dbcontext.Context, reference string) (*models.Connection, error) {
		found, err := next(ctx, reference)
		if err == nil && found != nil {
			return found, nil
		}
		if err == nil {
			err = errors.New("not found")
		}
		return nil, fmt.Errorf("connection %q: %w: no database is configured and no .connections catalog under %s defines it; ship a .connections catalog file defining it in the tree synced to the target, or declare the setup connection runsOn: local so the host resolves it", reference, err, sourceDir)
	})
}

// finishSetup prepares a resolved setup in dbCtx and registers its teardown.
func finishSetup(mdPath string, resolved *shell.Setup, dbCtx dbcontext.Context) (*PreparedSetup, error) {
	result, err := shell.Prepare(dbCtx, resolved)
	if err != nil {
		return nil, fmt.Errorf("%s: setup: prepare: %w", mdPath, err)
	}

	prepared := &PreparedSetup{
		File:    mdPath,
		Cwd:     result.Cwd,
		Env:     splitEnv(result.Env),
		Extra:   result.Extra,
		cleanup: result.Cleanup,
	}
	prepared.secrets = setupSecrets(prepared.Env, resolved.EnvVars)
	// A worktree outlives a SIGINT unless something removes it, and the runner's
	// defer never runs on one. PriorityWorkers matches the git clone manager's
	// hook, so both tear down before the database closes.
	shutdown.AddHookWithPriority("fixture setup "+mdPath, shutdown.PriorityWorkers, func() {
		if err := prepared.Cleanup(); err != nil {
			logger.Warnf("%s: setup cleanup failed: %v", mdPath, err)
		}
	})
	return prepared, nil
}

// credentialNames end the name of a variable that holds a credential.
var credentialNames = []string{"PASSWORD", "TOKEN", "SECRET", "SECRET_ACCESS_KEY", "API_KEY", "PRIVATE_KEY"}

// setupSecrets are the credentials of a prepared environment: what envVars read
// from elsewhere, and what a connection or a dotenv file set under the name of
// one. A value written in the fixture itself is no secret.
func setupSecrets(env map[string]string, declared []types.EnvVar) []string {
	var secrets []string
	written := map[string]bool{}
	for _, variable := range declared {
		if variable.ValueFrom == nil || variable.ValueFrom.ConfigMapKeyRef != nil {
			written[variable.Name] = true
		} else {
			written[variable.Name], secrets = true, append(secrets, env[variable.Name])
		}
	}
	for name, value := range env {
		if !written[name] && slices.ContainsFunc(credentialNames, func(suffix string) bool { return strings.HasSuffix(strings.ToUpper(name), suffix) }) {
			secrets = append(secrets, value)
		}
	}
	return secrets
}

// addSecrets has scope keep the setup's credentials out of its reports.
func (p *PreparedSetup) addSecrets(scope *StepScope) {
	if p == nil {
		return
	}
	scope.AddSecrets(p.secrets...)
	if p.given != nil {
		scope.AddSecrets(p.given.Sensitive...)
	}
}

// setupBaseDir is where a file's clones and worktrees land when it didn't say.
// commons-db would otherwise default to `<sourceDir>/.shell`, which writes into
// whatever repository the markdown happens to live in. Keying the cache
// directory on the markdown path keeps concurrent files off each other's
// worktrees while staying stable across runs of the same file.
func setupBaseDir(mdPath string) (string, error) {
	cache, err := status.CacheDir()
	if err != nil {
		return "", err
	}
	abs, err := filepath.Abs(mdPath)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(abs))
	return filepath.Join(cache, "fixtures", hex.EncodeToString(sum[:8])), nil
}

// setupReferencesConnection reports whether the setup names a stored connection
// anywhere — under `connections:`, or as a checkout's credentials. Without this
// the failure surfaces from deep inside commons-db as a bare "db is not
// configured" with nothing to tie it back to a fixture.
//
// It recognises the `connection://` form only; a reference spelled as a bare
// UUID falls through to commons-db's own error.
func setupReferencesConnection(setup *shell.Setup) bool {
	raw, err := json.Marshal(setup)
	if err != nil {
		return false
	}
	return bytes.Contains(raw, []byte("connection://"))
}

// splitEnv turns commons-db's `KEY=value` slice into a map. Later entries win,
// matching how a process resolves duplicate keys in its environment.
func splitEnv(env []string) map[string]string {
	if len(env) == 0 {
		return nil
	}
	out := make(map[string]string, len(env))
	for _, kv := range env {
		if key, value, found := strings.Cut(kv, "="); found {
			out[key] = value
		}
	}
	return out
}

// fixtureEnv is the per-file runtime environment a fixture executes in: the
// file it came from, its prepared `setup:` and the step scope its steps share.
type fixtureEnv struct {
	file  string
	setup *PreparedSetup
	scope *StepScope
}

// envForNode returns the per-file runtime environment a node executes in.
func (r *Runner) envForNode(node *FixtureNode) fixtureEnv {
	file := nodeFile(node)
	return fixtureEnv{file: file, setup: r.setups.get(file)}
}
