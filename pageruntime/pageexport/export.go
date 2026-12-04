// Package pageexport renders fixture pages to HTML in the clicky-ui page
// runtime, driving a headless Chrome against a runtime host
// (fixtures.PageExporter for `kind: facet` runtime-mode steps).
package pageexport

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/cdproto/page"
	cdpruntime "github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/pageruntime"
)

//go:embed host.html
var hostPage []byte

const hostPath = "/gavel-export.html"

// Timeout bounds one export: package resolution, frame boot, readiness and snapshot.
const Timeout = 2 * time.Minute

// Exporter starts a runtime host per selector and a headless Chrome on its
// first export, and stops them on Close.
type Exporter struct {
	pool    *pageruntime.Pool
	sources *sourceDirs

	mu      sync.Mutex
	browser context.Context
	stop    func()
	closed  bool
}

var _ fixtures.PageExporter = (*Exporter)(nil)

// New prepares an exporter over opts (CacheRoot, Directory, Assets, Local);
// it embeds frames from a page the runtime itself serves, so opts must not
// set HostOrigin, Sources or Routes.
func New(opts pageruntime.Options) *Exporter {
	sources := &sourceDirs{dirs: map[string]sourceDir{}}
	opts.SameOrigin, opts.Sources = true, sources
	opts.Routes = map[string]http.Handler{"GET " + hostPath: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(hostPage)
	})}
	return &Exporter{pool: &pageruntime.Pool{Options: opts}, sources: sources}
}

// ExportPage renders req.Entry with req.Data and returns the HTML snapshot.
func (e *Exporter) ExportPage(ctx context.Context, req fixtures.PageExportRequest) ([]byte, error) {
	if req.Format != "html" {
		return nil, fmt.Errorf("page export: format %q is not supported by the browser runtime (only html)", req.Format)
	}
	if req.Dir != "" && !filepath.IsAbs(req.Dir) {
		return nil, fmt.Errorf("page export: dir %q must be absolute", req.Dir)
	}
	data, err := json.Marshal(req.Data)
	if err != nil {
		return nil, fmt.Errorf("page export: data: %w", err)
	}
	host, err := e.pool.Get(ctx, pageruntime.PoolKey{Selector: req.Runtime})
	if err != nil {
		return nil, err
	}
	open, release, err := e.openMessage(ctx, host, req)
	if err != nil {
		return nil, err
	}
	defer release()
	html, err := e.render(ctx, host.Origin, open, data)
	if err != nil {
		return nil, fmt.Errorf("page export %s: %w", req.Entry, err)
	}
	return []byte(html), nil
}

// openMessage is the bridge `open` message for req: its inline files, the
// runtime's resolved libraries, and req.Dir's other sources through a source
// provider registered until release.
func (e *Exporter) openMessage(ctx context.Context, host *pageruntime.Host, req fixtures.PageExportRequest) ([]byte, func(), error) {
	deps := map[string]string{}
	if err := host.Resolve(ctx, deps, ""); err != nil {
		return nil, nil, err
	}
	files := req.Files
	if files == nil {
		files = map[string]string{}
	}
	open := map[string]any{"page": req.Entry, "manifest": map[string]any{"dependencies": deps}, "files": files}
	release := func() {}
	if req.Dir != "" {
		provider, unregister, err := e.sources.register(host.Origin, req.Dir, files)
		if err != nil {
			return nil, nil, err
		}
		open["sourceProvider"], release = provider, unregister
	}
	message, err := json.Marshal(open)
	if err != nil {
		release()
		return nil, nil, fmt.Errorf("page export: open message: %w", err)
	}
	return message, release, nil
}

func (e *Exporter) render(ctx context.Context, origin string, open, data []byte) (string, error) {
	browser, err := e.startBrowser()
	if err != nil {
		return "", err
	}
	tab, closeTab := chromedp.NewContext(browser)
	defer closeTab()
	tab, cancel := context.WithTimeout(tab, Timeout)
	defer cancel()
	defer context.AfterFunc(ctx, cancel)()
	expression := fmt.Sprintf("window.gavelExport(%s, %s, %d)", open, data, Timeout.Milliseconds())
	var html string
	err = chromedp.Run(tab,
		// A tab Chrome does not consider visible and focused stops delivering animation
		// frames, and the frame's readiness waits on them to see the page go quiet.
		emulation.SetFocusEmulationEnabled(true),
		chromedp.Navigate(origin+hostPath),
		page.BringToFront(),
		chromedp.Evaluate(expression, &html, func(p *cdpruntime.EvaluateParams) *cdpruntime.EvaluateParams { return p.WithAwaitPromise(true) }),
	)
	return html, err
}

func (e *Exporter) startBrowser() (context.Context, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil, fmt.Errorf("page exporter is closed")
	}
	if e.browser != nil {
		return e.browser, nil
	}
	output := &outputTail{limit: launchOutputLimit}
	options := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.CombinedOutput(output), chromedp.WSURLReadTimeout(launchTimeout))
	if !chromeSandboxAvailable() {
		options = append(options, chromedp.NoSandbox)
	}
	allocator, cancelAllocator := chromedp.NewExecAllocator(context.Background(), options...)
	browser, cancelBrowser := chromedp.NewContext(allocator)
	started := time.Now()
	if err := chromedp.Run(browser); err != nil {
		cancelBrowser()
		cancelAllocator()
		printed := output.String()
		if printed == "" {
			printed = "(Chrome printed nothing)"
		}
		return nil, fmt.Errorf("page export: start Chrome: %w after %s; Chrome printed:\n%s",
			err, time.Since(started).Round(100*time.Millisecond), printed)
	}
	e.browser, e.stop = browser, func() { cancelBrowser(); cancelAllocator() }
	return browser, nil
}

// launchTimeout is how long Chrome has to report its DevTools address once started; it is
// chromedp's own default.
var launchTimeout = 20 * time.Second

// launchOutputLimit is how much of Chrome's latest output an exporter keeps: Chrome writes to it
// for as long as it runs, and a launch that fails needs only its end.
const launchOutputLimit = 16 << 10

// outputTail keeps the last limit bytes written to it, so a launch that fails can say what
// Chrome printed.
type outputTail struct {
	limit int
	mu    sync.Mutex
	data  []byte
}

func (t *outputTail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.data = append(t.data, p...)
	if extra := len(t.data) - t.limit; extra > 0 {
		t.data = append(t.data[:0], t.data[extra:]...)
	}
	return len(p), nil
}

func (t *outputTail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.data)
}

// chromeSandboxAvailable reports whether Chrome can sandbox its renderers here.
// Linux CI runners and root shells usually lack the unprivileged user
// namespaces Chrome needs, and it aborts with "No usable sandbox"; exports
// render the repository's own pages, so they run unsandboxed there.
func chromeSandboxAvailable() bool {
	if runtime.GOOS != "linux" {
		return true
	}
	return os.Getenv("CI") == "" && os.Geteuid() != 0
}

// Close stops Chrome and every runtime host the exporter started.
func (e *Exporter) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return errors.New("page exporter is already closed")
	}
	e.closed = true
	if e.stop != nil {
		e.stop()
	}
	return e.pool.Close()
}
