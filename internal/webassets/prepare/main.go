// Command prepare builds the independent Vite bundles for Gavel releases.
package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/flanksource/gavel/internal/safefs"
	"github.com/gofrs/flock"
)

type frontend struct {
	name, directory, task string
	inputs                []string
	entries               []string
}

var frontends = []frontend{
	{"testrunner", "testrunner/ui", "test-ui", []string{"testrunner/ui"}, []string{"testui.js"}},
	{"pr", "pr/ui", "pr-ui", []string{"pr/ui", "testrunner/ui", "extension"}, []string{"prui.js", "prui.css", "review/web.html", "review/bookmarklet.js", "review/gavel-extension.zip"}},
	{"editor", "editor/ui", "editor-ui", []string{"editor/ui", "testrunner/ui/vite.clicky.ts"}, []string{"index.html", "page-runtime/sw.js"}},
}

type options struct {
	output, previous, profile, localClicky string
}

func main() {
	var opts options
	flag.StringVar(&opts.output, "out", ".bin/web-assets", "output tree with dist and input fingerprints")
	flag.StringVar(&opts.previous, "previous", "", "previous verified tree with dist and input fingerprints")
	flag.StringVar(&opts.profile, "profile", "production", "production or debug")
	flag.StringVar(&opts.localClicky, "local-clicky", "", "clicky-ui sibling package directory to build against instead of the published package")
	flag.Parse()
	if err := prepare(opts); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func prepare(opts options) error {
	if opts.profile != "production" && opts.profile != "debug" {
		return fmt.Errorf("unknown Gavel asset build profile %q", opts.profile)
	}
	if opts.localClicky != "" {
		dir, err := filepath.Abs(opts.localClicky)
		if err != nil {
			return fmt.Errorf("resolve local clicky-ui %s: %w", opts.localClicky, err)
		}
		opts.localClicky = dir
	}
	previous := cmp.Or(opts.previous, opts.output)
	if err := os.MkdirAll(filepath.Dir(opts.output), 0o755); err != nil {
		return err
	}
	lock := flock.New(filepath.Join(filepath.Dir(opts.output), ".web-assets.lock"))
	if err := lock.Lock(); err != nil {
		return fmt.Errorf("lock frontend build: %w", err)
	}
	defer lock.Close() //nolint:errcheck
	if _, err := os.Stat(opts.output); err == nil {
		if _, err := readFingerprints(opts.output, true); err != nil {
			return fmt.Errorf("cannot replace an unmanaged asset directory %s: %w", opts.output, err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	last, err := readFingerprints(previous, opts.previous != "")
	if err != nil {
		return err
	}
	stage, err := os.MkdirTemp(filepath.Dir(opts.output), ".assets-")
	if err != nil {
		return err
	}
	defer func() {
		_ = safefs.SafeRemove(stage, safefs.RemoveContext{AllowedRoot: filepath.Dir(opts.output)})
	}()
	inputs := make(map[string]string, len(frontends))
	for _, app := range frontends {
		key, err := app.fingerprint(opts.profile, opts.localClicky)
		if err != nil {
			return err
		}
		inputs[app.name] = key
		destination := filepath.Join(stage, "dist", app.name)
		if err := app.prepare(prepareOptions{
			destination: destination,
			previous:    filepath.Join(previous, "dist", app.name),
			reuse:       last[app.name] == key,
			profile:     opts.profile,
			localClicky: opts.localClicky,
		}); err != nil {
			return err
		}
	}
	data, err := json.MarshalIndent(inputs, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(stage, "inputs.json"), data, 0o644); err != nil {
		return err
	}
	return replaceTree(stage, opts.output)
}

func readFingerprints(dir string, required bool) (map[string]string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "inputs.json"))
	if errors.Is(err, fs.ErrNotExist) && !required {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var inputs map[string]string
	if err := json.Unmarshal(data, &inputs); err != nil {
		return nil, fmt.Errorf("read web asset fingerprints: %w", err)
	}
	return inputs, nil
}

type prepareOptions struct {
	destination, previous, profile, localClicky string
	reuse                                       bool
}

func (app frontend) prepare(opts prepareOptions) error {
	destination, profile := opts.destination, opts.profile
	if err := os.MkdirAll(destination, 0o755); err != nil {
		return err
	}
	source := opts.previous
	if !opts.reuse {
		command := app.buildCommand(profile, opts.localClicky)
		command.Stdout, command.Stderr = os.Stdout, os.Stderr
		if err := command.Run(); err != nil {
			return fmt.Errorf("build %s web assets: %w", app.name, err)
		}
		source = filepath.Join(app.directory, "dist")
	} else {
		fmt.Printf("Reuse %s web assets\n", app.name)
	}
	for _, entry := range app.entries {
		if _, err := os.Stat(filepath.Join(source, entry)); err != nil {
			return fmt.Errorf("verify %s asset %s: %w", app.name, entry, err)
		}
	}
	return os.CopyFS(destination, buildFiles{FS: os.DirFS(source), debug: profile == "debug"})
}

// buildCommand resolves dependencies as CI does; a local clicky-ui sibling is
// the one exception, handed to vite.clicky.ts explicitly.
func (app frontend) buildCommand(profile, localClicky string) *exec.Cmd {
	command := exec.Command("task", "--force", app.task, "UI_PROFILE="+profile)
	command.Env = append(command.Environ(), "CI=true")
	if localClicky != "" {
		command.Env = append(command.Env, "GAVEL_UI_LOCAL_CLICKY="+localClicky)
	}
	return command
}

type buildFiles struct {
	fs.FS
	debug bool
}

func (files buildFiles) ReadDir(name string) ([]fs.DirEntry, error) {
	entries, err := fs.ReadDir(files.FS, name)
	if err != nil {
		return nil, err
	}
	result := entries[:0]
	for _, entry := range entries {
		if name == "." && entry.Name() == "lib" || !files.debug && strings.HasSuffix(entry.Name(), ".map") {
			continue
		}
		result = append(result, entry)
	}
	return result, nil
}

func replaceTree(stage, target string) error {
	backup, err := os.MkdirTemp(filepath.Dir(target), ".previous-assets-")
	if err != nil {
		return err
	}
	old := filepath.Join(backup, "tree")
	if err := os.Rename(target, old); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return errors.Join(err, os.Remove(backup))
	}
	if err := os.Rename(stage, target); err != nil {
		if restore := os.Rename(old, target); restore != nil && !errors.Is(restore, fs.ErrNotExist) {
			return errors.Join(err, fmt.Errorf("restore previous web assets from %s: %w", old, restore))
		}
		return errors.Join(err, os.Remove(backup))
	}
	return safefs.SafeRemove(backup, safefs.RemoveContext{AllowedRoot: filepath.Dir(target)})
}
