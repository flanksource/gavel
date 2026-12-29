package linters

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/clicky/api/icons"
	commonsContext "github.com/flanksource/commons/context"
	"github.com/flanksource/gavel/models"
	"github.com/flanksource/gavel/processruntime"
	"github.com/flanksource/gavel/slots"
	"github.com/flanksource/gavel/utils"
	"github.com/flanksource/gavel/verify"
)

// Linter represents a generic linter that can analyze files
type Linter interface {
	// Name returns the linter name (e.g., "golangci-lint", "eslint")
	Name() string

	// Run executes the linter and returns violations
	Run(ctx commonsContext.Context, task *clicky.Task) ([]models.Violation, error)

	// DefaultIncludes returns default file patterns this linter should process
	DefaultIncludes() []string

	// DefaultExcludes returns patterns this linter should ignore by default
	DefaultExcludes() []string

	// SupportsJSON returns true if linter supports JSON output
	SupportsJSON() bool

	// JSONArgs returns additional args needed for JSON output
	JSONArgs() []string

	// SupportsFix returns true if linter supports auto-fixing violations
	SupportsFix() bool

	// FixArgs returns additional args needed for fix mode
	FixArgs() []string

	// ValidateConfig validates linter-specific configuration
	ValidateConfig(config *models.LinterConfig) error
}

// OptionsMixin provides a way to set options on linters that support it
type OptionsMixin interface {
	SetOptions(opts RunOptions)
}

// DryRunner is implemented by linters that can report the exact argv they
// would execute without running it. Returned args do not include the command
// name itself.
type DryRunner interface {
	DryRunCommand() (cmd string, args []string)
}

// ExecutableCandidateProvider is implemented by linters whose executable does
// not match Name(), or whose preferred executable depends on the project root.
// Candidates are tried in order and the first executable found on PATH is used.
type ExecutableCandidateProvider interface {
	ExecutableCandidates(workDir string) []string
}

type ExecutableRequired interface {
	RequiresExecutable() bool
}

// InProcess is implemented by linters an embedder runs inside its own process
// (no executable). Such a linter runs only when named in lint.Options.Linters
// — it is never auto-detected — and then whether or not any file matches its
// DefaultIncludes; its Files are passed through unscoped, so they may be
// virtual keys (an entity id) rather than paths on disk.
type InProcess interface {
	InProcess() bool
}

// ResultLinter is implemented by linters that produce a whole LinterResult
// rather than bare violations, so fields only they know survive the run —
// Sources for findings on virtual files, RawOutput, counts. RunLinterWithTask
// calls RunResult in place of Run and still owns the name, work dir, command,
// verdict, timing and timeout, and applies rule exclusions, scopes and the
// generated-source filter to its Violations.
type ResultLinter interface {
	RunResult(ctx commonsContext.Context, task *clicky.Task) (*LinterResult, error)
}

// IsInProcess reports whether linter runs in-process (see InProcess).
func IsInProcess(linter Linter) bool {
	inProcess, ok := linter.(InProcess)
	return ok && inProcess.InProcess()
}

// ProjectRooted is implemented by linters that must run from their own project
// root (go.mod, package.json, tsconfig.json, pyproject.toml, ...) rather than
// the enclosing git root. The lint driver resolves the root per input file via
// utils.FindNearestProjectRoot; first marker found walking up wins.
type ProjectRooted interface {
	ProjectRootMarkers() []string
}

// ProjectFactory gives each scheduled project its own mutable linter options and counters.
type ProjectFactory interface {
	NewProject(workDir string) Linter
}

// DirectConfigDetector is implemented by linters whose "has config" test needs
// to inspect file contents instead of just checking config file names.
type DirectConfigDetector interface {
	HasDirectConfig(workDir string) bool
}

// DefaultActivationDetector is implemented by config-gated linters that also
// have a native project signal strong enough for implicit selection.
type DefaultActivationDetector interface {
	HasDefaultActivation(workDir string) bool
}

// MetadataProvider provides file and rule count information from linters
type MetadataProvider interface {
	GetFileCount() int
	GetRuleCount() int
}

