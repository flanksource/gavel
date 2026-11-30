package facet

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	facetrender "github.com/flanksource/commons-db/facet"
	"github.com/flanksource/commons-db/models"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/dbconn"
)

// DefaultPageRuntime is the page runtime mode runtime exports in when neither
// the step nor --facet-runtime names one.
const DefaultPageRuntime = "facet"

// checkMode refuses what the step's mode cannot do and binds what it renders
// through: a connection's server, or the host's page exporter.
func (r *render) checkMode(ctx context.Context) error {
	if r.cfg.Connection != "" && r.mode != ModeConnection {
		return fmt.Errorf("connection applies only to mode connection, not %s", r.mode)
	}
	switch r.mode {
	case ModeCLI:
		return nil
	case ModeConnection:
		return r.bindServer(ctx)
	case ModeRuntime:
		return r.bindExporter()
	default:
		return fmt.Errorf("mode %q is not one of cli, connection, runtime", r.mode)
	}
}

func (r *render) bindServer(ctx context.Context) error {
	if r.cfg.Connection == "" {
		return fmt.Errorf("mode connection needs a connection")
	}
	if r.cfg.Runtime != "" {
		return fmt.Errorf("runtime applies only to modes cli and runtime: a facet server renders with its own")
	}
	r.runtime = ""
	resolved, err := dbconn.Resolve(ctx, r.step, r.cfg.Connection, dbconn.Options{})
	if err != nil {
		return err
	}
	connection := resolved.Connection
	if connection.Type != models.ConnectionTypeFacet {
		return fmt.Errorf("connection %q is type %q, expected %q", r.cfg.Connection, connection.Type, models.ConnectionTypeFacet)
	}
	r.server = facetrender.Server{BaseURL: connection.URL, Token: connection.Password, TimestampURL: connection.Properties["timestampUrl"]}
	return nil
}

func (r *render) bindExporter() error {
	for _, format := range r.formats {
		if format != "html" {
			return fmt.Errorf("mode runtime renders html only, not %s: use mode cli or connection", format)
		}
	}
	if len(r.cfg.Options) > 0 {
		return fmt.Errorf("mode runtime takes no options: it exports a single html document; use mode cli or connection")
	}
	if r.step.Opts.PageExporter == nil {
		return fmt.Errorf("mode runtime needs a page runtime host: run with --ui, or use mode cli or connection")
	}
	r.exporter = r.step.Opts.PageExporter
	r.runtime = firstNonEmpty(r.runtime, DefaultPageRuntime)
	return nil
}

// renderFormat renders the template to format through the step's mode.
func (r *render) renderFormat(ctx context.Context, format string) ([]byte, error) {
	req := facetrender.Request{SrcDir: r.srcDir, Entry: r.entry, Data: r.cfg.Data, Format: format, Runtime: r.runtime, Options: r.formatOptions(format)}
	switch r.mode {
	case ModeConnection:
		return facetrender.RenderHTTP(ctx, r.server, req)
	case ModeRuntime:
		return r.export(ctx, req)
	default:
		return facetrender.RenderCLI(ctx, req)
	}
}

// formatOptions are the step's options for one format. A CLI html render is a
// static snapshot (--inline) unless the step sets inline itself: facet's
// default live export embeds the template source and data and loads its
// runtime from unpkg, so it neither previews in the UI's sandboxed frame nor
// opens offline. A facet server already renders html as a snapshot.
func (r *render) formatOptions(format string) map[string]any {
	if r.mode != ModeCLI || format != "html" {
		return r.cfg.Options
	}
	if _, set := r.cfg.Options["inline"]; set {
		return r.cfg.Options
	}
	options := map[string]any{"inline": true}
	for key, value := range r.cfg.Options {
		options[key] = value
	}
	return options
}

func (r *render) export(ctx context.Context, req facetrender.Request) ([]byte, error) {
	source, err := os.ReadFile(filepath.Join(req.SrcDir, req.Entry))
	if err != nil {
		return nil, fmt.Errorf("read template: %w", err)
	}
	return r.exporter.ExportPage(ctx, fixtures.PageExportRequest{Runtime: req.Runtime, Dir: req.SrcDir, Entry: req.Entry,
		Files: map[string]string{req.Entry: string(source)}, Data: req.Data, Format: req.Format})
}
