package workspacesource

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	commonsgit "github.com/flanksource/commons-db/git"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/internal/proxygrant"
	"github.com/flanksource/gavel/sandbox"
	"gorm.io/gorm"
)

const (
	// SourcePath serves a workspace grant's source as a git bundle of the one ref
	// sandbox.WorkspaceRef, at the commit to check out.
	SourcePath = "/api/workspace/source"
)

// Endpoints serves source bundles authorized by workspace grants.
type Endpoints struct {
	DB      *gorm.DB
	Sources *sandbox.Sources
	// Verify verifies workspace grants: the public half of the grant key, its issuer and audience.
	Verify proxygrant.WorkspaceVerifyOptions
	// TokenKey verifies the run token a run's grant carries.
	TokenKey []byte
}

// Handler routes SourcePath.
func (e *Endpoints) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+SourcePath, e.handleSource)
	return mux
}

// sourceError is a source request refused with an HTTP status.
type sourceError struct {
	status int
	err    error
}

func (e sourceError) Error() string { return e.err.Error() }

func (e *Endpoints) handleSource(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || raw == "" {
		w.Header().Set("WWW-Authenticate", "Bearer")
		http.Error(w, "send the workspace grant as Authorization: Bearer", http.StatusUnauthorized)
		return
	}
	grant, err := proxygrant.VerifyWorkspaceGrant(raw, e.Verify)
	if err != nil {
		w.Header().Set("WWW-Authenticate", "Bearer")
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	gitDir, rev, err := e.source(r, grant)
	var refused sourceError
	if errors.As(err, &refused) {
		http.Error(w, refused.Error(), refused.status)
		return
	}
	if err != nil {
		logger.Warnf("find the workspace source of %s for organization %s: %v", grant.Repo, grant.Org, err)
		http.Error(w, "could not find the workspace source", http.StatusInternalServerError)
		return
	}
	body := &startedWriter{ResponseWriter: w}
	if _, err := sandbox.WorkspaceBundle(r.Context(), gitDir, rev, body); err != nil {
		logger.Warnf("bundle the workspace source %s of %s for organization %s: %v", rev, grant.Repo, grant.Org, err)
		if body.started {
			panic(http.ErrAbortHandler)
		} else {
			status := http.StatusInternalServerError
			if errors.Is(err, commonsgit.ErrRevisionNotFound) {
				status = http.StatusNotFound
			}
			http.Error(w, fmt.Sprintf("bundle %s of %s: %v", rev, grant.Repo, err), status)
		}
	}
}

// startedWriter sets the bundle's content type on its first write and records that the response
// began, so an error before any bundle bytes is still a proper error response.
type startedWriter struct {
	http.ResponseWriter
	started bool
}

func (w *startedWriter) Write(p []byte) (int, error) {
	if !w.started {
		w.started = true
		w.Header().Set("Content-Type", "application/x-git-bundle")
	}
	return w.ResponseWriter.Write(p)
}
