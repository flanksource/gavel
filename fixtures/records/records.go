// Package records is a fixture's record store: a commons-db sqlite record
// store that every `kind: query` step streams its rows into (commons-db
// query.WithRowSink), using a derived or explicit kind, and that a later query step
// reads back as the read-only sqlite connection `records`.
//
// A fixture file's steps share one store. By default it is the run's own, at
// <work dir>/.gavel/records/<run>, where <run> is run-<start>-<fixture slug>;
// Prune keeps the newest KeepRuns of those. A named store (`records: <name>`,
// or `gavel fixtures --records <name>`) lives at .gavel/records/<name>, is
// never pruned, and keeps every run that wrote to it as streams of its own.
// A run resumed from another records into the per-run store the steps it
// reuses recorded into (Location.Resumed), its streams beside theirs.
package records

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/commons-db/models"
	"github.com/flanksource/commons-db/recordstore"
	"github.com/flanksource/commons-db/recordstore/recordresults"

	"github.com/flanksource/gavel/internal/safefs"
)

const (
	// Dir is where a work dir keeps its record stores, one directory each.
	Dir = ".gavel/records"
	// ConnectionName is the reserved connection a query step reads the
	// fixture's store through, and the namespace of its connection:// reference.
	ConnectionName = "records"
	// KeepRuns is how many per-run stores Prune keeps.
	KeepRuns = 20
	// runPrefix starts every per-run store's name, and no named store's.
	runPrefix = "run-"
	// ttl keeps a stream as long as the trace host keeps its rows: Prune, not
	// the ttl, bounds the per-run stores.
	ttl = 30 * 24 * time.Hour
)

var (
	storeNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`)
	kindPattern      = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,62}$`)
	nonKind          = regexp.MustCompile(`[^A-Za-z0-9_]`)
	nonSlug          = regexp.MustCompile(`[^a-z0-9]+`)
)

// Location is where a fixture's store lives and the run it records as.
type Location struct {
	// WorkDir is the run's work dir; the store is under its Dir.
	WorkDir string
	// Name names a named store; empty is the run's own store.
	Name string
	// Resumed names the per-run store of the run a resumed run reuses steps
	// of: it records there, beside them, instead of into a store of its own.
	Resumed string
	// Run is this run of this fixture file, run-<start>-<slug>: the store's
	// name when it has no other, and every stream's prefix.
	Run string
}

// StoreName is the store's directory and connection name.
func (l Location) StoreName() string {
	switch {
	case l.Name != "":
		return l.Name
	case l.Resumed != "":
		return l.Resumed
	}
	return l.Run
}

// Path is the store's directory.
func (l Location) Path() string { return filepath.Join(l.WorkDir, Dir, l.StoreName()) }

// ResumedStore is the per-run store under workDir that every ref was
// recorded into, "" when no ref was. A ref of a named store, or of another
// work dir's store, is left to Rows to refuse.
func ResumedStore(workDir string, refs []Ref) (string, error) {
	root, err := filepath.Abs(filepath.Join(workDir, Dir))
	if err != nil {
		return "", fmt.Errorf("record store: %w", err)
	}
	var stores []string
	for _, ref := range refs {
		store := filepath.Base(ref.Path)
		if filepath.Dir(ref.Path) == root && strings.HasPrefix(store, runPrefix) && !slices.Contains(stores, store) {
			stores = append(stores, store)
		}
	}
	switch len(stores) {
	case 0:
		return "", nil
	case 1:
		return stores[0], nil
	}
	slices.Sort(stores)
	return "", fmt.Errorf("record store: the reused steps recorded into %d per-run stores under %s (%s), and a resumed run records into one", len(stores), root, strings.Join(stores, ", "))
}

// Validate refuses a location no store can be opened at.
func (l Location) Validate() error {
	switch {
	case l.WorkDir == "":
		return errors.New("record store: the run has no work dir to keep it in")
	case recordstore.ValidateStream(l.Run+":k") != nil || !strings.HasPrefix(l.Run, runPrefix):
		return fmt.Errorf("record store: run %q must be %s<start>[-<fixture>] of A-Z a-z 0-9 . _ -", l.Run, runPrefix)
	case l.Resumed != "" && l.Name != "":
		return fmt.Errorf("record store: a run records into the named store %q or the resumed run's store %q, not both", l.Name, l.Resumed)
	case l.Resumed != "" && (!storeNamePattern.MatchString(l.Resumed) || !strings.HasPrefix(l.Resumed, runPrefix)):
		return fmt.Errorf("record store: resumed run's store %q must be a per-run store, %s<start>[-<fixture>] of A-Z a-z 0-9 . _ -", l.Resumed, runPrefix)
	case l.Name == "":
		return nil
	case !storeNamePattern.MatchString(l.Name):
		return fmt.Errorf("record store name %q must be 1-100 characters of A-Z a-z 0-9 . _ - starting with a letter or digit", l.Name)
	case strings.HasPrefix(l.Name, runPrefix):
		return fmt.Errorf("record store name %q starts with %q, which names the per-run stores Prune removes", l.Name, runPrefix)
	}
	return nil
}

