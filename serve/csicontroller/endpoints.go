package csicontroller

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	// StatusPath answers which of a node's volumes are deleted, to the proxy service.
	StatusPath = "/api/workspace/volumes/status"

	maxStatusBytes = 4 << 20
)

// Endpoints serve gavel-proxy's node plugin: the source each workspace grant checks out, and
// which of a node's volumes it may drop.
type Endpoints struct {
	DB       *gorm.DB
	Sources  *sandbox.Sources
	Registry Registry
	// Verify verifies workspace grants: the public half of the grant key, its issuer and audience.
	Verify proxygrant.WorkspaceVerifyOptions
	// TokenKey verifies the run token a run's grant carries.
	TokenKey []byte
	// ServiceToken is the proxy service credential, GAVEL_PROXY_SERVICE_TOKEN.
	ServiceToken string
}

// Handler routes SourcePath and StatusPath.
func (e *Endpoints) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+SourcePath, e.handleSource)
	mux.HandleFunc("POST "+StatusPath, e.handleStatus)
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
		if !body.started {
			status := http.StatusInternalServerError
			if errors.Is(err, commonsgit.ErrRevisionNotFound) {
				status = http.StatusNotFound
			}
			http.Error(w, fmt.Sprintf("bundle %s of %s: %v", rev, grant.Repo, err), status)
		}
	}
}

// statusRequest and statusResponse are the node plugin's volume status exchange.
type statusRequest struct {
	Shell string   `json:"shell,omitempty"`
	Node  string   `json:"node"`
	IDs   []string `json:"ids"`
}

type statusResponse struct {
	Deleted []string `json:"deleted"`
}

func (e *Endpoints) handleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !proxygrant.ServiceAuthorized(r, e.ServiceToken) {
		w.Header().Set("WWW-Authenticate", "Bearer")
		http.Error(w, "proxy service authentication required", http.StatusUnauthorized)
		return
	}
	var req statusRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxStatusBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil || decoder.Decode(new(json.RawMessage)) != io.EOF || req.Node == "" {
		http.Error(w, `expected one {"node": <node>, "ids": [<volume id>...]}`, http.StatusBadRequest)
		return
	}
	if req.Shell != "" {
		if len(req.IDs) != 1 || (req.Shell != "bash" && req.Shell != "zsh") {
			http.Error(w, "invalid shell report", http.StatusBadRequest)
			return
		}
		res := e.DB.WithContext(r.Context()).Exec(`UPDATE workspace_volumes v SET shell=? FROM workspace_actors a WHERE v.actor_uid=a.actor_uid AND a.interactive AND v.id=? AND v.node=? AND v.profile='workspace' AND v.deleted_at IS NULL`, req.Shell, req.IDs[0], req.Node)
		if res.Error != nil || res.RowsAffected != 1 {
			http.Error(w, "workspace stage refused", http.StatusConflict)
			return
		}
	}
	deleted, err := e.Registry.Deleted(r.Context(), req.Node, req.IDs)
	if err != nil {
		logger.Warnf("%v", err)
		http.Error(w, "could not read the volumes' status", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(statusResponse{Deleted: deleted}); err != nil {
		logger.Warnf("write node %s's volume status: %v", req.Node, err)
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
