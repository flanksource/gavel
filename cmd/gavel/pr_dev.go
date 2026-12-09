package main

import (
	"context"
	"fmt"
	"net/http"
	"os"

	"github.com/flanksource/deps"
	"github.com/flanksource/gavel/internal/vitedev"
)

// The UIs `--dev` serves from their Vite dev servers. Each port is pinned by
// server.strictPort in the UI's vite.config.ts, away from Vite's default 5173
// and the clicky-ui playground's 5274.
var (
	prDashboardDev = vitedev.App{Name: "PR dashboard", Dir: "pr/ui", Port: 5273, Entry: "/src/index.tsx"}
	testRunnerDev  = vitedev.App{Name: "test-runner UI", Dir: "testrunner/ui", Port: 5275, Entry: "/src/index.tsx"}
	editorDev      = vitedev.App{Name: "editor", Dir: "editor/ui", Port: 5276, Entry: "/src/index.tsx"}
)

// devProxy is the proxy a `--dev` server puts in front of app: it finds the
// app's source (override first), reuses or starts its Vite dev server, and
// proxies to it.
func devProxy(ctx context.Context, app vitedev.App, override string) (http.Handler, error) {
	dir, err := vitedev.ResolveDir(app, override)
	if err != nil {
		return nil, err
	}
	upstream, err := vitedev.Existing(app)
	if err != nil {
		return nil, err
	}
	handler, err := deps.Serve(deps.AssetPackage{}, deps.ServeOptions{
		Context: ctx, Dev: true, Directory: dir, ViteURL: upstream, Output: os.Stderr,
	})
	if err != nil {
		return nil, fmt.Errorf("start %s development UI: %w", app.Name, err)
	}
	return handler, nil
}
