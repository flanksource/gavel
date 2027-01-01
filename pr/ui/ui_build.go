package ui

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"sync"

	"github.com/flanksource/gavel/internal/webassets"
)

// devUIBuildID is the build id while `--dev` proxies the UI to Vite: there the
// served bundle is Vite's, not the embed, and the dev index.html carries the
// same constant, so a dev tab's page and hello always agree and never reload.
const devUIBuildID = "dev"

type dashboardAssets struct {
	files    fs.FS
	css      template.CSS
	inbox    bool
	id       string
	frontend BuildInfo
}

var loadDashboardAssets = sync.OnceValues(func() (*dashboardAssets, error) {
	bundle, err := webassets.Resolve()
	if err != nil {
		return nil, err
	}
	files, err := fs.Sub(bundle.Files, "pr")
	if err != nil {
		return nil, err
	}
	site, err := newDashboardAssets(files)
	if err != nil {
		return nil, err
	}
	site.frontend = BuildInfo{
		Version: bundle.Release.Asset.Version,
		Commit:  cmp.Or(bundle.Release.BundleSourceCommit, bundle.Release.SourceCommit),
	}
	return site, nil
})

func newDashboardAssets(files fs.FS) (*dashboardAssets, error) {
	entry, err := fs.ReadFile(files, "prui.js")
	if err != nil {
		return nil, fmt.Errorf("read PR UI entry: %w", err)
	}
	css, err := fs.ReadFile(files, "prui.css")
	if err != nil {
		return nil, fmt.Errorf("read PR UI stylesheet: %w", err)
	}
	hash := sha256.New()
	hash.Write(entry)
	hash.Write(css)
	// Older, independently released web bundles only have the full dashboard.
	inbox, err := fs.ReadFile(files, "inbox.js")
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("read PR inbox entry: %w", err)
	}
	hash.Write(inbox)
	return &dashboardAssets{files: files, css: template.CSS(css), inbox: len(inbox) > 0, id: hex.EncodeToString(hash.Sum(nil))[:12]}, nil
}

// PrepareAssets loads and validates the production dashboard before starting its HTTP server.
func (s *Server) PrepareAssets() error {
	var err error
	s.site, err = loadDashboardAssets()
	return err
}

// SetAssets supplies the PR frontend's files when the host owns their lifecycle.
func (s *Server) SetAssets(files fs.FS) error {
	var err error
	s.site, err = newDashboardAssets(files)
	return err
}

// uiBuild is the build id this server's /api/events hello reports.
func (s *Server) uiBuild() string {
	if s.devProxy != nil {
		return devUIBuildID
	}
	if s.site != nil {
		return s.site.id
	}
	// API-only servers can publish events without a dashboard bundle.
	return "api"
}
