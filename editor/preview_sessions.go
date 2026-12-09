package editor

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"

	"github.com/flanksource/gavel/pageruntime"
)

// ConnectionAPIPrefix is where a runtime origin serves Server.Connections: a
// frame's CSP allows fetches only to its own origin, so the connections
// service is mounted there rather than on the editor's, for reads only
// (lookups and the read-only proxy).
const ConnectionAPIPrefix = "/api/v1"

type PreviewOptions struct {
	HostOrigin string
	CacheRoot  string
	Directory  string
	Runtime    string
}

func (s *Server) StartPreview(ctx context.Context, opts PreviewOptions) (func() error, error) {
	assets := s.RuntimeAssets
	if assets == nil {
		var err error
		assets, err = fs.Sub(s.Assets, "page-runtime")
		if err != nil {
			return nil, fmt.Errorf("browser runtime assets: %w", err)
		}
	}
	options := pageruntime.Options{
		HostOrigin: opts.HostOrigin, CacheRoot: opts.CacheRoot, Directory: opts.Directory,
		Assets: assets, Sources: http.HandlerFunc(s.Store.previewSource),
	}
	if s.Connections != nil {
		options.Routes = map[string]http.Handler{"GET " + ConnectionAPIPrefix + "/": s.Connections.Handler(ConnectionAPIPrefix, http.NotFoundHandler())}
	}
	sessions, err := pageruntime.StartSessions(ctx, options, opts.Runtime)
	if err != nil {
		return nil, err
	}
	s.previews = sessions
	return sessions.Close, nil
}

func (s *Server) selectPreview(ctx context.Context, selector string) (*pageruntime.Host, error) {
	if s.previews == nil {
		return nil, fmt.Errorf("browser runtime is not started")
	}
	return s.previews.Select(ctx, selector)
}