// LinterWithLanguageSupport extends Linter to provide language-aware file filtering
type LinterWithLanguageSupport interface {
	Linter

	// GetSupportedLanguages returns the languages this linter can process
	GetSupportedLanguages() []string

	// GetEffectiveExcludes returns the complete list of exclusion patterns
	// using the all_language_excludes macro for the given language and config
	GetEffectiveExcludes(language string, config *models.Config) []string

	// GetEffectiveIncludes returns the complete list of inclusion patterns
	// for the given language and config
	GetEffectiveIncludes(language string, config *models.Config) []string
}

// RunOptions provides configuration for linter execution
type RunOptions struct {
	ConfigDir            string
	Runtime              processruntime.Options
	runtimeResolved      bool
	WorkDir              string
	Executable           string
	Files                []string
	Config               *models.LinterConfig
	ArchConfig           *models.Config // Full arch-unit config for all_language_excludes macro
	ForceJSON            bool
	Fix                  bool // Enable auto-fixing mode
	NoCache              bool // Disable caching
	Timeout              time.Duration
	Ignores              []string
	Generated            *bool
	Tags                 []string
	RuleExclusions       RuleExclusions
	NativeRuleExclusions []string
	ExtraArgs            []string
	OutputTee            io.Writer
	Scopes               []string
	Schema               string
	RemoteSchemas        bool
	SchemaExplicit       bool
}

// WrapWriter returns w wrapped with OutputTee via io.MultiWriter when OutputTee
// is set, otherwise returns w unchanged. Linters use this to tee process output
// to the rerun streaming buffer.
func (o RunOptions) WrapWriter(w io.Writer) io.Writer {
	if o.OutputTee == nil {
		return w
	}
	return io.MultiWriter(w, o.OutputTee)
}

// Registry manages available linters
type Registry struct {
	linters map[string]Linter
}

// NewRegistry creates a new linter registry
func NewRegistry() *Registry {
	return &Registry{
		linters: make(map[string]Linter),
	}
}

// Register adds a linter to the registry
func (r *Registry) Register(linter Linter) {
	r.linters[linter.Name()] = linter
}

// Get retrieves a linter by name
func (r *Registry) Get(name string) (Linter, bool) {
	l, ok := r.linters[name]
	return l, ok
}

// List returns all registered linter names
func (r *Registry) List() []string {
	var names []string
	for name := range r.linters {
		names = append(names, name)
	}
	return names
}

// Has checks if a linter is registered
func (r *Registry) Has(name string) bool {
	_, ok := r.linters[name]
	return ok
}

// Count returns the number of registered linters
func (r *Registry) Count() int {
	return len(r.linters)
}

// Global registry instance
var DefaultRegistry = NewRegistry()

// SourceFile is a linted file a reader cannot open from the work dir: its
// Content, which the UI shows with the findings overlaid, and a URL to browse
// it at its origin, to which the UI appends `line=<n>` unless it names a line.
type SourceFile struct {
	URL     string   `json:"url,omitempty"`
	Content string   `json:"content,omitempty"`
	Inputs  []string `json:"inputs,omitempty"`
}