// RunName is the run of fixtureFile in the run runID: runID, then the file's
// name lower-cased with every run of other characters a dash.
func RunName(runID, fixtureFile string) string {
	base := strings.ToLower(filepath.Base(fixtureFile))
	for _, suffix := range []string{".yaml", ".yml", ".json", ".md", ".fixture", ".fixtures"} {
		base = strings.TrimSuffix(base, suffix)
	}
	slug := strings.Trim(nonSlug.ReplaceAllString(base, "-"), "-")
	if fixtureFile == "" || slug == "" {
		return runID
	}
	return runID + "-" + slug
}

// KindFor is the kind a step's rows are recorded under: its id with every
// character a table name cannot hold an underscore (send-1 is send_1).
func KindFor(step string) (string, error) {
	kind := nonKind.ReplaceAllString(step, "_")
	if !kindPattern.MatchString(kind) {
		return "", fmt.Errorf("step %q records its rows as kind %q, which must start with a letter and be at most 63 letters, digits and _: give the step an id that is one", step, kind)
	}
	return kind, nil
}

// Store is one open record store.
type Store struct {
	location Location
	// path is the store's directory, absolute: its key among the shared ones.
	path    string
	results *recordresults.Results

	mu     sync.Mutex
	claims map[string]SinkOptions
}

// Open opens the store at location, creating it the first time; another
// process holding it is shared with through its elected owner, and another
// open of it in this process shares its results (see share).
func Open(location Location) (*Store, error) {
	if err := location.Validate(); err != nil {
		return nil, err
	}
	path, err := filepath.Abs(location.Path())
	if err != nil {
		return nil, fmt.Errorf("record store %s: %w", location.Path(), err)
	}
	results, err := share(path, location.StoreName())
	if err != nil {
		return nil, err
	}
	return &Store{location: location, path: path, results: results, claims: map[string]SinkOptions{}}, nil
}

// Served is a store opened to serve the kinds its steps recorded, for as long
// as Close is not called.
type Served struct {
	// Registry serves every recorded kind as records/<kind>, and resolves the
	// store's read-only connection.
	Registry *recordresults.Registry
	path     string
}

// Close releases the served store.
func (s *Served) Close() error { return unshare(s.path) }

// OpenServed opens the store at path — a Ref's path, an absolute
// <work dir>/Dir/<store> — to serve what its steps recorded, sharing the
// results of every other open of it in this process: the run recording into
// it stays its writer. A store that is not there is os.ErrNotExist: serving
// never creates one.
func OpenServed(path string) (*Served, error) {
	store := filepath.Base(path)
	switch {
	case !filepath.IsAbs(path):
		return nil, fmt.Errorf("record store %s: serving needs an absolute path", path)
	case filepath.Base(filepath.Dir(path)) != filepath.Base(Dir) || filepath.Base(filepath.Dir(filepath.Dir(path))) != filepath.Dir(Dir):
		return nil, fmt.Errorf("record store %s is not a store directory under %s", path, Dir)
	case !storeNamePattern.MatchString(store):
		return nil, fmt.Errorf("record store name %q must be 1-100 characters of A-Z a-z 0-9 . _ - starting with a letter or digit", store)
	}
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("record store %s: %w", path, err)
	}
	results, err := share(path, store)
	if err != nil {
		return nil, err
	}
	return &Served{Registry: results.Registry, path: path}, nil
}

// shared is the open results of each store directory in this process. Two
// opens of one directory must share them: commons-db shares the sqlite file of
// a path within a process, resolving kinds through the schemas of whichever
// open came first, so a second Results would record kinds the file never
// learns of.
var (
	sharedMu sync.Mutex
	shared   = map[string]*sharedResults{}
)

type sharedResults struct {
	results *recordresults.Results
	refs    int
}

