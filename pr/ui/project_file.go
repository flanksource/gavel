package ui

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/flanksource/gavel/internal/fileread"
)

type projectFileSource struct {
	Source   string `json:"source"`
	Revision string `json:"revision"`
}

var (
	projectFileWrites   sync.Mutex
	errProjectFileStale = errors.New("file changed on disk; reopen the editor to load the latest version")
)

func (s *Server) handleProjectFile(w http.ResponseWriter, r *http.Request) {
	project, err := getProject(r.Context(), r.PathValue("name"))
	if err != nil {
		respondError(w, statusForProjectErr(err), err.Error())
		return
	}
	workDir, ok := s.requestWorkDir(w, r, project)
	if !ok {
		return
	}
	path, err := normalizeProjectPath(r.URL.Query().Get("path"))
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	target, err := resolveIndexTarget(r.Context(), workDir, []string{path})
	if err != nil {
		respondError(w, indexErrorStatus(err), err.Error())
		return
	}
	if len(target.entries) != 1 || target.entries[0].Path != path {
		respondError(w, http.StatusBadRequest, fmt.Sprintf("%q must select a single changed file", path))
		return
	}
	root, err := os.OpenRoot(workDir)
	if err != nil {
		respondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	defer root.Close()
	if r.Method == http.MethodPut {
		s.saveProjectFile(w, r, root, path)
		return
	}
	doc, _, err := readProjectFile(root, filepath.FromSlash(path))
	if err != nil {
		respondError(w, projectFileErrorStatus(err), err.Error())
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	respondJSON(w, http.StatusOK, doc)
}

func (s *Server) saveProjectFile(w http.ResponseWriter, r *http.Request, root *os.Root, path string) {
	var input struct {
		Source   *string `json:"source"`
		Revision string  `json:"revision"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, 6*fileread.MaxBytes+1024)
	if err := decodeStrict(r, &input); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	if input.Source == nil || input.Revision == "" {
		respondError(w, http.StatusBadRequest, "source and revision are required")
		return
	}
	if len(*input.Source) > fileread.MaxBytes || strings.ContainsRune(*input.Source, 0) {
		respondError(w, http.StatusBadRequest, "source must be text no larger than 2 MiB")
		return
	}
	if err := replaceProjectFile(root, filepath.FromSlash(path), projectFileSource{Source: *input.Source, Revision: input.Revision}); err != nil {
		respondError(w, projectFileErrorStatus(err), err.Error())
		return
	}
	s.touchGit(root.Name())
	s.notify()
	respondJSON(w, http.StatusOK, projectOKResponse{OK: true})
}

func readProjectFile(root *os.Root, path string) (projectFileSource, os.FileInfo, error) {
	info, err := root.Lstat(path)
	if err != nil {
		return projectFileSource{}, nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > fileread.MaxBytes {
		return projectFileSource{}, nil, indexRequestErrorf("%q must be a regular file no larger than 2 MiB", path)
	}
	file, err := root.Open(path)
	if err != nil {
		return projectFileSource{}, nil, err
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil {
		return projectFileSource{}, nil, err
	}
	if !os.SameFile(info, opened) {
		return projectFileSource{}, nil, errProjectFileStale
	}
	data, err := io.ReadAll(io.LimitReader(file, fileread.MaxBytes+1))
	if err != nil {
		return projectFileSource{}, nil, err
	}
	if len(data) > fileread.MaxBytes || !utf8.Valid(data) || bytes.ContainsRune(data, 0) {
		return projectFileSource{}, nil, indexRequestErrorf("%q must be UTF-8 text no larger than 2 MiB", path)
	}
	return projectFileSource{Source: string(data), Revision: fmt.Sprintf("%x", sha256.Sum256(data))}, opened, nil
}

func replaceProjectFile(root *os.Root, path string, input projectFileSource) (err error) {
	projectFileWrites.Lock()
	defer projectFileWrites.Unlock()
	current, info, err := readProjectFile(root, path)
	if err != nil {
		return err
	}
	if current.Revision != input.Revision {
		return errProjectFileStale
	}
	if current.Source == input.Source {
		return nil
	}

	temp := filepath.Join(filepath.Dir(path), ".gavel-edit-"+rand.Text())
	file, err := root.OpenFile(temp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if cleanupErr := root.Remove(temp); cleanupErr != nil && !errors.Is(cleanupErr, os.ErrNotExist) {
			err = errors.Join(err, cleanupErr)
		}
	}()
	_, writeErr := file.WriteString(input.Source)
	if err := errors.Join(writeErr, file.Chmod(info.Mode().Perm()), file.Sync(), file.Close()); err != nil {
		return err
	}
	// External editors can write while the replacement is being prepared.
	latest, latestInfo, err := readProjectFile(root, path)
	if err != nil {
		return err
	}
	if latest.Revision != input.Revision || !os.SameFile(info, latestInfo) || latestInfo.Mode() != info.Mode() {
		return errProjectFileStale
	}
	return root.Rename(temp, path)
}

func projectFileErrorStatus(err error) int {
	switch {
	case errors.Is(err, errProjectFileStale):
		return http.StatusConflict
	case errors.Is(err, os.ErrNotExist):
		return http.StatusBadRequest
	default:
		return indexErrorStatus(err)
	}
}
