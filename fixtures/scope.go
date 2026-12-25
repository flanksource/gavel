package fixtures

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/gavel/fixtures/records"
	"github.com/flanksource/gavel/internal/safefs"
	"github.com/flanksource/gavel/traces"

	"github.com/flanksource/gomplate/v4"
)

// StepScope is the state one fixture run shares across its steps: the
// fixture-scoped environment, every completed step's outputs, the teardown
// stack and the running background steps. One is created per fixture file
// (Runner) or per RunNodes call, and torn down when it ends.
type StepScope struct {
	Env *Env

	ctx     context.Context
	cancel  context.CancelFunc
	mu      sync.Mutex
	outputs map[string]map[string]any
	// reported is what a report carries of the outputs of each step whose
	// report narrows them (OutputReporter).
	reported   map[string]map[string]any
	cleanups   []namedCleanup
	background []namedBackground
	tmpDir     string
	failed     string
	// cancelled is why the scope's document was cancelled (a failed sibling in
	// a failFast group); empty while it was not.
	cancelled string
	// skipped is why the scope's document was skipped as a whole.
	skipped string
	// masks are the values `::add-mask::` hid for the rest of the scope.
	masks maskSet
	// needs is the `needs` root: each needed document's result and outputs.
	needs   map[string]any
	resumed bool
	closed  bool

	// recordsMu guards the record store fields: the store is opened, at most
	// once, by the first step that records rows or reads them.
	recordsMu sync.Mutex
	// recordsFile is the fixture file the scope runs, which names its run's
	// store; recordsRun the run id, taken from the first step that asks.
	recordsFile string
	recordsRun  string
	records     *records.Store
}

// recordsRunID is the scope's run id: the runner's (given), else one minted
// when the first step asks, so every step of the file records as one run.
func (s *StepScope) recordsRunID(given string) string {
	s.recordsMu.Lock()
	defer s.recordsMu.Unlock()
	if s.recordsRun == "" {
		s.recordsRun = given
		if given == "" {
			s.recordsRun = traces.RunID(time.Now())
		}
	}
	return s.recordsRun
}

// Records is the scope's record store at location, opened on first use and
// closed at teardown. Every step of a scope shares the one store, so a step
// asking for another location is an error.
func (s *StepScope) Records(location records.Location) (*records.Store, error) {
	s.recordsMu.Lock()
	defer s.recordsMu.Unlock()
	if s.records != nil {
		if opened := s.records.Location(); opened != location {
			return nil, fmt.Errorf("fixture scope's record store is %s, but a step asked for %s", opened.Path(), location.Path())
		}
		return s.records, nil
	}
	s.mu.Lock()
	closed := s.closed
	s.mu.Unlock()
	if closed {
		return nil, fmt.Errorf("fixture scope is closed")
	}
	store, err := records.Open(location)
	if err != nil {
		return nil, err
	}
	if err := s.AddCleanup("records", func(context.Context) error { return store.Close() }); err != nil {
		return nil, err
	}
	s.records = store
	return store, nil
}

// beforeResume reports whether step id comes before from in a run resumed at
// from: true for every step until from itself is reached, in file order, but
// for the params step, which every run resolves.
func (s *StepScope) beforeResume(id, from string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if id == from {
		s.resumed = true
	}
	return !s.resumed && id != ParamsStepID
}

// MarkFailed records the first typed step that failed; later steps are skipped.
func (s *StepScope) MarkFailed(step string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failed == "" {
		s.failed = step
	}
}

// FailedStep is the first typed step that failed, empty while all passed.
func (s *StepScope) FailedStep() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.failed
}

// MarkCancelled cancels the scope's document for reason: the steps not yet
// started are skipped, but for status-aware ones (always(), cancelled()).
func (s *StepScope) MarkCancelled(reason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cancelled == "" {
		s.cancelled = reason
	}
}

// skipDocument skips every step of the scope's document not yet started,
// status-aware ones included: its needs failed or its if: was false.
func (s *StepScope) skipDocument(reason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.skipped == "" {
		s.skipped = reason
	}
}

func (s *StepScope) documentSkipped() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.skipped != ""
}