// share is the results of the store at path, an absolute path, opened on
// first use with every kind its steps recorded before served (RecordedKinds).
func share(path, name string) (*recordresults.Results, error) {
	if !filepath.IsAbs(path) {
		return nil, fmt.Errorf("record store %s: share needs an absolute path", path)
	}
	sharedMu.Lock()
	defer sharedMu.Unlock()
	if entry, ok := shared[path]; ok {
		entry.refs++
		return entry.results, nil
	}
	register := func(*recordresults.Registry) error { return nil }
	if eventStorePattern.MatchString(name) {
		register = registerEventKinds
	}
	results, err := recordresults.Open(recordresults.OpenOptions{
		Prefix: ConnectionName, ConnectionName: name, Build: "gavel", RecordedKinds: true,
		Settings: recordstore.Settings{Backend: recordstore.BackendSQLite, Dir: path, TTL: ttl},
		Register: register,
	})
	if err != nil {
		return nil, fmt.Errorf("open record store %s: %w", path, err)
	}
	shared[path] = &sharedResults{results: results, refs: 1}
	return results, nil
}

// unshare drops one reference to the results of path, closing them with the
// last.
func unshare(path string) error {
	sharedMu.Lock()
	defer sharedMu.Unlock()
	entry, ok := shared[path]
	if !ok {
		return fmt.Errorf("record store %s is not open", path)
	}
	if entry.refs--; entry.refs > 0 {
		return nil
	}
	delete(shared, path)
	return entry.results.Close()
}

// Location is where the store was opened.
func (s *Store) Location() Location { return s.location }

// Path is the store's directory, absolute.
func (s *Store) Path() string { return s.path }

// Rows is the lazy `.rows` of what step recorded into this store as ref.
func (s *Store) Rows(step string, ref Ref) (*Rows, error) {
	if ref.Path != s.path {
		return nil, fmt.Errorf("step %q recorded its rows into the record store %s, not %s, which this run records into: resume into that store (a named store, `records: <name>` or --records <name>) to read them",
			step, ref.Path, s.path)
	}
	return NewRows(step, ref, s.results.Backend), nil
}

// Stream prefixes a recording key with the run identity.
func (s *Store) Stream(key string) string { return s.location.Run + ":" + key }

type SinkOptions struct {
	Step    string
	Kind    string
	Shared  bool
	Attempt int
}

// Sink opens a destination that replaces only this execution's stream.
func (s *Store) Sink(opts SinkOptions) (*recordresults.RecordSink, error) {
	key := opts.Kind
	if opts.Shared || opts.Attempt > 0 {
		execution := opts.Step
		if opts.Attempt > 0 {
			execution = fmt.Sprintf("%s/attempt/%d", execution, opts.Attempt)
		}
		digest := sha256.Sum256([]byte(opts.Kind + ":" + execution))
		key = fmt.Sprintf("query:%x", digest[:12])
	}
	sink, err := s.results.RecordSink(opts.Kind, s.Stream(key))
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	table := strings.ToLower(opts.Kind)
	claim := opts
	claim.Attempt = 0
	if claimed, ok := s.claims[table]; ok && claimed != claim &&
		(claimed.Kind != claim.Kind || !claimed.Shared || !claim.Shared) {
		return nil, fmt.Errorf("steps %q and %q both record their rows as kind %q: use distinct kinds or explicitly share the same kind", claimed.Step, claim.Step, claim.Kind)
	}
	s.claims[table] = claim
	return sink, nil
}

// Reference is the store's connection:// reference.
func (s *Store) Reference() string {
	return "connection://" + ConnectionName + "/" + s.location.StoreName()
}

// Connection is the store's read-only sqlite connection.
func (s *Store) Connection(ctx dbcontext.Context) (*models.Connection, error) {
	connection, err := s.results.Registry.ResolveConnection(ctx, s.Reference())
	if err == nil && connection == nil {
		err = fmt.Errorf("record store %s does not answer its own reference %s", s.location.Path(), s.Reference())
	}
	return connection, err
}

// Close releases the store.
func (s *Store) Close() error { return unshare(s.path) }

// Prune removes every per-run store under workDir's Dir but the newest keep,
// newest by name (a run's name starts with its start time). Named stores are
// never removed.
func Prune(workDir string, keep int) error {
	if keep < 1 {
		return fmt.Errorf("prune record stores: keep must be at least 1, got %d", keep)
	}
	root := filepath.Join(workDir, Dir)
	entries, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("prune record stores: %w", err)
	}
	var runs []string
	for _, entry := range entries {
		if entry.IsDir() && strings.HasPrefix(entry.Name(), runPrefix) {
			runs = append(runs, entry.Name())
		}
	}
	if len(runs) <= keep {
		return nil
	}
	slices.Sort(runs)
	var errs []error
	for _, run := range runs[:len(runs)-keep] {
		errs = append(errs, safefs.SafeRemove(filepath.Join(root, run), safefs.RemoveContext{AllowedRoot: root}))
	}
	return errors.Join(errs...)
}
