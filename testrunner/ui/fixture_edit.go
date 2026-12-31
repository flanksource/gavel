package testui

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/internal/yamldiag"
	"github.com/flanksource/gavel/utils"
	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/parser"
)

// FixtureEditMount is the API the fixture editor (`gavel fixtures --ui
// --edit`) reads and writes fixture files through.
const FixtureEditMount = "/api/fixtures"

// maxFixtureFileBytes bounds what the editor reads or writes in one request.
const maxFixtureFileBytes = 4 << 20

// FixtureEditOptions enables the fixture editor over Roots: fixture files, or
// directories whose *.fixture.{md,yaml,yml,json} files the editor lists.
// Schema returns the `gavel fixtures --schema` bundle.
type FixtureEditOptions struct {
	Roots  []string
	Schema func() (map[string]any, error)
	// Prompts lists what an ai step of a fixture in dir can name, and Runtimes
	// the models and runtimes it can run on. Without them the form takes text.
	Prompts  func(ctx context.Context, dir string) ([]FixtureEditPrompt, error)
	Runtimes func(ctx context.Context) (any, error)
	// Options lists what a field of a step can be.
	Options func(ctx context.Context, req FixtureEditOptionsRequest) ([]FixtureEditOption, error)
}

type fixtureEdit struct {
	roots    []fixtureEditRoot
	schema   func() (map[string]any, error)
	prompts  func(ctx context.Context, dir string) ([]FixtureEditPrompt, error)
	runtimes func(ctx context.Context) (any, error)
	options  func(ctx context.Context, req FixtureEditOptionsRequest) ([]FixtureEditOption, error)
}

type fixtureEditRoot struct {
	Path string `json:"path"`
	Dir  bool   `json:"dir"`
}

// FixtureEditFile is one fixture file the editor offers, with the steps it
// parses to or, when it does not parse, why.
type FixtureEditFile struct {
	Path       string            `json:"path"`
	Rel        string            `json:"rel"`
	Root       string            `json:"root"`
	Format     string            `json:"format"`
	Size       int64             `json:"size"`
	ModTime    time.Time         `json:"mod_time"`
	Steps      []FixtureEditStep `json:"steps,omitempty"`
	ParseError string            `json:"parse_error,omitempty"`
}

// FixtureEditStep is one node of a file's outline, depth-first: a step, or a
// markdown section or table holding steps. ID is what a rerun resumes from, and
// Icon its kind's icon.
type FixtureEditStep struct {
	ID    string `json:"id,omitempty"`
	Name  string `json:"name"`
	Type  string `json:"type"`
	Kind  string `json:"kind,omitempty"`
	Icon  string `json:"icon,omitempty"`
	Line  int    `json:"line,omitempty"`
	Depth int    `json:"depth"`
}

// FixtureEditListing answers GET /api/fixtures.
type FixtureEditListing struct {
	Roots []fixtureEditRoot `json:"roots"`
	Files []FixtureEditFile `json:"files"`
}

// FixtureEditDocument answers GET and PUT /api/fixtures/file: the file, its
// content and the problems its parse reported.
type FixtureEditDocument struct {
	FixtureEditFile
	Content     string                  `json:"content"`
	Diagnostics []FixtureEditDiagnostic `json:"diagnostics,omitempty"`
}

// FixtureEditDiagnostic is one problem the file's parse reported.
type FixtureEditDiagnostic struct {
	Line    int    `json:"line,omitempty"`
	Column  int    `json:"column,omitempty"`
	Path    string `json:"path,omitempty"`
	Message string `json:"message"`
}

// FixtureEditWrite is the PUT /api/fixtures/file body. BaseModTime is the
// mod_time the editor last read; a file changed since is refused with 409.
type FixtureEditWrite struct {
	Path        string    `json:"path"`
	Content     string    `json:"content"`
	BaseModTime time.Time `json:"base_mod_time"`
}

