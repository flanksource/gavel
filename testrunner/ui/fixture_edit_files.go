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

	"github.com/flanksource/gavel/utils"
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
	path, status, err := edit.newFile(req.Root, req.Rel)
	if err == nil {
		status, err = createFile(path, []byte(req.Content))
	}
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}
	writeFixtureDocument(w, http.StatusCreated, edit, path, req.Root)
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
	path, status, err := edit.newFile(file.Root, req.Rel)
	if err != nil {
		http.Error(w, err.Error(), status)
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := os.Rename(file.Path, path); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeFixtureDocument(w, http.StatusOK, edit, path, file.Root)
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
	if err := os.Remove(file.Path); err != nil {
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
	if !e.isDirRoot(file.Root) {
		return file, http.StatusForbidden, fmt.Errorf("%s was opened as a single file; start the editor on its directory to rename or delete it", file.Rel)
	}
	if !file.ModTime.Equal(base) {
		return file, http.StatusConflict, changedOnDisk(file, base)
	}
	return file, http.StatusOK, nil
}

func (e *fixtureEdit) isDirRoot(path string) bool {
	for _, root := range e.roots {
		if root.Dir && root.Path == path {
			return true
		}
	}
	return false
}

// newFile authorizes rel under a directory root as the path of a fixture that
// does not exist yet. The folders that do exist are resolved, so a symlinked
// one cannot place the file outside the root.
func (e *fixtureEdit) newFile(root, rel string) (string, int, error) {
	if !e.isDirRoot(root) {
		return "", http.StatusForbidden, fmt.Errorf("%s is not a directory the editor was started on", root)
	}
	local := filepath.FromSlash(rel)
	if !filepath.IsLocal(local) || !isFixtureDocumentName(local) {
		return "", http.StatusBadRequest, fmt.Errorf("%q must be a relative path ending in .fixture.yaml, .fixture.yml, .fixture.json or .fixture.md", rel)
	}
	path := filepath.Join(root, local)
	if _, err := os.Lstat(path); err == nil {
		return "", http.StatusConflict, fmt.Errorf("%s already exists", rel)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", http.StatusBadRequest, err
	}
	folder := filepath.Dir(path)
	for {
		resolved, err := filepath.EvalSymlinks(folder)
		if err == nil {
			if !utils.IsWithin(resolved, root) {
				return "", http.StatusForbidden, fmt.Errorf("%s leaves the editor's root", rel)
			}
			return path, http.StatusOK, nil
		}
		// A dangling symlink exists but does not resolve: MkdirAll would follow it.
		if _, lerr := os.Lstat(folder); lerr == nil || !errors.Is(err, fs.ErrNotExist) {
			return "", http.StatusBadRequest, err
		}
		folder = filepath.Dir(folder)
	}
}

// createFile writes a file that must not exist yet.
func createFile(path string, data []byte) (int, error) {
	if len(data) > maxFixtureFileBytes {
		return http.StatusBadRequest, fmt.Errorf("%s: %d bytes is over the editor's %d byte limit", path, len(data), maxFixtureFileBytes)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return http.StatusInternalServerError, err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return http.StatusConflict, fmt.Errorf("%s already exists", filepath.Base(path))
	}
	if err != nil {
		return http.StatusInternalServerError, err
	}
	if _, err := file.Write(data); err != nil {
		return http.StatusInternalServerError, errors.Join(err, file.Close())
	}
	return http.StatusCreated, file.Close()
}
