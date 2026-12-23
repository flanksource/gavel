// Package facet registers the `facet` fixture step kind: it renders a
// facet TSX template with the step's data to html, pdf or png — through the
// local facet CLI, a `facet serve` connection, or the host's browser page
// runtime — writes each document under the step's output directory and
// attaches it to the step's result.
package facet

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/clicky/task"
	facetrender "github.com/flanksource/commons-db/facet"

	"github.com/flanksource/gavel/fixtures"
)

// Render modes.
const (
	ModeCLI        = "cli"
	ModeConnection = "connection"
	ModeRuntime    = "runtime"
)

// mimes are the media types of the formats a step can render.
var mimes = map[string]string{"html": "text/html", "pdf": "application/pdf", "png": "image/png"}

type Kind struct{}

func init()               { fixtures.RegisterKind(Kind{}) }
func (Kind) Name() string { return "facet" }
func (Kind) Icon() string { return "layout-template" }
func (Kind) Schema() json.RawMessage {
	return json.RawMessage(`{
 "type":"object","additionalProperties":false,"required":["template"],
 "properties":{
 "template":{"type":"string","minLength":1,"description":"facet TSX/MDX template, relative to the fixture file's directory; its directory is the render's source directory."},
 "data":{"description":"Data the template renders (templated; {$cel: <expr>} computes a typed value)."},
 "format":{"type":"string","enum":["html","pdf","png"],"description":"Format to render."},
 "formats":{"type":"array","minItems":1,"uniqueItems":true,"items":{"type":"string","enum":["html","pdf","png"]},"description":"Formats to render, one document each."},
 "output":{"type":"string","description":"Output directory, relative to the fixture file's directory (default .tmp/facet/<step id>); each document is <filename>.<format>."},
 "filename":{"type":"string","minLength":1,"description":"Document name without its extension, relative to the output directory; it may name subdirectories (e.g. {{.params.country}}/{{.params.scheme}}) and must stay inside the output directory. Default: the template's name."},
 "mode":{"type":"string","enum":["cli","connection","runtime"],"description":"cli runs the local facet binary, connection POSTs to a facet serve connection, runtime exports html in the UI's browser page runtime. Default connection when connection is set, else cli."},
 "connection":{"type":"string","format":"connection","description":"Saved facet connection (name or connection://name) for mode connection."},
 "runtime":{"type":"string","description":"Named facet runtime (name, name@version or a folder) for modes cli and runtime; gavel fixtures --facet-runtime overrides it."},
 "options":{"type":"object","additionalProperties":true,
  "properties":{"html":{"type":"object","description":"Options for the html render only; they override the shared keys."},
  "pdf":{"type":"object","description":"Options for the pdf render only; they override the shared keys."},
  "png":{"type":"object","description":"Options for the png render only; they override the shared keys."}},
  "description":"Extra render options for every format: --<kebab-key> CLI flags, or the server's options JSON. A key naming a format (html, pdf, png) holds options for that format only and must be one the step renders."}
 },"oneOf":[{"required":["format"],"not":{"required":["formats"]}},{"required":["formats"],"not":{"required":["format"]}}]
}`)
}

type config struct {
	Template   string         `json:"template"`
	Data       any            `json:"data,omitempty"`
	Format     string         `json:"format,omitempty"`
	Formats    []string       `json:"formats,omitempty"`
	Output     string         `json:"output,omitempty"`
	Filename   string         `json:"filename,omitempty"`
	Mode       string         `json:"mode,omitempty"`
	Connection string         `json:"connection,omitempty"`
	Runtime    string         `json:"runtime,omitempty"`
	Options    map[string]any `json:"options,omitempty"`
}

func (Kind) Execute(ctx context.Context, step *fixtures.StepContext) (fixtures.StepOutcome, error) {
	start := time.Now()
	cfg, err := fixtures.KindConfig[config](step)
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	r, err := newRender(ctx, step, cfg)
	if err != nil {
		return fixtures.StepOutcome{}, fmt.Errorf("facet step %q: %w", step.Spec.ID, err)
	}
	files := map[string]any{}
	for _, format := range r.formats {
		path, err := r.write(ctx, format)
		if err != nil {
			return fixtures.StepOutcome{}, fmt.Errorf("facet step %q: render %s: %w", step.Spec.ID, format, err)
		}
		if err := step.AttachFile(fixtures.StepFile{Path: path, Mime: mimes[format], Title: step.Spec.ID + " " + format}); err != nil {
			return fixtures.StepOutcome{}, err
		}
		files[format] = path
	}
	result := fixtures.FixtureResult{Name: firstNonEmpty(step.Spec.Name, step.Spec.ID), Type: "facet", Status: task.StatusPASS,
		Start: &start, Duration: time.Since(start)}
	return fixtures.StepOutcome{Result: result, Outputs: map[string]any{"files": files, "dir": r.output}}, nil
}