// skipReason is why a step is skipped before it runs, empty when it runs: its
// document was skipped; or, unless the step is status-aware, the document was
// cancelled or a step before it failed.
func (s *StepScope) skipReason(statusAware bool) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.skipped != "":
		return s.skipped
	case statusAware:
		return ""
	case s.cancelled != "":
		return "cancelled: " + s.cancelled
	case s.failed != "":
		return "step " + s.failed + " failed"
	}
	return ""
}

// RunStatus is what the scope's status functions read.
func (s *StepScope) RunStatus() RunStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	return RunStatus{Failed: s.failed != "", Cancelled: s.cancelled != ""}
}

// SetNeeds binds the `needs` root: needed document id → {result, outputs}.
func (s *StepScope) SetNeeds(needs map[string]any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.needs = needs
}

// Needs is a snapshot of the `needs` root; nil for a document that needs none.
func (s *StepScope) Needs() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.needs)
}

type namedCleanup struct {
	step string
	fn   func(context.Context) error
}

type namedBackground struct {
	step   string
	handle BackgroundHandle
}

// NewStepScope seeds the Env from base (typically os.Environ plus the file's
// setup/env).
func NewStepScope(base []string) *StepScope {
	ctx, cancel := context.WithCancel(context.Background())
	return &StepScope{Env: NewEnv(base), outputs: map[string]map[string]any{}, reported: map[string]map[string]any{}, ctx: ctx, cancel: cancel}
}

// Context lives until Teardown: bind processes that outlive the step that
// started them (a service, a background watcher) to it, not to the step's ctx.
func (s *StepScope) Context() context.Context { return s.ctx }

// TempDir is the fixture-scoped scratch directory (`{{.tmp}}`), created on
// first use and removed at teardown after every other cleanup.
func (s *StepScope) TempDir() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return "", fmt.Errorf("fixture scope is closed")
	}
	if s.tmpDir != "" {
		return s.tmpDir, nil
	}
	dir, err := os.MkdirTemp("", "gavel-fixture-")
	if err != nil {
		return "", fmt.Errorf("create fixture temp dir: %w", err)
	}
	s.tmpDir = dir
	s.cleanups = append([]namedCleanup{{step: "tmp", fn: func(context.Context) error {
		return safefs.SafeRemove(dir, safefs.RemoveContext{AllowedRoot: os.TempDir()})
	}}}, s.cleanups...)
	return dir, nil
}

// SetOutputs records a completed step's outputs under steps.<id>, and what of
// them its report carries (OutputReporter); a nil reported is outputs itself.
func (s *StepScope) SetOutputs(id string, outputs, reported map[string]any) error {
	if id == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.outputs[id]; exists {
		return fmt.Errorf("duplicate step id %q", id)
	}
	s.outputs[id] = outputs
	if reported != nil {
		s.reported[id] = reported
	}
	return nil
}

// reportedVars is vars, CEL variables a step's expression saw, as a report
// may carry them: every step root, every steps.<id> and the step's own outputs
// (own, reported as ownReported) narrowed to what its report carries.
func (s *StepScope) reportedVars(vars, own, ownReported map[string]any) map[string]any {
	reported := maps.Clone(vars)
	for key := range own {
		if _, kept := ownReported[key]; !kept {
			delete(reported, key)
		}
	}
	if _, ok := reported["outputs"]; ok {
		reported["outputs"] = ownReported
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if steps, ok := reported["steps"].(map[string]any); ok {
		steps = maps.Clone(steps)
		for id, narrowed := range s.reported {
			if _, present := steps[id]; present {
				steps[id] = narrowed
			}
		}
		reported["steps"] = steps
	}
	for id, narrowed := range s.reported {
		if _, root := reported[id]; root && IsRootID(id) {
			reported[id] = narrowed
		}
	}
	return reported
}

// StepOutputs is a snapshot of steps.<id>.* for templates and CEL.
func (s *StepScope) StepOutputs() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make(map[string]any, len(s.outputs))
	for id, outputs := range s.outputs {
		out[id] = outputs
	}
	return out
}