// SetFixtureEdit enables the fixture editor API. Every root must exist.
func (s *Server) SetFixtureEdit(opts FixtureEditOptions) error {
	if len(opts.Roots) == 0 {
		return fmt.Errorf("fixture editor needs at least one fixture file or directory")
	}
	if opts.Schema == nil {
		return fmt.Errorf("fixture editor needs a schema source")
	}
	edit := &fixtureEdit{schema: opts.Schema, prompts: opts.Prompts, runtimes: opts.Runtimes, options: opts.Options}
	for _, root := range opts.Roots {
		resolved, err := canonicalPath(root)
		if err != nil {
			return fmt.Errorf("fixture editor root %q: %w", root, err)
		}
		info, err := os.Stat(resolved)
		if err != nil {
			return fmt.Errorf("fixture editor root %q: %w", root, err)
		}
		if !info.IsDir() && !isEditableFixture(resolved) {
			return fmt.Errorf("fixture editor root %q is not a fixture file (.md, .yaml, .yml or .json)", root)
		}
		edit.roots = append(edit.roots, fixtureEditRoot{Path: resolved, Dir: info.IsDir()})
	}
	s.mu.Lock()
	s.fixtureEdit = edit
	s.mu.Unlock()
	s.notify()
	return nil
}

// ResolveFixtureEditPath authorizes a fixture file the editor may run or
// write, returning its resolved absolute path.
func (s *Server) ResolveFixtureEditPath(path string) (string, error) {
	s.mu.RLock()
	edit := s.fixtureEdit
	s.mu.RUnlock()
	if edit == nil {
		return "", fmt.Errorf("fixture editor not enabled")
	}
	file, _, err := edit.resolve(path)
	return file.Path, err
}

func (s *Server) registerFixtureEdit(mux *http.ServeMux) {
	mux.HandleFunc("GET "+FixtureEditMount, s.fixtureEditHandler(s.handleFixtureList))
	mux.HandleFunc("GET "+FixtureEditMount+"/file", s.fixtureEditHandler(s.handleFixtureRead))
	mux.HandleFunc("PUT "+FixtureEditMount+"/file", s.fixtureEditHandler(s.handleFixtureWrite))
	mux.HandleFunc("POST "+FixtureEditMount+"/file", s.fixtureEditHandler(s.handleFixtureCreate))
	mux.HandleFunc("DELETE "+FixtureEditMount+"/file", s.fixtureEditHandler(s.handleFixtureDelete))
	mux.HandleFunc("POST "+FixtureEditMount+"/rename", s.fixtureEditHandler(s.handleFixtureRename))
	mux.HandleFunc("POST "+FixtureEditMount+"/check", s.fixtureEditHandler(s.handleFixtureCheck))
	mux.HandleFunc("POST "+FixtureEditMount+"/cel", s.fixtureEditHandler(s.handleFixtureCEL))
	mux.HandleFunc("GET "+FixtureEditMount+"/prompts", s.fixtureEditHandler(s.handleFixturePrompts))
	mux.HandleFunc("GET "+FixtureEditMount+"/runtimes", s.fixtureEditHandler(s.handleFixtureRuntimes))
	mux.HandleFunc("POST "+FixtureEditMount+"/options", s.fixtureEditHandler(s.handleFixtureOptions))
	mux.HandleFunc("GET "+FixtureEditMount+"/schema", s.fixtureEditHandler(s.handleFixtureSchema))
}

// fixtureEditHandler answers 404 unless SetFixtureEdit enabled the editor.
func (s *Server) fixtureEditHandler(next func(http.ResponseWriter, *http.Request, *fixtureEdit)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.RLock()
		edit := s.fixtureEdit
		s.mu.RUnlock()
		if edit == nil {
			http.Error(w, "fixture editor not enabled: start with gavel fixtures --ui --edit", http.StatusNotFound)
			return
		}
		next(w, r, edit)
	}
}

func (s *Server) handleFixtureList(w http.ResponseWriter, _ *http.Request, edit *fixtureEdit) {
	files, err := edit.list()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, FixtureEditListing{Roots: edit.roots, Files: files})
}

func (s *Server) handleFixtureRead(w http.ResponseWriter, r *http.Request, edit *fixtureEdit) {
	file, status, err := edit.resolve(r.URL.Query().Get("path"))
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}
	doc, err := readFixtureDocument(file)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, doc)
}

func (s *Server) handleFixtureWrite(w http.ResponseWriter, r *http.Request, edit *fixtureEdit) {
	var req FixtureEditWrite
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxFixtureFileBytes+4096)).Decode(&req); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return
	}
	file, status, err := edit.resolve(req.Path)
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}
	if !file.ModTime.Equal(req.BaseModTime) {
		http.Error(w, changedOnDisk(file, req.BaseModTime).Error(), http.StatusConflict)
		return
	}
	if err := file.write([]byte(req.Content)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeFixtureDocument(w, http.StatusOK, edit, file.Path, file.Root)
}

func changedOnDisk(file FixtureEditFile, base time.Time) error {
	return fmt.Errorf("%s changed on disk at %s since the editor read it at %s",
		file.Rel, file.ModTime.Format(time.RFC3339Nano), base.Format(time.RFC3339Nano))
}

