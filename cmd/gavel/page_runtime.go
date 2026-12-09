package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	editorui "github.com/flanksource/gavel/editor/ui"
	"github.com/flanksource/gavel/internal/vitedev"
	"github.com/flanksource/gavel/pageruntime"
	"github.com/flanksource/gavel/sdk/status"
)

// pageRuntimeOptions are the runtime hosts a fixture run starts for form pages
// and page exports: the page-runtime assets `gavel edit` embeds and the npm
// package cache it shares, with named runtimes resolved from dir.
func pageRuntimeOptions(dir string, dev bool) (pageruntime.Options, error) {
	cache, err := status.CacheDir()
	if err != nil {
		return pageruntime.Options{}, err
	}
	var assets fs.FS
	if dev {
		assets, err = devPageRuntime(testRunnerDev)
	} else {
		assets, err = fs.Sub(editorui.Assets(), "page-runtime")
	}
	if err != nil {
		return pageruntime.Options{}, fmt.Errorf("page runtime: %w", err)
	}
	return pageruntime.Options{CacheRoot: cache, Directory: dir, Assets: assets}, nil
}

func devPageRuntime(app vitedev.App) (fs.FS, error) {
	dir, err := vitedev.ResolveDir(app, "")
	if err != nil {
		return nil, err
	}
	assets := os.DirFS(filepath.Join(dir, "node_modules", "@flanksource", "page-runtime", "dist", "static"))
	if _, err := fs.Stat(assets, "sw.js"); err != nil {
		return nil, fmt.Errorf("read %s development page runtime: %w", app.Name, err)
	}
	return assets, nil
}