// AddCleanup registers fn to run at teardown, after every later one.
func (s *StepScope) AddCleanup(step string, fn func(context.Context) error) error {
	s.mu.Lock()
	if !s.closed {
		s.cleanups = append(s.cleanups, namedCleanup{step: step, fn: fn})
		s.mu.Unlock()
		return nil
	}
	s.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return fn(ctx)
}

// AddBackground registers a running background step, or stops it immediately
// if teardown has already begun.
func (s *StepScope) AddBackground(step string, handle BackgroundHandle) *FixtureResult {
	s.mu.Lock()
	if !s.closed {
		s.background = append(s.background, namedBackground{step: step, handle: handle})
		s.mu.Unlock()
		return nil
	}
	s.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	result := handle.Stop(ctx)
	return &result
}

// Teardown stops background steps (newest first) and returns their verdicts,
// then runs cleanups in reverse registration order. Every cleanup runs even
// when an earlier one fails; their errors are joined.
func (s *StepScope) Teardown(ctx context.Context) ([]FixtureResult, error) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil, nil
	}
	s.closed = true
	background, cleanups := s.background, s.cleanups
	s.background, s.cleanups = nil, nil
	s.mu.Unlock()

	results := make([]FixtureResult, 0, len(background))
	for i := len(background) - 1; i >= 0; i-- {
		verdict := background[i].handle.Stop(ctx)
		if verdict.Name == "" {
			verdict.Name = background[i].step
		}
		if verdict.Metadata == nil {
			verdict.Metadata = map[string]interface{}{}
		}
		verdict.Metadata["background"] = true
		results = append(results, verdict)
	}
	var errs []error
	for i := len(cleanups) - 1; i >= 0; i-- {
		if err := cleanups[i].fn(ctx); err != nil {
			errs = append(errs, fmt.Errorf("teardown %s: %w", cleanups[i].step, err))
		}
	}
	s.cancel()
	return results, errors.Join(errs...)
}

// Render runs a gomplate template over vars and nothing else: every `$` is
// left alone, because shell-bound text gets the fixture Env as its process
// environment and the shell expands $X, $?, $1 and loop variables itself.
func (s *StepScope) Render(text string, vars map[string]any) (string, error) {
	return renderGoTemplate(text, vars)
}

// Expand renders text like Render, then expands `$NAME` / `${NAME}` (NAME an
// identifier) from the Env — for strings no shell will see: URLs, refs,
// paths, command arguments. An unset NAME is an error rather than an empty
// string, since a URL built from a missing export would otherwise fail far
// from its cause. `$?`, `$1`, `$$` and a lone `$` are left untouched.
func (s *StepScope) Expand(text string, vars map[string]any) (string, error) {
	rendered, err := renderGoTemplate(text, vars)
	if err != nil {
		return "", err
	}
	expanded, missing := expandIdentifiers(rendered, s.Env.Get)
	if len(missing) > 0 {
		return "", fmt.Errorf("unset environment variable(s) %s in %q", strings.Join(missing, ", "), text)
	}
	return expanded, nil
}

// expandIdentifiers replaces `$NAME` and `${NAME}` where NAME matches
// [A-Za-z_][A-Za-z0-9_]*, returning the names lookup did not find. `$$`
// passes through as two characters.
func expandIdentifiers(text string, lookup func(string) (string, bool)) (string, []string) {
	var out strings.Builder
	var missing []string
	for i := 0; i < len(text); i++ {
		if text[i] != '$' || i+1 >= len(text) {
			out.WriteByte(text[i])
			continue
		}
		name, width := shellIdentifier(text[i+1:])
		if name == "" {
			out.WriteByte('$')
			if text[i+1] == '$' {
				out.WriteByte('$')
				i++
			}
			continue
		}
		if value, ok := lookup(name); ok {
			out.WriteString(value)
		} else {
			missing = append(missing, name)
		}
		i += width
	}
	return out.String(), missing
}

// shellIdentifier reads `NAME` or `{NAME}` at the start of s, returning the
// name and how many bytes it spans; empty when s starts with neither.
func shellIdentifier(s string) (string, int) {
	if strings.HasPrefix(s, "{") {
		end := strings.IndexByte(s, '}')
		if end > 1 && isIdentifier(s[1:end]) {
			return s[1:end], end + 1
		}
		return "", 0
	}
	n := 0
	for n < len(s) && (s[n] == '_' || isASCIILetter(s[n]) || (n > 0 && s[n] >= '0' && s[n] <= '9')) {
		n++
	}
	return s[:n], n
}

