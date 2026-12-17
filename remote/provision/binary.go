package provision

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	clickytask "github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/utils"
	"golang.org/x/mod/modfile"
)

// GavelModule is the module path that marks a gavel checkout.
const GavelModule = "github.com/flanksource/gavel"

// DefaultReleaseBaseURL is where release assets are downloaded from: <base>/<tag>/<asset>.
const DefaultReleaseBaseURL = "https://github.com/flanksource/gavel/releases/download"

// Binary sources, in order of preference.
const (
	SourceFlag     = "binary"
	SourceCheckout = "checkout"
	SourceRelease  = "release"
)

// ErrDevBuild is returned when no binary can be chosen for a dev build of gavel.
var ErrDevBuild = errors.New("local gavel is a dev build; run from a gavel checkout to build, or pass --version")

// BinaryOptions chooses the gavel binary uploaded to a runner.
type BinaryOptions struct {
	Binary       string // --binary: used as is
	Version      string // --version: the release tag to download
	LocalVersion string // the client's own version, the release tag when Version is empty
	WorkDir      string // where checkout detection starts
	CacheDir     string // downloads land in <CacheDir>/<tag>/<os>_<arch>/gavel
	BaseURL      string // release base URL
	HTTPClient   *http.Client
	Runner       Runner // runs make for checkout builds
	// Task shows the build's output, the download's progress and each phase.
	Task   *clickytask.Task
	DryRun bool
}

// Binary is the obtained runner binary.
type Binary struct {
	Path   string `json:"path"`
	Source string `json:"source"`
	Tag    string `json:"tag,omitempty"` // the release tag, for SourceRelease
	URL    string `json:"url,omitempty"` // the release asset URL, for SourceRelease
	// Cached is a release already downloaded by an earlier run.
	Cached bool `json:"cached,omitempty"`
}

// Obtain returns the gavel binary for platform: --binary, else a cross-build
// of the gavel checkout around WorkDir, else the release download.
func Obtain(ctx context.Context, platform Platform, opts BinaryOptions) (Binary, error) {
	if opts.Task == nil {
		return Binary{}, errors.New("obtain the runner binary: BinaryOptions.Task is required")
	}
	if opts.Binary != "" {
		return Binary{Path: opts.Binary, Source: SourceFlag}, requireFile(opts.Binary, opts.DryRun)
	}
	root, err := GavelCheckout(opts.WorkDir)
	if err != nil {
		return Binary{}, err
	}
	if root != "" {
		return buildCheckout(ctx, root, platform, opts)
	}
	tag, err := releaseTag(opts.Version, opts.LocalVersion)
	if err != nil {
		return Binary{}, err
	}
	return downloadRelease(ctx, tag, platform, opts)
}

func requireFile(path string, dryRun bool) error {
	if dryRun {
		return nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("runner binary: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("runner binary %s is not a regular file", path)
	}
	return nil
}

// GavelCheckout returns the git root around dir when its go.mod is the gavel
// module, or "" when dir is not inside a gavel checkout.
func GavelCheckout(dir string) (string, error) {
	if dir == "" {
		return "", errors.New("checkout detection: work dir is required")
	}
	root := utils.FindGitRoot(dir)
	if root == "" {
		return "", nil
	}
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("checkout detection: %w", err)
	}
	if modfile.ModulePath(data) != GavelModule {
		return "", nil
	}
	return root, nil
}

func buildCheckout(ctx context.Context, root string, platform Platform, opts BinaryOptions) (Binary, error) {
	opts.Task.SetDescription("build gavel for " + platform.OS + "/" + platform.Arch)
	args := []string{"-C", root, "build-cross", "GOOS=" + platform.OS, "GOARCH=" + platform.Arch}
	if _, err := opts.Runner.Run(ctx, Command{Name: "make", Args: args, Output: runnerapi.ToolOutputFrom(ctx)}); err != nil {
		return Binary{}, fmt.Errorf("build gavel for %s/%s: %w", platform.OS, platform.Arch, err)
	}
	path := filepath.Join(root, ".bin", "gavel_"+platform.OS+"_"+platform.Arch)
	return Binary{Path: path, Source: SourceCheckout}, requireFile(path, opts.DryRun)
}

var releaseVersion = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