// LinterResult represents the result of running a linter
type LinterResult struct {
	BaselineViolations []models.Violation `json:"baseline_violations,omitempty"`
	Linter             string             `json:"linter"`
	WorkDir            string             `json:"work_dir,omitempty"`
	Command            string             `json:"command,omitempty"` // resolved executable name, e.g. "eslint"
	Args               []string           `json:"args,omitempty"`    // argv without the command name
	Success            bool               `json:"success"`
	Skipped            bool               `json:"skipped,omitempty"`
	TimedOut           bool               `json:"timed_out,omitempty"`
	Duration           time.Duration      `json:"duration"`
	Violations         []models.Violation `json:"violations"`
	RawOutput          string             `json:"raw_output,omitempty"`
	Error              string             `json:"error,omitempty"`
	Debounced          bool               `json:"debounced,omitempty"`
	DebounceUsed       time.Duration      `json:"debounce_used,omitempty"`
	FileCount          int                `json:"file_count,omitempty"`
	RuleCount          int                `json:"rule_count,omitempty"`
	// Sources maps a violation's File to where it can be read when it is not
	// a file under WorkDir: a linter over database rows or other virtual
	// sources names each with its content and a URL to browse it.
	Sources map[string]SourceFile `json:"sources,omitempty"`
	// Cache says where a result came from when its linter answered from its
	// own cache; nil for a linter that does not cache.
	Cache *ResultProvenance `json:"cache,omitempty"`
	// Status is pending or running while the result is still in flight, and
	// empty once it is final.
	Status LinterStatus `json:"status,omitempty"`
	// RunID is the Captain prompt run producing this result, followable at
	// /api/captain/prompt/runs/{run_id}.
	RunID string `json:"run_id,omitempty"`
	// SessionID is the Captain session of that run; it outlives the run, so a
	// persisted or replayed result still names its transcript.
	SessionID       string `json:"session_id,omitempty"`
	ConfigurationID string `json:"configuration_id,omitempty"`
	// Ignored holds the violations a lint.ignore rule matched, kept out of
	// Violations so verdicts and counts skip them while history can still
	// say what was hidden and by which rule.
	Ignored []IgnoredViolation `json:"ignored,omitempty"`
	// Dismissed holds the violations a reviewer set aside for this run only;
	// see DismissViolations.
	Dismissed []models.Violation `json:"dismissed,omitempty"`
}

// ResultProvenance is what a caching linter reports about its result. Gavel
// keeps no lint cache of its own: a linter keys its cache on its inputs,
// honours RunOptions.NoCache, and says here what it reused.
type ResultProvenance struct {
	// Source names what Fingerprint is computed from: "build" for a linter's
	// own input digest, "uir" for a UIR symbol closure.
	Source      string `json:"source"`
	Fingerprint string `json:"fingerprint,omitempty"`
	// StoredAt is when the oldest reused entry was linted: the worst-case age
	// of the result.
	StoredAt time.Time `json:"stored_at"`
	// Hit is true only when the whole result came from the cache.
	Hit bool `json:"hit"`
}

type IgnoredViolation struct {
	Violation models.Violation      `json:"violation"`
	Rule      verify.LintIgnoreRule `json:"rule"`
}

type LinterStatus string

const (
	LinterStatusPending LinterStatus = "pending"
	LinterStatusRunning LinterStatus = "running"
)

// InFlight reports whether the result is still pending or running.
func (r *LinterResult) InFlight() bool { return r.Status != "" }

// CommandLine returns the shell-style command (including args) that the
// linter would execute, or "" when the argv isn't captured.
func (lr *LinterResult) CommandLine() string {
	if lr.Command == "" {
		return ""
	}
	if len(lr.Args) == 0 {
		return lr.Command
	}
	return lr.Command + " " + strings.Join(lr.Args, " ")
}

// GetViolationCount returns the number of violations found
func (lr *LinterResult) GetViolationCount() int {
	return len(lr.Violations)
}

// HasViolations returns true if violations were found
func (lr *LinterResult) HasViolations() bool {
	return len(lr.Violations) > 0
}

// hasActionableViolations reports whether any violation is above info severity.
func (lr *LinterResult) hasActionableViolations() bool {
	for _, v := range lr.Violations {
		if v.Severity != models.SeverityInfo {
			return true
		}
	}
	return false
}

// IsSuccessWithViolations returns true if the linter ran successfully but found violations
func (lr *LinterResult) IsSuccessWithViolations() bool {
	return lr.Success && lr.HasViolations()
}