func isIdentifier(s string) bool {
	name, width := shellIdentifier(s)
	return name != "" && width == len(s)
}

func isASCIILetter(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }

// missingValue is what text/template prints for a key absent from a map.
const missingValue = "<no value>"

// renderGoTemplate runs text as a gomplate Go template over vars. A reference
// to a key the variables do not hold is an error: text/template renders it as
// "<no value>", which would otherwise reach a command line or a URL silently.
func renderGoTemplate(text string, vars map[string]any) (string, error) {
	protected, restore := protectWrappedExpressions(text)
	if !strings.Contains(protected, "{{") {
		return text, nil
	}
	rendered, err := renderProtectedTemplate(protected, vars)
	if err != nil {
		return "", err
	}
	return restore(rendered), nil
}

func renderProtectedTemplate(text string, vars map[string]any) (string, error) {
	vars, rows := templateRows(vars)
	done := watchRows(rows, text)
	out, err := gomplate.RunTemplate(vars, gomplate.Template{Template: text, Strict: true})
	err = errors.Join(err, done())
	if err != nil {
		return "", fmt.Errorf("render %q: %w", text, errors.Join(err, absentRecordsIn(vars, text)))
	}
	if strings.Count(out, missingValue) > strings.Count(text, missingValue) {
		if absent := absentRecordsIn(vars, text); absent != nil {
			return "", fmt.Errorf("render %q: %w", text, absent)
		}
		return "", fmt.Errorf("render %q: references a value that is not set (available roots: %s)", text, strings.Join(sortedKeys(vars), ", "))
	}
	return out, nil
}

// Env is the fixture-scoped environment. Exports record which step set each
// variable so a run shows where a value came from, and so a second step
// cannot silently clobber the first.
type Env struct {
	mu     sync.RWMutex
	vars   map[string]string
	origin map[string]string
}

// NewEnv builds an Env from KEY=VALUE pairs; seeded variables have no origin
// step and may be re-exported freely.
func NewEnv(base []string) *Env {
	env := &Env{vars: map[string]string{}, origin: map[string]string{}}
	for _, kv := range base {
		if key, value, ok := strings.Cut(kv, "="); ok {
			env.vars[key] = value
		}
	}
	return env
}

// Export sets name=value on behalf of step. Re-exporting a name another step
// already exported fails unless override is set.
func (e *Env) Export(step, name, value string, override bool) error {
	return e.Update(step, name, override, func(string, bool) string { return value })
}

// Update exports update(current value, whether set) under the Env's lock, so
// concurrent read-modify-writes of one variable (PATH) never lose an update.
func (e *Env) Update(step, name string, override bool, update func(current string, set bool) string) error {
	if name == "" {
		return fmt.Errorf("step %q: export with an empty name", step)
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if prior, ok := e.origin[name]; ok && prior != step && !override {
		return fmt.Errorf("step %q: %s was already exported by step %q; set override: true to replace it", step, name, prior)
	}
	current, set := e.vars[name]
	e.vars[name] = update(current, set)
	e.origin[name] = step
	return nil
}

// Get returns the variable's value.
func (e *Env) Get(name string) (string, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	value, ok := e.vars[name]
	return value, ok
}

// Origin returns the step that exported name, empty for seeded variables.
func (e *Env) Origin(name string) string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.origin[name]
}

// Map is a copy of every variable.
func (e *Env) Map() map[string]string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make(map[string]string, len(e.vars))
	for k, v := range e.vars {
		out[k] = v
	}
	return out
}

// Exported lists the variables exported by steps (not seeded), sorted, as
// name → origin step.
func (e *Env) Exported() map[string]string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make(map[string]string, len(e.origin))
	for k, v := range e.origin {
		out[k] = v
	}
	return out
}

// Environ renders the Env as sorted KEY=VALUE pairs for a subprocess.
func (e *Env) Environ() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]string, 0, len(e.vars))
	for k, v := range e.vars {
		out = append(out, k+"="+v)
	}
	sort.Strings(out)
	return out
}
