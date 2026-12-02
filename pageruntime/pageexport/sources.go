package pageexport

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"slices"
	"sync"

	"github.com/flanksource/gavel/pageruntime"
)

// sourceDir is an export's source directory and the paths its frame may load.
type sourceDir struct {
	root  string
	paths []string
}

// sourceDirs serve GET /sources/{id}/{path...} for the exports in flight.
type sourceDirs struct {
	mu   sync.Mutex
	dirs map[string]sourceDir
}

// register indexes dir (minus the inline files) under a fresh id and returns
// the frame's source provider and the call that unregisters it.
func (s *sourceDirs) register(origin, dir string, inline map[string]string) (map[string]any, func(), error) {
	paths, err := pageruntime.SourcePaths(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("page export: index %s: %w", dir, err)
	}
	paths = slices.DeleteFunc(paths, func(path string) bool { _, ok := inline[path]; return ok })
	token := make([]byte, 16)
	if _, err := rand.Read(token); err != nil {
		return nil, nil, err
	}
	id := hex.EncodeToString(token)
	s.mu.Lock()
	s.dirs[id] = sourceDir{root: dir, paths: paths}
	s.mu.Unlock()
	unregister := func() {
		s.mu.Lock()
		delete(s.dirs, id)
		s.mu.Unlock()
	}
	return map[string]any{"url": origin + "/sources/" + id, "paths": paths}, unregister, nil
}

func (s *sourceDirs) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	dir, ok := s.dirs[r.PathValue("id")]
	s.mu.Unlock()
	name := r.PathValue("path")
	if !ok || !fs.ValidPath(name) || !slices.Contains(dir.paths, name) {
		http.Error(w, "source outside approved index", http.StatusForbidden)
		return
	}
	root, err := os.OpenRoot(dir.root)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	defer root.Close()
	http.ServeFileFS(w, r, root.FS(), name)
}
