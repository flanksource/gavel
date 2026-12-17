package parsers

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
)

// GoCacheReason says why go test ran a package instead of replaying its cached result.
type GoCacheReason string

const (
	// GoCacheNewBinary: no earlier result for this test binary and these flags.
	GoCacheNewBinary GoCacheReason = "new-binary"
	// GoCacheInputsChanged: a file or environment variable the test read has changed.
	GoCacheInputsChanged GoCacheReason = "inputs-changed"
	// GoCacheUncacheable: a flag, or where the package lives, turns result caching off.
	GoCacheUncacheable GoCacheReason = "uncacheable"
	// GoCacheInputTooNew: a file the test read was written under two seconds earlier.
	GoCacheInputTooNew GoCacheReason = "input-too-new"
	GoCacheCoverage    GoCacheReason = "coverage"
	GoCacheExpired     GoCacheReason = "expired"
	GoCacheMalformed   GoCacheReason = "malformed"
	// GoCacheUnknown: go test ran the package without saying why.
	GoCacheUnknown GoCacheReason = "unknown"
)

// GoCachePackage is how go test's result cache served one package.
type GoCachePackage struct {
	Package string        `json:"package"`
	Cached  bool          `json:"cached"`
	Failed  bool          `json:"failed,omitempty"`
	Reason  GoCacheReason `json:"reason,omitempty"`
	Detail  string        `json:"detail,omitempty"`
	// NotStored is why a passing run's result was not saved for the next run.
	NotStored GoCacheReason `json:"not_stored,omitempty"`
	Duration  time.Duration `json:"duration"`
}

// GoPackageRun is one package's end in a go test -json stream.
type GoPackageRun struct {
	Package  string
	Cached   bool
	Failed   bool
	Duration time.Duration
}

