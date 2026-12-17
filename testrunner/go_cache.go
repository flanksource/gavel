package testrunner

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/clicky/exec"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/testrunner/parsers"
)

const (
	// goCacheReportEnv is the gavel-proxy endpoint a proxied job reports Go cache use to.
	goCacheReportEnv = "GAVEL_BUILD_REPORT"
	// goCacheDebug makes go test say why it ran a package. Go hashes GODEBUG into
	// its result keys, so every proxied run must set it for runs to share results.
	goCacheDebug       = "gocachetest=1"
	goCacheReportBatch = 256
)

// goCacheReport collects the packages of a proxied run; a run without a proxy has none.
type goCacheReport struct {
	endpoint string
	mu       sync.Mutex
	packages []parsers.GoCachePackage
}

func newGoCacheReport() *goCacheReport {
	endpoint := os.Getenv(goCacheReportEnv)
	if endpoint == "" {
		return nil
	}
	return &goCacheReport{endpoint: endpoint}
}

// instrument turns go test's cache diagnostics on, keeping the process's own GODEBUG settings.
func (r *goCacheReport) instrument(process *exec.Process) {
	if r == nil {
		return
	}
	value, ok := process.Env["GODEBUG"]
	if !ok {
		value = os.Getenv("GODEBUG")
	}
	if value != "" {
		value += ","
	}
	process.WithEnv(map[string]string{"GODEBUG": value + goCacheDebug})
}

// tee keeps the diagnostics out of a copy of go test's stderr. Call flush once the process has exited.
func (r *goCacheReport) tee(w io.Writer) (stderr io.Writer, flush func() error) {
	if r == nil {
		return w, func() error { return nil }
	}
	filter := &goCacheFilter{out: w}
	return filter, filter.flush
}

// collect records the packages in a finished go test and returns its stderr
// without the diagnostics.
func (r *goCacheReport) collect(stdout, stderr string) (string, error) {
	if r == nil {
		return stderr, nil
	}
	diagnostics, rest := parsers.ParseGoCacheDiagnostics(stderr)
	runs, err := parsers.GoPackageRuns(strings.NewReader(stdout))
	if err != nil {
		return rest, err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.packages = append(r.packages, diagnostics.Outcomes(runs)...)
	return rest, nil
}

// send logs the summary and reports the packages to the proxy. Losing the
// report must not fail a run whose tests passed, so errors are logged.
func (r *goCacheReport) send(ctx context.Context) {
	if r == nil || len(r.packages) == 0 {
		return
	}
	logger.Infof("%s", parsers.GoCacheSummary(r.packages))
	for start := 0; start < len(r.packages); start += goCacheReportBatch {
		batch := r.packages[start:min(start+goCacheReportBatch, len(r.packages))]
		if err := r.post(ctx, batch); err != nil {
			logger.Errorf("report Go cache outcomes for %d packages: %v", len(r.packages)-start, err)
			return
		}
	}
}

func (r *goCacheReport) post(ctx context.Context, packages []parsers.GoCachePackage) error {
	body, err := json.Marshal(packages)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, r.endpoint+"packages", bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		return fmt.Errorf("proxy answered %s", response.Status)
	}
	return nil
}

// goCacheFilter drops whole diagnostic lines from a stream.
type goCacheFilter struct {
	out     io.Writer
	pending []byte
	// midLine is set once the start of the current line has been passed on.
	midLine bool
}

func (f *goCacheFilter) Write(p []byte) (int, error) {
	f.pending = append(f.pending, p...)
	for len(f.pending) > 0 {
		end := bytes.IndexByte(f.pending, '\n') + 1
		if !f.midLine {
			prefix := min(len(f.pending), len(parsers.GoTestCachePrefix))
			possible := string(f.pending[:prefix]) == parsers.GoTestCachePrefix[:prefix]
			if possible && end == 0 {
				return len(p), nil
			}
			if possible && prefix == len(parsers.GoTestCachePrefix) {
				f.pending = f.pending[end:]
				continue
			}
		}
		if end == 0 {
			end = len(f.pending)
		}
		if _, err := f.out.Write(f.pending[:end]); err != nil {
			return 0, err
		}
		f.midLine = f.pending[end-1] != '\n'
		f.pending = f.pending[end:]
	}
	return len(p), nil
}

// flush passes on an unfinished last line held back as a possible diagnostic.
func (f *goCacheFilter) flush() error {
	if bytes.HasPrefix(f.pending, []byte(parsers.GoTestCachePrefix)) {
		return nil
	}
	_, err := f.out.Write(f.pending)
	f.pending = nil
	return err
}
