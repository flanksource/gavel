package testui

import (
	"encoding/json"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/pageruntime"
	"github.com/flanksource/gavel/testrunner/parsers"
)

// PageRuntimeMount answers which runtime origin a form step's page frame
// embeds (`?runtime=<selector>`, see pageruntime.NamedSelector).
const PageRuntimeMount = "/api/page-runtime"

// StepFilesMount serves a file a step attached (`?path=<absolute path>`).
const StepFilesMount = "/api/step-files"

// SetPageRuntime configures the runtime hosts PageRuntimeMount starts, one per
// selector and embedding origin, on first request. HostOrigin is taken from
// each request.
func (s *Server) SetPageRuntime(opts pageruntime.Options) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pageRuntime = &pageruntime.Pool{Options: opts}
}

// ClosePageRuntime stops every runtime host the server started.
func (s *Server) ClosePageRuntime() error {
	s.mu.RLock()
	pool := s.pageRuntime
	s.mu.RUnlock()
	if pool == nil {
		return nil
	}
	return pool.Close()
}

type pageRuntimeContext struct {
	RuntimeOrigin string            `json:"runtimeOrigin"`
	Runtime       string            `json:"runtime"`
	Dependencies  map[string]string `json:"dependencies"`
}

func (s *Server) handlePageRuntime(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	pool := s.pageRuntime
	s.mu.RUnlock()
	if pool == nil {
		http.Error(w, "page runtime is not configured for this server", http.StatusServiceUnavailable)
		return
	}
	ctx := r.Context()
	host, err := pool.Get(ctx, pageruntime.PoolKey{Selector: r.URL.Query().Get("runtime"), HostOrigin: "http://" + r.Host})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	result := pageRuntimeContext{RuntimeOrigin: host.Origin, Runtime: host.Runtime(), Dependencies: map[string]string{}}
	if result.Runtime == "" {
		result.Runtime = pageruntime.StockRuntime
	}
	if err := host.Resolve(ctx, result.Dependencies, ""); err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(result)
}

func (s *Server) handleStepFile(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	if !filepath.IsAbs(path) {
		http.Error(w, fmt.Sprintf("step file path %q must be absolute", path), http.StatusBadRequest)
		return
	}
	s.mu.RLock()
	file, found, err := attachedStepFile(s.tests, filepath.Clean(path))
	s.mu.RUnlock()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if !found {
		http.Error(w, "file was not attached by a step of this run", http.StatusForbidden)
		return
	}
	content, err := os.Open(file.Path)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, os.ErrNotExist) {
			status = http.StatusNotFound
		}
		http.Error(w, err.Error(), status)
		return
	}
	defer content.Close()
	info, err := content.Stat()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", file.Mime)
	w.Header().Set("Content-Disposition", mime.FormatMediaType("inline", map[string]string{"filename": file.Name}))
	http.ServeContent(w, r, file.Name, info.ModTime(), content)
}

// attachedStepFile finds path among the files the tests' steps attached
// (Detail[fixtures.FilesMetadataKey]).
func attachedStepFile(tests []parsers.Test, path string) (fixtures.StepFile, bool, error) {
	for _, test := range tests {
		files, err := stepFiles(test)
		if err != nil {
			return fixtures.StepFile{}, false, err
		}
		for _, file := range files {
			if filepath.Clean(file.Path) == path {
				return file, true, nil
			}
		}
		if file, found, err := attachedStepFile(test.Children, path); found || err != nil {
			return file, found, err
		}
	}
	return fixtures.StepFile{}, false, nil
}

// stepFiles are the files test's detail lists; a detail that is not a JSON
// object (another provider's) lists none.
func stepFiles(test parsers.Test) ([]fixtures.StepFile, error) {
	if test.Detail == nil {
		return nil, nil
	}
	data, err := json.Marshal(test.Detail)
	if err != nil {
		return nil, fmt.Errorf("detail of %s: %w", test.Name, err)
	}
	var detail map[string]json.RawMessage
	if json.Unmarshal(data, &detail) != nil || detail[fixtures.FilesMetadataKey] == nil {
		return nil, nil
	}
	var files []fixtures.StepFile
	if err := json.Unmarshal(detail[fixtures.FilesMetadataKey], &files); err != nil {
		return nil, fmt.Errorf("step files of %s: %w", test.Name, err)
	}
	return files, nil
}
