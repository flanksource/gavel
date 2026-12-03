package fixtures

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/flanksource/clicky/api"
)

// FilesMetadataKey is the result Metadata key under which a step lists the
// files it attached (StepContext.AttachFile): a list of StepFile records the
// UI previews (html, pdf, png) and offers for download.
const FilesMetadataKey = "files"

// StepFile is one file a step produced, attached to its result.
type StepFile struct {
	// Path is the file's absolute path on the machine that ran the step.
	Path string `json:"path"`
	// Name is the file's display name; the base of Path when empty.
	Name string `json:"name,omitempty"`
	// Mime is the file's media type, which picks the UI's preview.
	Mime  string `json:"mime"`
	Title string `json:"title,omitempty"`
}

// AttachFile appends file to the step's result Metadata[FilesMetadataKey] and
// publishes the list to the live view. Path must be absolute and Mime set.
func (s *StepContext) AttachFile(file StepFile) error {
	if !filepath.IsAbs(file.Path) {
		return fmt.Errorf("attach file %q: path must be absolute", file.Path)
	}
	if file.Mime == "" {
		return fmt.Errorf("attach file %q: mime is required", file.Path)
	}
	if file.Name == "" {
		file.Name = filepath.Base(file.Path)
	}
	plain, err := PlainValue(file)
	if err != nil {
		return fmt.Errorf("attach file %q: %w", file.Path, err)
	}
	e := s.recorder()
	e.mu.Lock()
	files, _ := e.details[FilesMetadataKey].([]any)
	files = append(files, plain)
	e.details[FilesMetadataKey] = files
	e.mu.Unlock()
	e.publish(FilesMetadataKey, files)
	return nil
}

// AttachedFiles decodes the files a step attached (Metadata[FilesMetadataKey]),
// stored as plain maps live and after a JSON round-trip.
func (f FixtureResult) AttachedFiles() ([]StepFile, error) {
	stored, ok := f.Metadata[FilesMetadataKey]
	if !ok || stored == nil {
		return nil, nil
	}
	raw, err := json.Marshal(stored)
	if err != nil {
		return nil, fmt.Errorf("encode attached files: %w", err)
	}
	var files []StepFile
	if err := json.Unmarshal(raw, &files); err != nil {
		return nil, fmt.Errorf("decode attached files %s: %w", raw, err)
	}
	return files, nil
}

func (f FixtureResult) hasAttachedFiles() bool {
	files, err := f.AttachedFiles()
	return err != nil || len(files) > 0
}

// attachedFileLines is one line per attached file, always shown so the
// terminal says where a step's documents were written.
func (f FixtureResult) attachedFileLines() []api.Text {
	files, err := f.AttachedFiles()
	if err != nil {
		return []api.Text{api.Text{Style: "text-red-600"}.Append("files: " + err.Error())}
	}
	lines := make([]api.Text, 0, len(files))
	for _, file := range files {
		path := file.Path
		if rel := relativePath(path); rel != "" && filepath.IsLocal(rel) {
			path = rel
		}
		lines = append(lines, api.Text{Style: "text-cyan-600 font-mono"}.Append("file: "+path).
			Append(" ("+file.Mime+")", "text-muted"))
	}
	return lines
}

// FixtureRelPath cleans rel, a path a step names relative to the fixture
// file's directory, refusing an absolute path or one that escapes it; label
// names the config key in errors.
func FixtureRelPath(label, rel string) (string, error) {
	if filepath.IsAbs(rel) {
		return "", fmt.Errorf("%s %q must be relative to the fixture directory", label, rel)
	}
	if !filepath.IsLocal(rel) {
		return "", fmt.Errorf("%s %q escapes the fixture directory", label, rel)
	}
	return filepath.ToSlash(filepath.Clean(rel)), nil
}

// PageExportRequest asks a page runtime to render a page to a document: the
// runtime-mode facet step's export, served by the host's browser runtime.
type PageExportRequest struct {
	// Runtime is the runtime selector (clicky-ui, facet, facet@1.2.0, a folder).
	Runtime string
	// Dir is the absolute directory Entry and Files are relative to.
	Dir   string
	Entry string
	// Files are the page sources, keyed by path relative to Dir.
	Files  map[string]string
	Data   any
	Format string
}

// PageExporter renders a page in a page runtime (RunOptions.PageExporter);
// the host that serves the runtime (gavel's testrunner) supplies it.
type PageExporter interface {
	ExportPage(ctx context.Context, req PageExportRequest) ([]byte, error)
}
