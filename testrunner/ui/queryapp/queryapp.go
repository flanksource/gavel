// Package queryapp serves the commons-db query app over the test UI's run
// trace stores, for its "Open in query" links. It is kept out of
// testrunner/ui so a host that imports the test UI without opening the app,
// such as oipa-cli, does not embed it: only gavel's own serve wiring imports
// this package.
package queryapp

import (
	"net/http"
	"sync"

	"github.com/flanksource/commons-db/cmd/query/www"
	"github.com/flanksource/commons/logger"
)

// app is built once, on the first request for one of its pages: resolving its
// assets can reach a package registry, which a run must not wait on or fail
// for. A failed resolution is kept, so the registry is asked only once.
var app = sync.OnceValues(www.Handler)

var reportUnavailable sync.Once

// Host is a test UI server that serves the app over its stores.
type Host interface {
	SetQueryApp(app http.Handler)
}

// Serve has host serve the query app over its run trace stores. The app's
// pages answer 503 with the reason when its assets cannot be resolved; the
// stores' own API is served either way.
func Serve(host Host) {
	host.SetQueryApp(http.HandlerFunc(serveApp))
}

func serveApp(w http.ResponseWriter, r *http.Request) {
	handler, err := app()
	if err != nil {
		reportUnavailable.Do(func() { logger.Warnf("the query app is unavailable: %v", err) })
		http.Error(w, "the query app is unavailable: "+err.Error(), http.StatusServiceUnavailable)
		return
	}
	handler.ServeHTTP(w, r)
}
