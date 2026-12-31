package ui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/flanksource/gavel/internal/fileread"
)

func serveDiffImage(w http.ResponseWriter, r *http.Request, workDir, path string) {
	if _, ok := fileread.ContentType(path); !ok {
		respondError(w, http.StatusUnsupportedMediaType, fileread.ErrNotImage.Error())
		return
	}
	var data []byte
	var err error
	switch r.URL.Query().Get("image") {
	case "worktree":
		data, err = fileread.Read(workDir, filepath.FromSlash(path), fileread.Options{Image: true})
	case "index":
		data, err = readIndexImage(r.Context(), workDir, path)
	default:
		respondError(w, http.StatusBadRequest, "image must be index or worktree")
		return
	}
	if err != nil {
		code := http.StatusInternalServerError
		switch {
		case errors.Is(err, fileread.ErrTooLarge):
			code = http.StatusRequestEntityTooLarge
		case errors.Is(err, os.ErrNotExist):
			code = http.StatusNotFound
		}
		respondError(w, code, fmt.Sprintf("read image %q: %v", path, err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	_ = fileread.WriteImage(w, path, data)
}

func readIndexImage(ctx context.Context, dir, path string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", "cat-file", "blob", ":0:"+path)
	cmd.Dir = dir
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(stdout, fileread.MaxImageBytes+1))
	stdout.Close()
	waitErr := cmd.Wait()
	if err != nil {
		return nil, err
	}
	if len(data) > fileread.MaxImageBytes {
		return nil, fileread.ErrTooLarge
	}
	return data, waitErr
}