// Pretty returns a formatted text representation of the linter result
func (lr *LinterResult) Pretty() api.Text {
	var status string
	var style string

	switch {
	case lr.Skipped:
		status = icons.Skip.Unicode
		style = "text-orange-500"
	case lr.TimedOut:
		status = "⏳"
		style = "text-amber-600"
	case lr.Success && lr.hasActionableViolations():
		status = "⚠"
		style = "text-yellow-600"
	case lr.Success:
		status = icons.Pass.Unicode
		style = "text-green-600"
	default:
		status = icons.Fail.Unicode
		style = "text-red-500"
	}

	text := fmt.Sprintf("%s %s", status, lr.Linter)
	if lr.Skipped {
		text += " (skipped: " + lr.Error + ")"
	} else if lr.TimedOut {
		text += fmt.Sprintf(" (timed out after %v)", lr.Duration)
	} else if lr.Debounced {
		text += fmt.Sprintf(" (cached, %v)", lr.DebounceUsed)
	} else if lr.Cache != nil && lr.Cache.Hit {
		text += fmt.Sprintf(" (cached, linted %s ago)", utils.HumanAge(time.Since(lr.Cache.StoredAt)))
	} else {
		if lr.FileCount > 0 {
			text += fmt.Sprintf(" (%d violations, %d files, %v)", len(lr.Violations), lr.FileCount, lr.Duration)
		} else {
			text += fmt.Sprintf(" (%d violations, %v)", len(lr.Violations), lr.Duration)
		}
	}

	if lr.Error != "" && !lr.Skipped {
		text += fmt.Sprintf(" - Error: %s", lr.Error)
	}

	return api.Text{Content: text, Style: style}
}

// GetChildren groups violations by file for tree rendering.
func (lr *LinterResult) GetChildren() []api.TreeNode {
	if len(lr.Violations) == 0 {
		return nil
	}

	// Group violations by file
	fileMap := make(map[string][]models.Violation)
	var fileOrder []string
	for _, v := range lr.Violations {
		if _, seen := fileMap[v.File]; !seen {
			fileOrder = append(fileOrder, v.File)
		}
		fileMap[v.File] = append(fileMap[v.File], v)
	}
	sort.Strings(fileOrder)

	wd := lr.WorkDir
	if wd == "" {
		wd, _ = os.Getwd()
	}
	var children []api.TreeNode
	for _, file := range fileOrder {
		children = append(children, &fileViolationNode{
			file:       file,
			workDir:    wd,
			violations: fileMap[file],
		})
	}
	return children
}

// fileViolationNode groups violations under a file path in the tree.
type fileViolationNode struct {
	file       string
	workDir    string
	violations []models.Violation
}

func (f *fileViolationNode) Pretty() api.Text {
	if f.file == "" {
		return api.Text{}.Append("Run diagnostics", "text-blue-500")
	}
	rel := f.file
	if f.workDir != "" {
		if r, err := filepath.Rel(f.workDir, f.file); err == nil {
			rel = r
		}
	}
	return api.Text{}.Append("📄 ", "").Append(rel, "text-blue-500")
}

func (f *fileViolationNode) GetChildren() []api.TreeNode {
	var children []api.TreeNode
	for i := range f.violations {
		children = append(children, &violationNode{v: &f.violations[i]})
	}
	return children
}

// violationNode renders a single violation as a tree leaf.
type violationNode struct {
	v *models.Violation
}

