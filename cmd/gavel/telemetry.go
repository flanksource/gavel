package main

import (
	"os"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/shutdown"
	"github.com/flanksource/gavel/internal/telemetry"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

var otelCollector string

// activeTelemetry is the process's command telemetry, started by the root
// PersistentPreRunE and flushed by execute once the command returns.
var activeTelemetry *telemetry.Session

func bindTelemetryFlags(flags *pflag.FlagSet) {
	flags.StringVar(&otelCollector, "otel-collector", "",
		"OpenTelemetry collector to export traces to: http(s)://host:4318 for OTLP/HTTP or host:4317 for OTLP/gRPC (default: $OTEL_EXPORTER_OTLP_ENDPOINT; spans are only kept for Telltale when neither is set)")
}

// startCommandTelemetry is the root PersistentPreRunE step: it starts tracing
// once per process and, on opt-in, the Telltale agent.
func startCommandTelemetry(cmd *cobra.Command) error {
	if activeTelemetry != nil {
		return nil
	}
	ctx, session, err := telemetry.Start(cmd.Context(), telemetry.CommandSpanName(cmd), telemetry.Options{
		Collector: otelCollector, Getenv: os.Getenv, Timings: &clicky.Flags.TimingsOptions,
	})
	if err != nil {
		return err
	}
	activeTelemetry = session
	cmd.SetContext(ctx)
	shutdown.AddHook("telemetry", func() { session.Flush(nil) })
	session.StopTelltale, err = telemetry.StartTelltale(false, version)
	return err
}

func flushCommandTelemetry(commandErr error) {
	if activeTelemetry != nil {
		activeTelemetry.Flush(commandErr)
	}
}