// render is one step's validated render: where the template is, what to
// render it to and how.
type render struct {
	step          *fixtures.StepContext
	cfg           config
	mode, runtime string
	formats       []string
	options       map[string]map[string]any
	srcDir, entry string
	output, name  string
	server        facetrender.Server
	exporter      fixtures.PageExporter
}

func newRender(ctx context.Context, step *fixtures.StepContext, cfg config) (*render, error) {
	dir := step.Test.SourceDir
	if dir == "" {
		return nil, fmt.Errorf("the fixture has no source directory to resolve template %q against", cfg.Template)
	}
	if strings.TrimSpace(cfg.Template) == "" {
		return nil, fmt.Errorf("template is required")
	}
	formats, err := renderFormats(cfg)
	if err != nil {
		return nil, err
	}
	options, err := splitOptions(cfg.Options, formats)
	if err != nil {
		return nil, err
	}
	template := underDir(dir, cfg.Template)
	r := &render{step: step, cfg: cfg, formats: formats, options: options, srcDir: filepath.Dir(template), entry: filepath.Base(template),
		mode: renderMode(cfg), runtime: firstNonEmpty(step.Opts.FacetRuntime, cfg.Runtime)}
	if r.output, err = outputDir(dir, step.Spec.ID, cfg.Output); err != nil {
		return nil, err
	}
	if r.name, err = documentName(cfg.Filename, r.entry); err != nil {
		return nil, err
	}
	return r, r.checkMode(ctx)
}

// documentName is filename, a relative path without extension inside the
// output directory, else the template's name.
func documentName(filename, entry string) (string, error) {
	if filename == "" {
		return strings.TrimSuffix(entry, filepath.Ext(entry)), nil
	}
	if filepath.IsAbs(filename) {
		return "", fmt.Errorf("filename %q must be relative to the output directory", filename)
	}
	name := filepath.Clean(filename)
	if name == "." || name == ".." || strings.HasPrefix(name, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("filename %q must stay inside the output directory", filename)
	}
	if _, isFormat := mimes[strings.TrimPrefix(filepath.Ext(name), ".")]; isFormat {
		return "", fmt.Errorf("filename %q must not carry an extension: each format adds its own", filename)
	}
	return name, nil
}

func renderFormats(cfg config) ([]string, error) {
	formats := cfg.Formats
	if (cfg.Format == "") == (len(cfg.Formats) == 0) {
		return nil, fmt.Errorf("set exactly one of format or formats")
	}
	if cfg.Format != "" {
		formats = []string{cfg.Format}
	}
	for _, format := range formats {
		if _, ok := mimes[format]; !ok {
			return nil, fmt.Errorf("format %q is not one of html, pdf, png", format)
		}
	}
	return formats, nil
}

// splitOptions resolves the step's options for each rendered format: a key
// naming a format holds options for that format only, which override the
// shared keys.
func splitOptions(options map[string]any, formats []string) (map[string]map[string]any, error) {
	shared, perFormat := map[string]any{}, map[string]map[string]any{}
	for key, value := range options {
		if _, isFormat := mimes[key]; !isFormat {
			shared[key] = value
			continue
		}
		formatOptions, ok := value.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("options.%s must be a map of %s-only options, got %T", key, key, value)
		}
		if !slices.Contains(formats, key) {
			return nil, fmt.Errorf("options.%s sets options for a format the step does not render (formats: %s)", key, strings.Join(formats, ", "))
		}
		perFormat[key] = formatOptions
	}
	resolved := make(map[string]map[string]any, len(formats))
	for _, format := range formats {
		resolved[format] = maps.Clone(shared)
		maps.Copy(resolved[format], perFormat[format])
	}
	return resolved, nil
}

func renderMode(cfg config) string {
	switch {
	case cfg.Mode != "":
		return cfg.Mode
	case cfg.Connection != "":
		return ModeConnection
	default:
		return ModeCLI
	}
}

// outputDir is output under the fixture dir, else .tmp/facet/<step id>.
func outputDir(dir, id, output string) (string, error) {
	if output != "" {
		return underDir(dir, output), nil
	}
	if id == "" {
		return "", fmt.Errorf("a step without an id needs an output directory")
	}
	return filepath.Join(dir, ".tmp", "facet", id), nil
}

func underDir(dir, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(dir, path)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

// write renders format and writes it to the output directory, returning its path.
func (r *render) write(ctx context.Context, format string) (string, error) {
	rendered, err := r.renderFormat(ctx, format)
	if err != nil {
		return "", err
	}
	path := filepath.Join(r.output, r.name+"."+format)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", fmt.Errorf("create output directory: %w", err)
	}
	if err := os.WriteFile(path, rendered, 0o644); err != nil {
		return "", fmt.Errorf("write %s: %w", path, err)
	}
	return path, nil
}
