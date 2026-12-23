package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

func (app frontend) fingerprint(profile, localClicky string) (string, error) {
	sum := sha256.New()
	if localClicky == "" {
		fmt.Fprintf(sum, "gavel-assets-v2 published %s %s\n", app.name, profile)
	} else {
		fmt.Fprintf(sum, "gavel-assets-v2 local-clicky %s %s %s\n", app.name, profile, localClicky)
	}
	for _, argv := range [][]string{{"node", "--version"}, {"corepack", "pnpm", "--version"}} {
		command := exec.Command(argv[0], argv[1:]...)
		command.Dir = app.directory
		version, err := command.Output()
		if err != nil {
			return "", fmt.Errorf("%s %s version: %w", app.name, argv[0], err)
		}
		fmt.Fprintln(sum, strings.TrimSpace(string(version)))
	}
	inputs := append([]string{"Taskfile.yaml", "pnpm-lock.yaml"}, app.inputs...)
	for _, config := range []string{"package.json", "pnpm-workspace.yaml", ".npmrc"} {
		if _, err := os.Stat(config); err == nil {
			inputs = append(inputs, config)
		} else if !os.IsNotExist(err) {
			return "", err
		}
	}
	if localClicky != "" {
		sibling, err := localClickyInputs(localClicky)
		if err != nil {
			return "", err
		}
		inputs = append(inputs, sibling...)
	}
	for _, name := range inputs {
		if err := hashInputs(sum, name); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%x", sum.Sum(nil)), nil
}

// localClickyInputs lists what a frontend built against the clicky-ui sibling
// reads from it: Vite aliases its source and takes its stylesheets from the
// built dist/ its package.json exports name (see testrunner/ui/vite.clicky.ts).
func localClickyInputs(dir string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return nil, fmt.Errorf("read local clicky-ui manifest: %w", err)
	}
	var manifest struct {
		Exports map[string]json.RawMessage `json:"exports"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("parse local clicky-ui manifest %s: %w", filepath.Join(dir, "package.json"), err)
	}
	var styles []string
	for _, target := range manifest.Exports {
		var file string
		if json.Unmarshal(target, &file) == nil && strings.HasSuffix(file, ".css") {
			styles = append(styles, filepath.Join(dir, file))
		}
	}
	slices.Sort(styles)
	for _, style := range styles {
		if _, err := os.Stat(style); err != nil {
			return nil, fmt.Errorf("local clicky-ui stylesheet %s is missing; build the sibling first (task clicky-ui:build): %w", style, err)
		}
	}
	return append([]string{filepath.Join(dir, "src"), filepath.Join(dir, "package.json")}, styles...), nil
}

func hashInputs(sum hash.Hash, path string) error {
	return filepath.WalkDir(path, func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch entry.Name() {
			case "node_modules", "dist", "coverage", "test-results", "playwright-report", ".vite", ".git", ".tmp":
				return fs.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() || filepath.Ext(name) == ".go" || entry.Name() == ".DS_Store" ||
			strings.HasSuffix(name, ".tsbuildinfo") || strings.HasSuffix(name, ".test.ts") || strings.HasSuffix(name, ".test.tsx") {
			return nil
		}
		file, err := os.Open(name)
		if err != nil {
			return err
		}
		defer file.Close() //nolint:errcheck
		content := sha256.New()
		if _, err := io.Copy(content, file); err != nil {
			return err
		}
		fmt.Fprintf(sum, "%q %x\n", filepath.ToSlash(name), content.Sum(nil))
		return nil
	})
}
