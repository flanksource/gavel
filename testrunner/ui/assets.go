package testui

import (
	"net/http"
	"strings"

	"github.com/flanksource/gavel/internal/webassets"
)

// AssetsMount is where a Server serves the UI bundle: the stable testui.js
// entry and the hashed chunks/*.js it imports relative to itself. A host that
// mounts a Server under a prefix serves the bundle at <prefix>/_testui/.
const AssetsMount = "/_testui"

// BundlePath is the entry module's path under a Server's mount.
const BundlePath = AssetsMount + "/testui.js"

// handleAssets serves the entry and its chunks. Hashed chunks are immutable;
// the stable entry gets a short cache so a rebuilt binary is picked up.
func (s *Server) handleAssets(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, AssetsMount+"/")
	// Only the embed build is served: not the library build under lib/, and no
	// directory listings. ServeFileFS rejects ".." in the request path.
	entry := name == "testui.js" || name == "testui.js.map"
	chunk := strings.HasPrefix(name, "chunks/") && (strings.HasSuffix(name, ".js") || strings.HasSuffix(name, ".js.map"))
	if !entry && !chunk {
		http.NotFound(w, r)
		return
	}
	if strings.HasPrefix(name, "chunks/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=300")
	}
	files := s.Assets
	if files == nil {
		files = webassets.Files("testrunner")
	}
	http.ServeFileFS(w, r, files, name)
}
