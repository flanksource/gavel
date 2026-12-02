package telemetry

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	rpchttp "github.com/flanksource/clicky/rpc/http"
	telltale "github.com/flanksource/telltale/sdk"
	"github.com/flanksource/telltale/sdk/protocol"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"
	otelapi "go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func TestTelemetry(t *testing.T) { RegisterFailHandler(Fail); RunSpecs(t, "telemetry") }

var _ = Describe("Command telemetry", func() {
	const sqlQueries = 3

	var recorder *tracetest.SpanRecorder

	noCollector := func(string) string { return "" }

	BeforeEach(func() {
		previous := otelapi.GetTracerProvider()
		DeferCleanup(func() { otelapi.SetTracerProvider(previous) })
		recorder = tracetest.NewSpanRecorder()
	})

	start := func(name string) (context.Context, *Session) {
		ctx, session, err := Start(context.Background(), name, Options{Getenv: noCollector, SpanProcessors: []sdktrace.SpanProcessor{recorder}})
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { session.Flush(nil) })
		return ctx, session
	}

	armSpans := func() *protocol.Conn {
		agent := telltale.Loopback()
		DeferCleanup(agent.Close)
		return armDashboardProbe(agent, "spans", `{}`)
	}

	It("names the root span after the command path", func() {
		root := &cobra.Command{Use: "gavel"}
		pr := &cobra.Command{Use: "pr"}
		list := &cobra.Command{Use: "list"}
		root.AddCommand(pr)
		pr.AddCommand(list)
		Expect(CommandSpanName(list)).To(Equal("gavel pr list"))
		Expect(CommandSpanName(root)).To(Equal("gavel"))
	})

	It("drops spans when no collector exports them and Telltale has not armed spans", func() {
		Expect(telltale.Armed("spans")).To(BeFalse())
		ctx, session := start("gavel status")
		rpchttp.Track(ctx, "git")()

		session.Flush(nil)

		Expect(recorder.Ended()).To(BeEmpty())
	})

	It("records the command span with its Track phases, timings and error while Telltale's spans probe is armed", func() {
		// The spans probe only arms on an SDK provider; arm on a throwaway one so
		// the command's provider starts with the probe already armed.
		otelapi.SetTracerProvider(sdktrace.NewTracerProvider())
		armSpans()
		ctx, session := start("gavel status")
		rpchttp.Track(ctx, "git")()
		rpchttp.AddTiming(ctx, rpchttp.TimingMetric{Name: "sql", Duration: time.Millisecond, Counters: []rpchttp.TimingCounter{{Name: "queries", Value: sqlQueries}}})

		session.Flush(errors.New("status failed"))

		root := endedSpan(recorder, "gavel status")
		Expect(root.Status().Code).To(Equal(codes.Error))
		Expect(root.Attributes()).To(ContainElement(attribute.Int64("timing.sql.queries", sqlQueries)))
		Expect(endedSpan(recorder, "git").Parent().SpanID()).To(Equal(root.SpanContext().SpanID()))
	})

	It("opens a dashboard server span that nests Track phases, carries the request's timings, and reaches Telltale", func() {
		const path = "/api/projects"
		_, session := start("gavel pr list")
		spans := armSpans()
		handler := HTTPHandler(rpchttp.TimingMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rpchttp.Track(r.Context(), "file")()
			rpchttp.AddTiming(r.Context(), rpchttp.TimingMetric{Name: "sql", Duration: time.Millisecond, Counters: []rpchttp.TimingCounter{{Name: "queries", Value: sqlQueries}}})
			w.WriteHeader(http.StatusOK)
		})))

		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "http://gavel.test"+path, nil))
		session.Flush(nil)

		server := endedSpan(recorder, http.MethodGet+" "+path)
		Expect(server.SpanKind()).To(Equal(trace.SpanKindServer))
		Expect(server.Attributes()).To(ContainElement(attribute.Int64("timing.sql.queries", sqlQueries)))
		Expect(endedSpan(recorder, "file").Parent().SpanID()).To(Equal(server.SpanContext().SpanID()))
		Expect(readSpanOperations(spans, 2)).To(ContainElements("file", http.MethodGet+" "+path))
	})
})

func endedSpan(recorder *tracetest.SpanRecorder, name string) sdktrace.ReadOnlySpan {
	for _, span := range recorder.Ended() {
		if span.Name() == name {
			return span
		}
	}
	Fail("no ended span named " + name)
	return nil
}

// readSpanOperations reads spans probe records until it has want operations.
func readSpanOperations(wire *protocol.Conn, want int) []string {
	var operations []string
	for len(operations) < want {
		frame, _, err := wire.Read()
		Expect(err).NotTo(HaveOccurred())
		if frame.Type != "records" {
			continue
		}
		var records protocol.Records
		Expect(json.Unmarshal(frame.Body, &records)).To(Succeed())
		for _, item := range records.Items {
			var span telltale.Span
			Expect(json.Unmarshal(item, &span)).To(Succeed())
			operations = append(operations, span.Operation)
		}
	}
	return operations
}
