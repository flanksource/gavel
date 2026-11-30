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
	cache := sessions.Default.Cache
	if sessions.Pinned != "" {
		respond(w, map[string]string{"pinnedRuntime": cache.Pinned.Label()}, nil)
		return
	}
	if len(sessions.Installed) > 0 {
		respond(w, struct {
			Installed []string `json:"installed"`
		}{sessions.Installed}, nil)
		return
	}
	metadata, err := cache.Metadata(r.Context(), preview.MetadataRequest{Name: "@flanksource/facet", Refresh: r.URL.Query().Has("refresh")})
	if err != nil {
		respond(w, nil, err)
		return
	}
	cached, local := []string{}, []string{}
	for version, manifest := range metadata.Versions {
		if _, ok := cache.Local[manifest.Name]; ok {
			local = append(local, version)
			continue
		}
		hit, err := cache.Cached(manifest)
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
		Local  []string `json:"local"`
	}{metadata, cached, local}, nil)
}