func (vn *violationNode) Pretty() api.Text {
	t := api.Text{}
	verbose := clicky.Flags.LevelCount >= 1

	// Severity icon
	switch vn.v.Severity {
	case models.SeverityError:
		t = t.Append("✗ ", "text-red-500")
	case models.SeverityInfo:
		t = t.Append("ℹ ", "text-blue-500")
	default:
		t = t.Append("⚠ ", "text-yellow-500")
	}

	// In default mode, show line:col on the message line
	if (!verbose || len(vn.v.Locations) > 0 && vn.v.Locations[0].Ref != "") && vn.v.Line > 0 {
		loc := fmt.Sprintf(":%d", vn.v.Line)
		if vn.v.Column > 0 {
			loc = fmt.Sprintf(":%d:%d", vn.v.Line, vn.v.Column)
		}
		t = t.Append(loc, "text-muted")
	}

	// Message
	if vn.v.Message != nil {
		t = t.Append(" "+*vn.v.Message, "")
	}

	// Rule name in parens
	if vn.v.Rule != nil && vn.v.Rule.Method != "" {
		t = t.Append(" ("+vn.v.Rule.Method+")", "text-muted")
	}

	// At -v, show source line with line number gutter and column pointer
	if vn.v.Excerpt != nil {
		t = t.NewLine().Add(vn.v.Excerpt.Pretty())
	} else if verbose && vn.v.Line > 0 && (len(vn.v.Locations) == 0 || vn.v.Locations[0].Ref == "") {
		if srcLine := readFileLine(vn.v.File, vn.v.Line); srcLine != "" {
			lineNo := fmt.Sprintf("%d", vn.v.Line)
			gutter := strings.Repeat(" ", len(lineNo))
			t = t.NewLine().Append(fmt.Sprintf("  %s │ ", lineNo), "text-muted").Append(srcLine, "max-w-[tw-20ch] truncate-suffix")
			if vn.v.Column > 0 {
				pointer := strings.Repeat(" ", vn.v.Column-1) + "^"
				t = t.NewLine().Append(fmt.Sprintf("  %s │ ", gutter), "text-muted").Append(pointer, "text-red-500")
			}
		}
	}

	// At -vv, show code fragment if available (e.g. jscpd duplicate code)
	if clicky.Flags.LevelCount >= 2 && vn.v.Code != nil && *vn.v.Code != "" {
		lang := ""
		if vn.v.Rule != nil {
			lang = strings.TrimPrefix(vn.v.Rule.Method, "duplicate-")
		}
		t = t.NewLine().Append(api.NewCode(*vn.v.Code, lang).ANSI(), "")
	}

	return t
}

func (vn *violationNode) GetChildren() []api.TreeNode { return nil }

// readFileLine reads a single line from a file (1-based line number).
func readFileLine(path string, lineNum int) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for i := 1; scanner.Scan(); i++ {
		if i == lineNum {
			return strings.TrimRight(scanner.Text(), " \t")
		}
	}
	return ""
}

// PrepareCommand applies opts to linter when supported and returns the command
// line that should be displayed and recorded for the run. opts.Executable, when
// set, overrides the command name from DryRunCommand so reporting matches the
// actual executable used at runtime.
func PrepareCommand(linter Linter, opts RunOptions) (string, []string, error) {
	var err error
	opts, err = opts.resolveRuntime(linter.Name())
	if err != nil {
		return "", nil, err
	}
	if excluder, ok := linter.(RuleExcluder); ok && len(opts.NativeRuleExclusions) > 0 {
		excluded, err := excluder.RuleExclusionArgs(opts.NativeRuleExclusions)
		if err != nil {
			return "", nil, fmt.Errorf("%s rule exclusions: %w", linter.Name(), err)
		}
		opts.ExtraArgs = append(append([]string(nil), opts.ExtraArgs...), excluded...)
	}
	if mixin, ok := linter.(OptionsMixin); ok {
		if mapper, ok := linter.(TagsMapper); ok && len(opts.Tags) > 0 {
			opts.ExtraArgs = append(append([]string(nil), opts.ExtraArgs...), mapper.TagsArgs(opts.Tags)...)
		}
		mixin.SetOptions(opts)
	}

	cmd := linter.Name()
	var args []string
	if dryRunner, ok := linter.(DryRunner); ok {
		cmd, args = dryRunner.DryRunCommand()
	}
	if opts.Executable != "" {
		cmd = opts.Executable
	}
	if strings.TrimSpace(cmd) == "" {
		cmd = linter.Name()
	}
	return cmd, args, nil
}

func runningCommandLabel(cmd string, args []string) string {
	cmd = strings.TrimSpace(cmd)
	switch {
	case cmd == "" && len(args) == 0:
		return ""
	case cmd == "":
		return strings.Join(args, " ")
	case len(args) == 0:
		return cmd
	default:
		return cmd + " " + strings.Join(args, " ")
	}
}

