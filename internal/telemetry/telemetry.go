// Package telemetry is gavel's tracing bootstrap: one global OpenTelemetry SDK
// tracer provider per process that exports over OTLP when a collector is
// configured and feeds Telltale's spans probe when it is armed, plus clicky's
// Track→span bridge and the command's root span.
package telemetry

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/clicky"
	rpchttp "github.com/flanksource/clicky/rpc/http"
	"github.com/flanksource/clicky/rpc/http/otelspans"
	"github.com/flanksource/commons-db/otel"
	"github.com/flanksource/commons/logger"
	telltale "github.com/flanksource/telltale/sdk"
	"github.com/spf13/cobra"
	otelapi "go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

const tracerName = "github.com/flanksource/gavel"

// Options configures Start.
type Options struct {
	// Collector overrides OTEL_EXPORTER_OTLP_ENDPOINT (the --otel-collector flag).
	Collector string
	Getenv    func(string) string
	// SpanProcessors are added to the tracer provider alongside the exporter.
	SpanProcessors []sdktrace.SpanProcessor
	// Timings is the --timings accumulator; it reports into the root span.
	Timings *clicky.TimingsOptions
}

// Session is one command's tracing, ended by Flush.
type Session struct {
	span         trace.Span
	ctx          context.Context
	timings      *clicky.TimingsOptions
	ownTimings   *rpchttp.Timings
	releaseSpans func()
	shutdown     func(context.Context) error
	once         sync.Once
	// StopTelltale, when set, closes the Telltale agent the command started.
	StopTelltale func()
}

// Start installs a global SDK tracer provider — always, because Telltale's
// spans probe only arms on an SDK provider — and starts the root span named
// name. Spans are recorded only while they are exported or Telltale's spans
// probe is armed.
func Start(ctx context.Context, name string, options Options) (context.Context, *Session, error) {
	tracer, exporting, err := otel.TracerFromEnv("gavel", options.Collector, options.Getenv)
	if err != nil {
		return ctx, nil, err
	}
	if !exporting {
		tracer = otel.Tracer{ServiceName: "gavel"}
	}
	root := sampler{exporting: exporting}
	tracer.Sampler = sdktrace.ParentBased(root, sdktrace.WithLocalParentNotSampled(root))
	tracer.SpanProcessors = options.SpanProcessors
	stopTracer, err := tracer.Start(ctx)
	if err != nil {
		return ctx, nil, fmt.Errorf("start OpenTelemetry tracing: %w", err)
	}
	session := &Session{releaseSpans: otelspans.Install(), shutdown: stopTracer, timings: options.Timings}
	ctx, session.span = otelapi.Tracer(tracerName).Start(ctx, name)
	if session.timings != nil {
		ctx = session.timings.StartTimings(ctx)
	}
	if _, timed := rpchttp.TimingsFromContext(ctx); !timed && session.span.IsRecording() {
		ctx, session.ownTimings = rpchttp.WithTimings(ctx)
	}
	session.ctx = ctx
	return ctx, session, nil
}

// Flush reports the command's timings onto its root span, ends it, and exports
// buffered spans. It runs once, so both the signal path and the normal exit may
// call it.
func (s *Session) Flush(commandErr error) {
	s.once.Do(func() {
		if s.timings != nil {
			if err := s.timings.StopTimings(); err != nil {
				logger.Errorf("report timings: %v", err)
			}
		}
		rpchttp.ReportTimings(s.ctx, s.ownTimings)
		if commandErr != nil {
			s.span.RecordError(commandErr)
			s.span.SetStatus(codes.Error, commandErr.Error())
		}
		s.span.End()
		s.releaseSpans()
		if s.StopTelltale != nil {
			s.StopTelltale()
		}
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		if err := s.shutdown(ctx); err != nil {
			logger.Errorf("flush OpenTelemetry spans: %v", err)
		}
	})
}

// CommandSpanName is the root span name of cmd: "gavel" plus its command path.
func CommandSpanName(cmd *cobra.Command) string {
	return strings.TrimSpace("gavel " + strings.TrimSpace(strings.TrimPrefix(cmd.CommandPath(), cmd.Root().Name())))
}

// sampler keeps a span only when something consumes it: an OTLP exporter, or a
// Telltale session with the spans probe armed.
type sampler struct{ exporting bool }

func (s sampler) ShouldSample(params sdktrace.SamplingParameters) sdktrace.SamplingResult {
	decision := sdktrace.Drop
	if s.exporting || telltale.Armed("spans") {
		decision = sdktrace.RecordAndSample
	}
	return sdktrace.SamplingResult{Decision: decision, Tracestate: trace.SpanContextFromContext(params.ParentContext).TraceState()}
}

func (s sampler) Description() string {
	return fmt.Sprintf("GavelSampler{exporting=%t}", s.exporting)
}
