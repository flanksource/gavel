package testui

import (
	"net/http"
	"strings"
)

// RunReadRequest permits the run's data, UI and trace queries on a push URL.
func RunReadRequest(method, path string) bool {
	if method != http.MethodGet && method != http.MethodHead {
		return false
	}
	if strings.HasPrefix(path, "/api/") {
		switch path {
		case "/api/tests", "/api/tests/stream", "/api/benchmarks", "/api/file", PageRuntimeMount, StepFilesMount:
			return true
		}
		return strings.HasPrefix(path, DetailsMount)
	}
	return true
}

func (s *Server) SetReadOnly() {
	s.mu.Lock()
	s.readOnly = true
	s.mu.Unlock()
	s.notify()
}

func (s *Server) restrictRun(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.RLock()
		readOnly := s.readOnly
		s.mu.RUnlock()
		if readOnly && !RunReadRequest(r.Method, r.URL.Path) {
			http.NotFound(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}
