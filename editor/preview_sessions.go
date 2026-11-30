package editor

import (
	"context"
	"fmt"
	"io/fs"
	"net/http"

	"github.com/flanksource/gavel/pageruntime"
)

type PreviewOptions struct {
	HostOrigin string
	CacheRoot  string
	Directory  string
	Runtime    string
}

func (s *Server) StartPreview(ctx context.Context, opts PreviewOptions) (func() error, error) {
	assets := s.PreviewAssets
	if assets == nil {
		var err error
		if assets, err = fs.Sub(s.Assets, "page-runtime"); err != nil {
			return nil, fmt.Errorf("embedded browser runtime missing: %w", err)
		}
	}
	sessions, err := pageruntime.StartSessions(ctx, pageruntime.Options{
		HostOrigin: opts.HostOrigin, CacheRoot: opts.CacheRoot, Directory: opts.Directory,
		Local: s.PreviewLocal, Assets: assets, Sources: http.HandlerFunc(s.Store.previewSource),
	}, opts.Runtime)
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
