// Package vitedev locates Gavel's Vite projects and recognizes an app already running.
package vitedev

import (
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/flanksource/gavel/internal/httpx"
)

// App is one UI with a Vite dev server.
type App struct {
	// Name names the UI in logs and errors.
	Name string
	// Dir is the UI's source directory, relative to the gavel repo root.
	Dir string
	// Port is the dev server's port, pinned by server.strictPort in the UI's
	// vite.config.ts.
	Port int
	// Entry is the module script the UI's index.html loads; finding it in the
	// page confirms the server on Port is this UI and not another process.
	Entry string
}

// URL is where the app's dev server listens.
func (a App) URL() string { return "http://" + a.host() }

func (a App) host() string { return fmt.Sprintf("localhost:%d", a.Port) }

// ResolveDir locates the app's source directory: override against the cwd
// first, then the app's Dir under the gavel repo root found by walking up
// from the cwd, then under the gavel checkout this binary was built from, so
// `--dev` run from another repo (a fixture's) still serves the local gavel and
// its sibling clicky-ui source. Dev mode only makes sense from a source
// checkout, so a missing directory is an error.
func ResolveDir(app App, override string) (string, error) {
	if override != "" {
		if abs, err := filepath.Abs(override); err == nil && IsSourceDir(abs) {
			return abs, nil
		}
	}
	for _, root := range []string{findGavelRoot(), buildCheckoutRoot()} {
		if root == "" {
			continue
		}
		if dir := filepath.Join(root, filepath.FromSlash(app.Dir)); IsSourceDir(dir) {
			return dir, nil
		}
	}
	where := app.Dir
	if override != "" {
		where, _ = filepath.Abs(override)
	}
	return "", fmt.Errorf("--dev: %s source not found at %s (run from the gavel repo, build gavel from a source checkout, or pass the source dir)", app.Name, where)
}

// CheckoutRoot prefers the current Gavel checkout over the one used to build the binary.
func CheckoutRoot() string {
	if root := findGavelRoot(); root != "" {
		return root
	}
	return buildCheckoutRoot()
}

// buildCheckoutRoot is the gavel checkout this binary was compiled from, read
// from this file's compile-time path; "" for a -trimpath build or when that
// checkout is gone.
func buildCheckoutRoot() string {
	_, file, _, ok := runtime.Caller(0)
	if !ok || !filepath.IsAbs(file) {
		return ""
	}
	root := filepath.Dir(filepath.Dir(filepath.Dir(file)))
	if !isGavelRoot(root) {
		return ""
	}
	return root
}

func isGavelRoot(dir string) bool {
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	return err == nil && strings.Contains(string(data), "module github.com/flanksource/gavel\n")
}

// IsSourceDir reports whether path is a Vite app's source: it has both a
// package.json and a vite.config.ts.
func IsSourceDir(path string) bool {
	for _, f := range []string{"package.json", "vite.config.ts"} {
		if _, err := os.Stat(filepath.Join(path, f)); err != nil {
			return false
		}
	}
	return true
}

// findGavelRoot walks up from the cwd to the directory whose go.mod declares
// the gavel module, returning "" if none is found.
func findGavelRoot() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	for {
		if isGavelRoot(dir) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// Existing returns the URL when the configured port already serves this UI.
func Existing(app App) (string, error) {
	if !portOccupied(app.host()) {
		return "", nil
	}
	if Serving(app) {
		return app.URL(), nil
	}
	return "", fmt.Errorf("%s is in use but is not the %s Vite dev server — free the port and retry", app.host(), app.Name)
}

func portOccupied(host string) bool {
	conn, err := net.DialTimeout("tcp", host, 500*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

// Serving reports whether app.URL() answers with a page that loads the app's
// entry, so a stray HTTP server on the port is not mistaken for it.
func Serving(app App) bool {
	resp, err := httpx.Client(time.Second).Get(app.URL())
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if err != nil {
		return false
	}
	return strings.Contains(string(body), app.Entry)
}