// RunLinterWithTask executes a single linter using the provided clicky task.
// The task name is set to the full command while the linter is running and
// updated to the compact completion label once finished.
func RunLinterWithTask(ctx context.Context, task *clicky.Task, linter Linter, opts RunOptions) *LinterResult {
	var err error
	opts, err = opts.resolveRuntime(linter.Name())
	if err != nil {
		return &LinterResult{Linter: linter.Name(), WorkDir: opts.WorkDir, Error: err.Error()}
	}
	timeout := opts.Timeout
	if opts.Runtime.Timeout == nil && timeout <= 0 {
		timeout = models.DefaultLinterTimeout
	}
	var cancel context.CancelFunc
	if timeout > 0 {
		ctx, cancel = slots.Timeout(ctx, slots.TimeoutOptions{Limits: opts.Runtime.Slots, Duration: timeout})
	} else {
		ctx, cancel = context.WithCancel(ctx)
	}
	defer cancel()

	cmd, args, err := PrepareCommand(linter, opts)
	if err != nil {
		return &LinterResult{Linter: linter.Name(), WorkDir: opts.WorkDir, Error: err.Error()}
	}
	label := runningCommandLabel(cmd, args)
	if label == "" {
		label = linter.Name()
	}
	if task != nil {
		task.SetName(label)
		task.SetDescription("")
	}

	argv := append([]string{cmd}, args...)
	if strings.TrimSpace(cmd) == "" {
		argv = args
	}
	if len(argv) == 0 {
		argv = []string{linter.Name()}
	}
	utils.AnnounceCommand(opts.OutputTee, opts.WorkDir, argv)

	start := time.Now()
	result, err := runForResult(commonsContext.NewContext(ctx), task, linter)
	violations := opts.RuleExclusions.Filter(linter.Name(), result.Violations)
	scoped := &LinterResult{WorkDir: opts.WorkDir, Violations: violations, Sources: result.Sources}
	FilterViolationsByUserScope([]*LinterResult{scoped}, opts.WorkDir, opts.Scopes)
	violations = scoped.Violations
	violations, filterErr := filterGeneratedViolations(opts, violations, result.Sources)
	err = errors.Join(err, filterErr)
	timedOut := ctx.Err() == context.DeadlineExceeded
	statusErr := err
	if timedOut && statusErr == nil {
		statusErr = ctx.Err()
	}

	if task != nil {
		ApplyLinterTaskStatus(task, linter.Name(), err == nil && !timedOut, violations, statusErr)
	}

	result.Linter, result.WorkDir = linter.Name(), opts.WorkDir
	result.Success, result.TimedOut = err == nil && !timedOut, timedOut
	result.Duration, result.Violations = time.Since(start), violations
	if !result.Skipped || statusErr != nil {
		result.Error = formatErr(statusErr)
	}
	result.Command, result.Args = cmd, args

	if metadata, ok := linter.(MetadataProvider); ok {
		result.FileCount = metadata.GetFileCount()
		result.RuleCount = metadata.GetRuleCount()
	}

	return result
}

// runForResult runs linter, through RunResult when it is a ResultLinter so
// the fields only it knows survive. A non-skipped ResultLinter's own Error fails the run
// even when it returns no error, and a nil result with no error is a bug in
// the linter.
func runForResult(ctx commonsContext.Context, task *clicky.Task, linter Linter) (*LinterResult, error) {
	producer, ok := linter.(ResultLinter)
	if !ok {
		violations, err := linter.Run(ctx, task)
		return &LinterResult{Violations: violations}, err
	}
	result, err := producer.RunResult(ctx, task)
	if result == nil {
		if err == nil {
			err = fmt.Errorf("%s returned no lint result", linter.Name())
		}
		return &LinterResult{}, err
	}
	if result.Error != "" && !result.Skipped && err == nil {
		err = errors.New(result.Error)
	}
	return result, err
}

// RunLinter executes a single linter and returns the result.
func RunLinter(linter Linter, opts RunOptions) LinterResult {
	task := clicky.StartTask[*LinterResult](fmt.Sprintf("Running %s", linter.Name()), func(_ commonsContext.Context, t *clicky.Task) (*LinterResult, error) {
		return RunLinterWithTask(context.Background(), t, linter, opts), nil
	})
	result, _ := task.GetResult()
	if result == nil {
		return LinterResult{
			Linter:  linter.Name(),
			WorkDir: opts.WorkDir,
			Success: false,
			Error:   formatErr(task.Error()),
		}
	}
	return *result
}

func formatErr(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
