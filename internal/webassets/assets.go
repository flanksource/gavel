package webassets

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/deps"
	"github.com/flanksource/gavel/internal/vitedev"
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
		pin := os.Getenv("GAVEL_WEB_ASSET_PIN")
		if info, statErr := os.Stat(pin); statErr == nil && info.IsDir() {
			return pinnedBundleDir(pin, release)
		}
		release, err = readPin(pin)
	case opts.Tag != "":
		release = deps.AssetRelease{Asset: deps.AssetPackage{Name: packageName, Registry: registry}}
	case release.Asset.Name == "":
		root := vitedev.CheckoutRoot()
		if root == "" {
			// Without a checkout only deps' WEB_ASSETS_BASE can supply the bundle.
			bundle, err := deps.OpenAssets(deps.AssetPackage{}, opts)
			if err != nil {
				return Bundle{}, fmt.Errorf("resolve Gavel checkout web assets: this build has no embedded assets and, built with -trimpath, cannot locate its checkout; set %s (e.g. /cache/{binary}/.bin/web-assets), GAVEL_WEB_ASSET_PIN to a checkout's .bin/web-assets, GAVEL_WEB_ASSET_DIR, or use --dev: %w", deps.WebAssetsBaseEnv, err)
			}
			return checkedBundle(bundle.Files, release)
		}
		dir := filepath.Join(root, ".bin/web-assets/dist")
		if _, err := os.Stat(dir); err == nil {
			return checkedBundle(os.DirFS(dir), release)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return Bundle{}, fmt.Errorf("inspect local web assets: %w", err)
		}
		opts.Checkout = &deps.AssetCheckoutOptions{
			Module: "github.com/flanksource/gavel", SourceDirectory: filepath.Join(root, "internal", "webassets"), Remote: "origin",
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

// pinnedBundleDir serves a local bundle pin: a bundle directory holding dist
// (a checkout's .bin/web-assets) or the dist directory itself.
func pinnedBundleDir(dir string, release deps.AssetRelease) (Bundle, error) {
	dist := filepath.Join(dir, "dist")
	if info, err := os.Stat(dist); err == nil && info.IsDir() {
		dir = dist
	} else if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return Bundle{}, fmt.Errorf("inspect web asset pin %s: %w", dir, err)
	}
	bundle, err := checkedBundle(os.DirFS(dir), release)
	if err != nil {
		return Bundle{}, fmt.Errorf("web asset pin %s: %w", dir, err)
	}
	return bundle, nil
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
