package telemetry

import (
	"fmt"
	"net/http"
	"os"
	"sync"

	"github.com/flanksource/commons/logger"
	telltale "github.com/flanksource/telltale/sdk"
	_ "github.com/flanksource/telltale/sdk/captain"
	_ "github.com/flanksource/telltale/sdk/clicky"
	_ "github.com/flanksource/telltale/sdk/commonsdb"
	_ "github.com/flanksource/telltale/sdk/commonslog"
	_ "github.com/flanksource/telltale/sdk/otel"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

var instrumentTransport sync.Once

var telltaleAgent struct {
	sync.Mutex
	agent *telltale.Agent
}

// StartTelltale starts the process's Telltale agent, at most once. defaultOn
// commands (the local dashboard) start it unless TELLTALE_AGENT=0; every other
// command starts it only when TELLTALE_AGENT=1 or a hub is set with
// TELLTALE_URL. The returned stop closes the agent only for the caller that
// started it.
func StartTelltale(defaultOn bool, version string) (func(), error) {
	mode := os.Getenv("TELLTALE_AGENT")
	if mode == "0" || (!defaultOn && mode != "1" && os.Getenv("TELLTALE_URL") == "") {
		return func() {}, nil
	}
	telltaleAgent.Lock()
	defer telltaleAgent.Unlock()
	if telltaleAgent.agent != nil {
		return func() {}, nil
	}
	agent, err := telltale.Start(telltale.Options{Service: "gavel", Version: version})
	if err != nil {
		return nil, fmt.Errorf("start Gavel Telltale agent: %w", err)
	}
	telltaleAgent.agent = agent
	instrumentTransport.Do(telltale.InstrumentDefaultTransport)
	return func() {
		telltaleAgent.Lock()
		defer telltaleAgent.Unlock()
		if err := agent.Close(); err != nil {
			logger.Errorf("close Gavel Telltale agent: %v", err)
		}
		telltaleAgent.agent = nil
	}, nil
}

// HTTPHandler records dashboard traffic for Telltale's http probe and opens a
// server span per request, so clicky Track phases, SQL and git spans nest
// under it.
func HTTPHandler(next http.Handler) http.Handler {
	return telltale.Handler(otelhttp.NewHandler(next, "gavel", otelhttp.WithSpanNameFormatter(spanName)))
}

func spanName(_ string, r *http.Request) string {
	if r.Pattern != "" {
		return r.Pattern
	}
	return r.Method + " " + r.URL.Path
}