func (s *Server) handleFixtureSchema(w http.ResponseWriter, _ *http.Request, edit *fixtureEdit) {
	bundle, err := edit.schema()
	if err != nil {
		http.Error(w, "fixture schema: "+err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, bundle)
}

// list returns every fixture file under the roots, sorted by path.
func (e *fixtureEdit) list() ([]FixtureEditFile, error) {
	seen := map[string]bool{}
	var files []FixtureEditFile
	add := func(path, root string) error {
		if seen[path] {
			return nil
		}
		seen[path] = true
		file, err := e.stat(path, root)
		if err == nil {
			if data, readErr := os.ReadFile(path); readErr != nil {
				file.ParseError = readErr.Error()
			} else {
				parseFixtureSteps(&file, data)
			}
			files = append(files, file)
		}
		return err
	}
	for _, root := range e.roots {
		if !root.Dir {
			if err := add(root.Path, filepath.Dir(root.Path)); err != nil {
				return nil, err
			}
			continue
		}
		err := walkFixtureRoot(root.Path, func(path string) error {
			if !isFixtureDocumentName(path) {
				return nil
			}
			resolved, err := canonicalPath(path)
			if err != nil || !utils.IsWithin(resolved, root.Path) {
				return nil // a dangling symlink or one leaving the root is not editable
			}
			return add(resolved, root.Path)
		})
		if err != nil {
			return nil, fmt.Errorf("list fixtures under %s: %w", root.Path, err)
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}

// walkFixtureRoot visits the files under a directory root, honoring the
// checkout's ignore rules, unless the root itself is ignored: a directory the
// editor was explicitly started on is listed whole, skipping .git and
// node_modules.
func walkFixtureRoot(root string, visit func(path string) error) error {
	ignored, err := isIgnoredDir(root)
	if err != nil {
		return err
	}
	if !ignored {
		return utils.WalkGitIgnoredBounded(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			return visit(path)
		})
	}
	return filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir() && path != root && (d.Name() == ".git" || d.Name() == "node_modules"):
			return fs.SkipDir
		case d.IsDir():
			return nil
		}
		return visit(path)
	})
}

func isIgnoredDir(dir string) (bool, error) {
	parent := filepath.Dir(dir)
	if parent == dir {
		return false, nil
	}
	ctx := context.Background()
	visible, err := git.ListVisiblePaths(ctx, parent)
	if err != nil {
		return false, err
	}
	return visible.IsIgnored(ctx, dir)
}

// resolve authorizes a requested path: an existing fixture file that is a
// file root or lies under a directory root once symlinks are resolved.
func (e *fixtureEdit) resolve(requested string) (FixtureEditFile, int, error) {
	if requested == "" {
		return FixtureEditFile{}, http.StatusBadRequest, fmt.Errorf("path is required")
	}
	resolved, err := canonicalPath(requested)
	if errors.Is(err, fs.ErrNotExist) {
		return FixtureEditFile{}, http.StatusNotFound, fmt.Errorf("fixture %s does not exist", requested)
	}
	if err != nil {
		return FixtureEditFile{}, http.StatusBadRequest, err
	}
	for _, root := range e.roots {
		switch {
		case !root.Dir && resolved == root.Path:
			file, err := e.stat(resolved, filepath.Dir(root.Path))
			return file, http.StatusInternalServerError, err
		case root.Dir && resolved != root.Path && utils.IsWithin(resolved, root.Path) && isFixtureDocumentName(resolved):
			file, err := e.stat(resolved, root.Path)
			return file, http.StatusInternalServerError, err
		}
	}
	return FixtureEditFile{}, http.StatusForbidden, fmt.Errorf("%s is not a fixture file under the editor's roots", requested)
}

func (e *fixtureEdit) stat(path, root string) (FixtureEditFile, error) {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return FixtureEditFile{}, err
	}
	info, err := inRoot(root, func(dir *os.Root) (fs.FileInfo, error) { return dir.Stat(rel) })
	if err != nil {
		return FixtureEditFile{}, err
	}
	if info.IsDir() {
		return FixtureEditFile{}, fmt.Errorf("%s is a directory", path)
	}
	return FixtureEditFile{Path: path, Rel: filepath.ToSlash(rel), Root: root, Format: fixtureFormat(path),
		Size: info.Size(), ModTime: info.ModTime().UTC()}, nil
}

