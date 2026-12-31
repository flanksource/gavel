package testui

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// FixtureEditCheckRequest is the POST /api/fixtures/check body: text the editor
// has not saved for the fixture at Path.
type FixtureEditCheckRequest struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// FixtureEditCheck answers POST /api/fixtures/check: the steps the text parses
// to or, when it does not parse, its problems.
type FixtureEditCheck struct {
	Steps       []FixtureEditStep       `json:"steps,omitempty"`
	Diagnostics []FixtureEditDiagnostic `json:"diagnostics,omitempty"`
}

// FixtureEditCreate is the POST /api/fixtures/file body: a new fixture at Rel
// under Root, one of the editor's directory roots.
type FixtureEditCreate struct {
	Root    string `json:"root"`
	Rel     string `json:"rel"`
	Content string `json:"content"`
}

// FixtureEditRename is the POST /api/fixtures/rename body. Rel is the new path
// under the file's root.
type FixtureEditRename struct {
	Path        string    `json:"path"`
	Rel         string    `json:"rel"`
	BaseModTime time.Time `json:"base_mod_time"`
}

// FixtureEditDelete is the DELETE /api/fixtures/file body.
type FixtureEditDelete struct {
	Path        string    `json:"path"`
	BaseModTime time.Time `json:"base_mod_time"`
}

// decodeFixtureEdit reads a JSON body, answering the request itself when it
// cannot. Requiring the JSON media type makes a browser preflight the request,
// so a page on another origin cannot send it.
func decodeFixtureEdit(w http.ResponseWriter, r *http.Request, into any) bool {
	if media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || media != "application/json" {
		http.Error(w, "Content-Type must be application/json", http.StatusUnsupportedMediaType)
		return false
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxFixtureFileBytes+4096)).Decode(into); err != nil {
		http.Error(w, "invalid json: "+err.Error(), http.StatusBadRequest)
		return false
	}
	return true
}

func (s *Server) handleFixtureCheck(w http.ResponseWriter, r *http.Request, edit *fixtureEdit) {
	var req FixtureEditCheckRequest
	if !decodeFixtureEdit(w, r, &req) {
		return
	}
	file, status, err := edit.resolve(req.Path)
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}
	diagnostics := parseFixtureSteps(&file, []byte(req.Content))
	writeJSON(w, http.StatusOK, FixtureEditCheck{Steps: file.Steps, Diagnostics: diagnostics})
}

func (s *Server) handleFixtureCreate(w http.ResponseWriter, r *http.Request, edit *fixtureEdit) {
	var req FixtureEditCreate
	if !decodeFixtureEdit(w, r, &req) {
		return
	}
	root, local, status, err := edit.newFile(req.Root, req.Rel)
	if err == nil {
		status, err = createFile(root, local, []byte(req.Content))
	}
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}
	writeFixtureDocument(w, http.StatusCreated, edit, filepath.Join(root, local), root)
}

func (s *Server) handleFixtureRename(w http.ResponseWriter, r *http.Request, edit *fixtureEdit) {
	var req FixtureEditRename
	if !decodeFixtureEdit(w, r, &req) {
		return
	}
	file, status, err := edit.resolveUnchanged(req.Path, req.BaseModTime)
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}
	if !strings.EqualFold(filepath.Ext(req.Rel), filepath.Ext(file.Path)) {
		http.Error(w, fmt.Sprintf("a rename keeps the file's format: %s must end in %s", req.Rel, filepath.Ext(file.Path)), http.StatusBadRequest)
		return
	}
	root, local, status, err := edit.newFile(file.Root, req.Rel)
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}
	if err := file.rename(local); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeFixtureDocument(w, http.StatusOK, edit, filepath.Join(root, local), root)
}

func (s *Server) handleFixtureDelete(w http.ResponseWriter, r *http.Request, edit *fixtureEdit) {
	var req FixtureEditDelete
	if !decodeFixtureEdit(w, r, &req) {
		return
	}
	file, status, err := edit.resolveUnchanged(req.Path, req.BaseModTime)
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}
	if err := file.remove(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeFixtureDocument(w http.ResponseWriter, status int, edit *fixtureEdit, path, root string) {
	file, err := edit.stat(path, root)
	if err == nil {
		var doc FixtureEditDocument
		if doc, err = readFixtureDocument(file); err == nil {
			writeJSON(w, status, doc)
			return
		}
	}
	http.Error(w, err.Error(), http.StatusInternalServerError)
}

// resolveUnchanged is resolve for a rename or delete: the file must lie under a
// directory root, since a file root is the editor's own argument, and still be
// the one the editor read at base.
func (e *fixtureEdit) resolveUnchanged(path string, base time.Time) (FixtureEditFile, int, error) {
	file, status, err := e.resolve(path)
	if err != nil {
		return file, status, err
	}
	if e.dirRoot(file.Root) == "" {
		return file, http.StatusForbidden, fmt.Errorf("%s was opened as a single file; start the editor on its directory to rename or delete it", file.Rel)
	}
	if !file.ModTime.Equal(base) {
		return file, http.StatusConflict, changedOnDisk(file, base)
	}
	return file, http.StatusOK, nil
}

// dirRoot is the directory root at path, or "" when the editor has none there.
func (e *fixtureEdit) dirRoot(path string) string {
	for _, root := range e.roots {
		if root.Dir && root.Path == path {
			return root.Path
		}
	}
	return ""
}

// newFile authorizes rel under a directory root as the path of a fixture that
// does not exist yet, returning that root and the path within it. A symlinked
// folder that leads out of the root is refused.
func (e *fixtureEdit) newFile(requested, rel string) (root, local string, status int, err error) {
	if root = e.dirRoot(requested); root == "" {
		return "", "", http.StatusForbidden, fmt.Errorf("%s is not a directory the editor was started on", requested)
	}
	local = filepath.FromSlash(rel)
	if !filepath.IsLocal(local) || !isFixtureDocumentName(local) {
		return "", "", http.StatusBadRequest, fmt.Errorf("%q must be a relative path ending in .fixture.yaml, .fixture.yml, .fixture.json or .fixture.md", rel)
	}
	_, err = inRoot(root, func(dir *os.Root) (fs.FileInfo, error) { return dir.Lstat(local) })
	switch {
	case err == nil:
		return "", "", http.StatusConflict, fmt.Errorf("%s already exists", rel)
	case !errors.Is(err, fs.ErrNotExist):
		return "", "", http.StatusForbidden, fmt.Errorf("%s cannot be created under the editor's root: %w", rel, err)
	}
	return root, local, http.StatusOK, nil
}