// IsReleaseVersion reports whether version is a release tag (vX.Y.Z). A
// `git describe` past a tag (vX.Y.Z-N-gHASH[-dirty]), a bare hash and "dev"
// are dev builds.
func IsReleaseVersion(version string) bool {
	return releaseVersion.MatchString(version)
}

func releaseTag(version, localVersion string) (string, error) {
	if version != "" {
		return version, nil
	}
	if !IsReleaseVersion(localVersion) {
		return "", fmt.Errorf("%w (local version %q)", ErrDevBuild, localVersion)
	}
	return localVersion, nil
}

func downloadRelease(ctx context.Context, tag string, platform Platform, opts BinaryOptions) (Binary, error) {
	asset := "gavel_" + platform.OS + "_" + platform.Arch + ".tar.gz"
	base := strings.TrimSuffix(opts.BaseURL, "/") + "/" + tag + "/"
	bin := Binary{Source: SourceRelease, Tag: tag, URL: base + asset, Path: filepath.Join(opts.CacheDir, tag, platform.OS+"_"+platform.Arch, "gavel")}
	if opts.DryRun {
		return bin, nil
	}
	if _, err := os.Stat(bin.Path); err == nil {
		bin.Cached = true
		return bin, nil
	}
	opts.Task.SetDescription("download checksums.txt")
	sums, err := fetch(ctx, opts.HTTPClient, base+"checksums.txt", nil)
	if err != nil {
		return Binary{}, err
	}
	want, err := checksumFor(string(sums), asset)
	if err != nil {
		return Binary{}, err
	}
	opts.Task.SetDescription("download " + asset)
	archive, err := fetch(ctx, opts.HTTPClient, bin.URL, opts.Task)
	if err != nil {
		return Binary{}, err
	}
	opts.Task.SetDescription("verify the sha256 of " + asset)
	if got := sha256.Sum256(archive); hex.EncodeToString(got[:]) != want {
		return Binary{}, fmt.Errorf("checksum mismatch for %s: checksums.txt has %s, downloaded %s", bin.URL, want, hex.EncodeToString(got[:]))
	}
	opts.Task.SetDescription("extract gavel from " + asset)
	return bin, extractGavel(archive, bin.Path)
}

// fetch downloads url; with a progress task and a known Content-Length it
// shows the bytes read against it.
func fetch(ctx context.Context, client *http.Client, url string, progress *clickytask.Task) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download %s: %s", url, resp.Status)
	}
	var reader io.Reader = resp.Body
	if progress != nil && resp.ContentLength > 0 {
		reader = &progressReader{reader: resp.Body, total: resp.ContentLength, task: progress}
	}
	body, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("download %s: %w", url, err)
	}
	return body, nil
}

// progressReader shows the bytes read through it against total on task.
type progressReader struct {
	reader      io.Reader
	read, total int64
	task        *clickytask.Task
}

func (r *progressReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.read += int64(n)
	r.task.SetProgress(int(r.read), int(r.total))
	return n, err
}

// checksumFor finds asset's sha256 in sha256sum-format checksums.
func checksumFor(sums, asset string) (string, error) {
	for _, line := range strings.Split(sums, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == asset {
			return strings.ToLower(fields[0]), nil
		}
	}
	return "", fmt.Errorf("checksums.txt has no entry for %s", asset)
}

// extractGavel writes the archive's single `gavel` entry to dest; any other
// entry, including one that would escape the directory, is an error.
func extractGavel(archive []byte, dest string) error {
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return fmt.Errorf("release archive: %w", err)
	}
	defer gz.Close()
	reader := tar.NewReader(gz)
	var body []byte
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return fmt.Errorf("release archive: %w", err)
		}
		if name := strings.TrimPrefix(header.Name, "./"); name != "gavel" || header.Typeflag != tar.TypeReg || body != nil {
			return fmt.Errorf("release archive: unexpected entry %q (want a single regular file named gavel)", header.Name)
		}
		if body, err = io.ReadAll(reader); err != nil {
			return fmt.Errorf("release archive: %w", err)
		}
	}
	if body == nil {
		return errors.New("release archive has no gavel entry")
	}
	return writeExecutable(dest, body)
}

func writeExecutable(dest string, body []byte) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp := dest + ".tmp"
	if err := os.WriteFile(tmp, body, 0o755); err != nil {
		return err
	}
	return os.Rename(tmp, dest)
}