// GoPackageRuns returns the packages a go test -json stream finished, leaving
// out those without tests and those killed before they ended.
func GoPackageRuns(output io.Reader) ([]GoPackageRun, error) {
	var runs []GoPackageRun
	cached := map[string]bool{}
	reader := bufio.NewReader(output)
	for {
		line, err := reader.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			var event goTestEvent
			if decodeErr := json.Unmarshal(line, &event); decodeErr != nil {
				return nil, fmt.Errorf("decode go test event: %w", decodeErr)
			}
			switch {
			case event.Test != "" || event.Package == "":
			case event.Action == "output" && strings.HasPrefix(event.Output, "ok  \t") && strings.Contains(event.Output, "\t(cached)"):
				cached[event.Package] = true
			case event.Action == "pass" || event.Action == "fail":
				runs = append(runs, GoPackageRun{
					Package: event.Package, Cached: cached[event.Package], Failed: event.Action == "fail",
					Duration: time.Duration(event.Elapsed * float64(time.Second)),
				})
			}
		}
		if err == io.EOF {
			return runs, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

// GoTestCachePrefix starts every line go test prints about its result cache.
const GoTestCachePrefix = "testcache: "

// GoCacheDiagnostics are the reasons `go test` prints with GODEBUG=gocachetest=1.
type GoCacheDiagnostics struct {
	packages map[string]*goCacheLookup
	// batch applies to every package: go names no package when a flag disables caching.
	batch *goCacheLookup
}

type goCacheLookup struct {
	reason    GoCacheReason
	detail    string
	notStored GoCacheReason
	open      bool
}

// goCacheMessages maps go test's wording to a reason, first match wins.
var goCacheMessages = []struct {
	text   string
	reason GoCacheReason
}{
	{"input list not found", GoCacheNewBinary},
	{"test output not found", GoCacheInputsChanged},
	{"file used as input is too new", GoCacheInputTooNew},
	{"cached cover profile missing", GoCacheCoverage},
	{"coverage metadata changed", GoCacheCoverage},
	{"test output expired", GoCacheExpired},
	{"malformed", GoCacheMalformed},
}

// ParseGoCacheDiagnostics reads the testcache lines of stderr and returns the
// rest of it, so diagnostics never show up as a test's own output.
func ParseGoCacheDiagnostics(stderr string) (GoCacheDiagnostics, string) {
	d := GoCacheDiagnostics{packages: map[string]*goCacheLookup{}}
	var rest strings.Builder
	for line := range strings.Lines(stderr) {
		message, ok := strings.CutPrefix(line, GoTestCachePrefix)
		if !ok {
			rest.WriteString(line)
			continue
		}
		d.add(strings.TrimSpace(message))
	}
	return d, rest.String()
}

func (d *GoCacheDiagnostics) add(message string) {
	if detail, ok := strings.CutPrefix(message, "caching disabled "); ok {
		if _, pkg, named := strings.Cut(detail, "GOPATH, or GOROOT: "); named {
			d.lookup(pkg).set(GoCacheUncacheable, "outside a module")
			return
		}
		d.batch = &goCacheLookup{reason: GoCacheUncacheable, detail: strings.TrimPrefix(strings.TrimPrefix(detail, "for "), "in ")}
		return
	}
	pkg, detail, ok := strings.Cut(message, ": ")
	if !ok {
		return
	}
	l := d.lookup(pkg)
	// Go looks a result up before and after linking; each lookup starts with its test ID.
	if strings.HasPrefix(detail, "test ID ") {
		l.open = l.open || !strings.Contains(detail, "=> input ID")
		return
	}
	for _, known := range goCacheMessages {
		if !strings.Contains(detail, known.text) {
			continue
		}
		// With no lookup in progress the message is about saving this run's result.
		if !l.open {
			l.notStored = known.reason
			return
		}
		l.set(known.reason, detail)
		return
	}
}

func (d *GoCacheDiagnostics) lookup(pkg string) *goCacheLookup {
	if d.packages[pkg] == nil {
		d.packages[pkg] = &goCacheLookup{}
	}
	return d.packages[pkg]
}

func (l *goCacheLookup) set(reason GoCacheReason, detail string) {
	l.reason, l.detail, l.open = reason, detail, false
}

// Outcomes pairs each package go test reported with its cache reason, sorted by package.
func (d GoCacheDiagnostics) Outcomes(packages []GoPackageRun) []GoCachePackage {
	outcomes := make([]GoCachePackage, 0, len(packages))
	for _, run := range packages {
		outcome := GoCachePackage{Package: run.Package, Cached: run.Cached, Failed: run.Failed, Duration: run.Duration}
		l := d.packages[run.Package]
		if !run.Cached {
			switch {
			case d.batch != nil:
				outcome.Reason, outcome.Detail = d.batch.reason, d.batch.detail
			case l != nil && l.reason != "":
				outcome.Reason, outcome.Detail = l.reason, l.detail
			default:
				outcome.Reason = GoCacheUnknown
			}
			if l != nil {
				outcome.NotStored = l.notStored
			}
		}
		outcomes = append(outcomes, outcome)
	}
	slices.SortFunc(outcomes, func(a, b GoCachePackage) int { return strings.Compare(a.Package, b.Package) })
	return outcomes
}

// GoCacheSummary renders outcomes on one line, e.g.
// "Go cache: 142 cached, 9 ran (6 new binary, 2 inputs changed, 1 uncacheable)".
func GoCacheSummary(outcomes []GoCachePackage) string {
	if len(outcomes) == 0 {
		return ""
	}
	cached := 0
	reasons := map[GoCacheReason]int{}
	for _, outcome := range outcomes {
		if outcome.Cached {
			cached++
			continue
		}
		reasons[outcome.Reason]++
	}
	summary := fmt.Sprintf("Go cache: %d cached, %d ran", cached, len(outcomes)-cached)
	if len(reasons) == 0 {
		return summary
	}
	names := make([]GoCacheReason, 0, len(reasons))
	for reason := range reasons {
		names = append(names, reason)
	}
	slices.SortFunc(names, func(a, b GoCacheReason) int {
		if reasons[a] != reasons[b] {
			return reasons[b] - reasons[a]
		}
		return strings.Compare(string(a), string(b))
	})
	parts := make([]string, len(names))
	for i, reason := range names {
		parts[i] = fmt.Sprintf("%d %s", reasons[reason], strings.ReplaceAll(string(reason), "-", " "))
	}
	return summary + " (" + strings.Join(parts, ", ") + ")"
}
