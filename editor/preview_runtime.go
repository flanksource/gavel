package editor

import (
	"fmt"
	"net/http"

	"github.com/flanksource/gavel/editor/preview"
)

func (s *Server) previewCatalog(w http.ResponseWriter, r *http.Request) {
	sessions := s.previews
	if sessions == nil {
		respond(w, nil, fmt.Errorf("browser runtime is not started"))
		return
	}
	if sessions.Pinned != "" {
		respond(w, map[string]string{"pinnedRuntime": sessions.Default.Cache.Pinned.Label()}, nil)
		return
	}
	installed, err := sessions.Installed()
	if err != nil {
		respond(w, nil, err)
		return
	}
	if len(installed) > 0 {
		respond(w, struct {
			Installed []preview.InstalledRuntime `json:"installed"`
		}{installed}, nil)
		return
	}
	host, err := sessions.Select(r.Context(), "")
	if err != nil {
		respond(w, nil, err)
		return
	}
	metadata, err := host.Cache.Metadata(r.Context(), preview.MetadataRequest{Name: "@flanksource/facet", Refresh: r.URL.Query().Has("refresh")})
	if err != nil {
		respond(w, nil, err)
		return
	}
	cached := []string{}
	for version, manifest := range metadata.Versions {
		hit, err := host.Cache.Cached(manifest)
		if err != nil {
			respond(w, nil, err)
			return
		}
		if hit {
			cached = append(cached, version)
		}
	}
	respond(w, struct {
		preview.Metadata
		Cached []string `json:"cached"`
	}{metadata, cached}, nil)
}
