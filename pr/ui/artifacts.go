// Serves the artifact store on the request's context: GET /api/artifacts/stats summarises the
// organization's artifacts per kind, and writeArtifact streams one for the routes that
// authorize its kind. GitHub content is served only by its own routes, which check the
// caller's repository grant.
package ui

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/flanksource/commons-db/artifact"
	"github.com/flanksource/commons/logger"
)

// handleArtifactStats reports the organization's artifacts per kind for the Activity view.
func (s *Server) handleArtifactStats(w http.ResponseWriter, r *http.Request) {
	store, err := artifact.Blobs(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	stats, err := store.Stats(r.Context())
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, err)
		return
	}
	if stats == nil {
		stats = []artifact.KindStats{}
	}
	writeJSON(w, stats)
}

// writeArtifact streams a's body with its checksum as the ETag, answering 304 to a request
// that already holds it.
func writeArtifact(w http.ResponseWriter, r *http.Request, a *artifact.Artifact, body io.Reader) {
	etag := `"` + a.Checksum + `"`
	w.Header().Set("ETag", etag)
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if a.ContentType != "" {
		w.Header().Set("Content-Type", a.ContentType)
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Length", strconv.FormatInt(a.Size, 10))
	if _, err := io.Copy(w, body); err != nil {
		logger.Warnf("stream artifact %s: %v", a.ID, err)
	}
}

func artifactErrorStatus(err error) int {
	switch {
	case errors.Is(err, artifact.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, artifact.ErrGone):
		return http.StatusGone
	}
	return http.StatusInternalServerError
}
