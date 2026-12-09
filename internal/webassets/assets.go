package webassets

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/deps"
)

//go:embed assets-release.json
var releaseManifest []byte

const packageName = "@flanksource/gavel-web-assets"
const registry = "https://npm.pkg.github.com"

var resolve = sync.OnceValues(load)

type Bundle struct {
	Files   fs.FS
	Release deps.AssetRelease
}

func Resolve() (Bundle, error) {
	return resolve()
}

func load() (Bundle, error) {
	if dir := os.Getenv("GAVEL_WEB_ASSET_DIR"); dir != "" {
		return checkedBundle(os.DirFS(dir), deps.AssetRelease{})
	}
	var release deps.AssetRelease
	if err := json.Unmarshal(releaseManifest, &release); err != nil {
		return Bundle{}, fmt.Errorf("read embedded web asset manifest: %w", err)
	}
	if embedded != nil {
		return checkedBundle(embedded, release)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	opts := deps.ServeOptions{Context: ctx, Output: os.Stderr, Tag: os.Getenv("GAVEL_WEB_ASSET_TAG")}
	var err error
	switch {
	case os.Getenv("GAVEL_WEB_ASSET_PIN") != "":
		if opts.Tag != "" {
			return Bundle{}, fmt.Errorf("choose GAVEL_WEB_ASSET_PIN or GAVEL_WEB_ASSET_TAG")
		}
		release, err = readPin(os.Getenv("GAVEL_WEB_ASSET_PIN"))
	case opts.Tag != "":
		release = deps.AssetRelease{Asset: deps.AssetPackage{Name: packageName, Registry: registry}}
	case release.Asset.Name == "":
		_, source, _, _ := runtime.Caller(0)
		opts.Checkout = &deps.AssetCheckoutOptions{
			Module: "github.com/flanksource/gavel", SourceDirectory: filepath.Dir(source), Remote: "origin",
		}
	}
	if err != nil {
		return Bundle{}, err
	}
	bundle, err := deps.OpenAssets(release.Asset, opts)
	if err != nil {
		if opts.Checkout != nil {
			return Bundle{}, fmt.Errorf("resolve Gavel checkout web assets; use --dev or set GAVEL_WEB_ASSET_PIN: %w", err)
		}
		return Bundle{}, fmt.Errorf("resolve Gavel web assets: %w", err)
	}
	if bundle.Release != nil {
		release = *bundle.Release
	}
	release.Asset = bundle.Pin
	logger.Infof("Gavel web assets %s (release source %s)", release.Asset.Version, release.SourceCommit)
	return checkedBundle(bundle.Files, release)
}

func readPin(path string) (deps.AssetRelease, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return deps.AssetRelease{}, err
	}
	var release deps.AssetRelease
	if err := json.Unmarshal(data, &release); err != nil {
		return deps.AssetRelease{}, fmt.Errorf("read web asset pin %s: %w", path, err)
	}
	if release.Asset.Name == "" {
		if err := json.Unmarshal(data, &release.Asset); err != nil {
			return deps.AssetRelease{}, fmt.Errorf("read web asset pin %s: %w", path, err)
		}
	}
	return release, nil
}

func checkedBundle(files fs.FS, release deps.AssetRelease) (Bundle, error) {
	for _, path := range []string{"pr/prui.js", "pr/prui.css", "testrunner/testui.js", "editor/index.html", "editor/page-runtime/sw.js"} {
		if _, err := fs.Stat(files, path); err != nil {
			return Bundle{}, fmt.Errorf("verify Gavel web asset %s: %w", path, err)
		}
	}
	return Bundle{Files: files, Release: release}, nil
}

// Files returns a lazy view so headless features can register optional routes without fetching UI files.
func Files(dir string) fs.FS { return frontendFS{dir: dir} }

type frontendFS struct{ dir string }

func (frontend frontendFS) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	bundle, err := Resolve()
	if err != nil {
		return nil, err
	}
	files, err := fs.Sub(bundle.Files, frontend.dir)
	if err != nil {
		return nil, err
	}
	return files.Open(name)
}