func readFixtureDocument(file FixtureEditFile) (FixtureEditDocument, error) {
	if file.Size > maxFixtureFileBytes {
		return FixtureEditDocument{}, fmt.Errorf("%s is %d bytes, over the editor's %d byte limit", file.Rel, file.Size, maxFixtureFileBytes)
	}
	data, err := file.read()
	if err != nil {
		return FixtureEditDocument{}, err
	}
	doc := FixtureEditDocument{FixtureEditFile: file, Content: string(data)}
	doc.Diagnostics = parseFixtureSteps(&doc.FixtureEditFile, data)
	return doc, nil
}

// parseFixtureSteps fills file's steps from the outline of data, its text, or records why it
// does not parse and returns that as the editor's problems.
func parseFixtureSteps(file *FixtureEditFile, data []byte) []FixtureEditDiagnostic {
	tree, err := fixtures.ParseFixtureContent(file.Path, data, fixtures.ParseOptions{})
	if err != nil {
		file.ParseError = err.Error()
		if problem := syntaxDiagnostic(file.Path, data); problem != nil {
			return []FixtureEditDiagnostic{*problem}
		}
		return fixtureDiagnostics(err)
	}
	file.Steps = outlineSteps(fixtures.BuildOutline(tree, file.Root).Tree, 0)
	return nil
}

// outlineSteps flattens an outline depth-first under its file node.
func outlineSteps(nodes []*fixtures.OutlineNode, depth int) []FixtureEditStep {
	var steps []FixtureEditStep
	for _, node := range nodes {
		if node.Type == "file" {
			steps = append(steps, outlineSteps(node.Children, depth)...)
			continue
		}
		steps = append(steps, FixtureEditStep{ID: node.ID, Name: node.Name, Type: node.Type, Kind: node.Kind, Icon: kindIcon(node.Kind), Line: node.Line, Depth: depth})
		steps = append(steps, outlineSteps(node.Children, depth+1)...)
	}
	return steps
}

// kindIcon is a registered kind's icon. An outline names a step it cannot
// type "fixture", which is no registered kind, so it has none.
func kindIcon(name string) string {
	kind, err := fixtures.DefaultKinds.Lookup(name)
	if err != nil {
		return ""
	}
	if icon, ok := kind.(fixtures.IconKind); ok {
		return icon.Icon()
	}
	return ""
}

// fixtureDiagnostics turns a parse failure into the editor's problems: the
// located violations of a YAML diagnostic, or the error itself.
func fixtureDiagnostics(err error) []FixtureEditDiagnostic {
	var diagnostic *yamldiag.Error
	if !errors.As(err, &diagnostic) || len(diagnostic.Violations) == 0 {
		return []FixtureEditDiagnostic{{Message: err.Error()}}
	}
	out := make([]FixtureEditDiagnostic, 0, len(diagnostic.Violations))
	for _, v := range diagnostic.Violations {
		message := ""
		if v.Message != nil {
			message = *v.Message
		}
		out = append(out, FixtureEditDiagnostic{Line: v.Line, Column: v.Column, Path: v.Path, Message: message})
	}
	return out
}

// syntaxDiagnostic is where data, the text of a YAML or JSON fixture, stops
// being YAML. An include's syntax error is not this file's, so it has none.
func syntaxDiagnostic(path string, data []byte) *FixtureEditDiagnostic {
	if !fixtures.IsStructuredFixtureFile(path) {
		return nil
	}
	_, err := parser.ParseBytes(data, 0)
	var syntax *yaml.SyntaxError
	if !errors.As(err, &syntax) || syntax.Token == nil || syntax.Token.Position == nil {
		return nil
	}
	at := syntax.Token.Position
	return &FixtureEditDiagnostic{Line: at.Line, Column: at.Column, Message: syntax.Message}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func canonicalPath(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(abs)
}

// isFixtureDocumentName reports whether a directory walk lists path: only
// *.fixture.* files, so READMEs and config beside fixtures stay out.
func isFixtureDocumentName(path string) bool {
	base := strings.ToLower(filepath.Base(path))
	ext := filepath.Ext(base)
	return strings.HasSuffix(strings.TrimSuffix(base, ext), ".fixture") && isEditableFixture(path)
}

func isEditableFixture(path string) bool {
	return fixtures.IsStructuredFixtureFile(path) || strings.EqualFold(filepath.Ext(path), ".md")
}

func fixtureFormat(path string) string {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".yaml", ".yml":
		return "yaml"
	case ".json":
		return "json"
	}
	return "markdown"
}
