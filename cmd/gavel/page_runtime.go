package main

import (
	"fmt"
	"io/fs"

	editorui "github.com/flanksource/gavel/editor/ui"
	"github.com/flanksource/gavel/pageruntime"
	"github.com/flanksource/gavel/sdk/status"
)

// pageRuntimeOptions are the runtime hosts a fixture run starts for form pages
// and page exports: the page-runtime assets `gavel edit` embeds and the npm
// package cache it shares, with named runtimes resolved from dir.
func pageRuntimeOptions(dir string) (pageruntime.Options, error) {
	cache, err := status.CacheDir()
	if err != nil {
		return pageruntime.Options{}, err
	}
	assets, err := fs.Sub(editorui.Assets(), "page-runtime")
	if err != nil {
		return pageruntime.Options{}, fmt.Errorf("embedded page runtime: %w", err)
	}
	return pageruntime.Options{CacheRoot: cache, Directory: dir, Assets: assets}, nil
}
