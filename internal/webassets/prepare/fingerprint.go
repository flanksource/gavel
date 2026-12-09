package main

import (
	"crypto/sha256"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func (app frontend) fingerprint(profile string) (string, error) {
	sum := sha256.New()
	fmt.Fprintf(sum, "gavel-assets-v1 %s %s\n", app.name, profile)
	for _, argv := range [][]string{{"node", "--version"}, {"corepack", "pnpm", "--version"}} {
		command := exec.Command(argv[0], argv[1:]...)
		command.Dir = app.directory
		version, err := command.Output()
		if err != nil {
			return "", fmt.Errorf("%s %s version: %w", app.name, argv[0], err)
		}
		fmt.Fprintln(sum, strings.TrimSpace(string(version)))
	}
	inputs := append([]string{"pnpm-lock.yaml"}, app.inputs...)
	for _, config := range []string{"package.json", "pnpm-workspace.yaml", ".npmrc"} {
		if _, err := os.Stat(config); err == nil {
			inputs = append(inputs, config)
		} else if !os.IsNotExist(err) {
			return "", err
		}
	}
	if os.Getenv("CI") == "" {
		for _, sibling := range []string{"../clicky-ui/packages/ui", "../clicky-ui/packages/page-runtime"} {
			if _, err := os.Stat(sibling); err == nil {
				inputs = append(inputs, sibling)
			} else if !os.IsNotExist(err) {
				return "", err
			}
		}
	}
	for _, name := range inputs {
		if err := hashInputs(sum, name); err != nil {
			return "", err
		}
	}
	return fmt.Sprintf("%x", sum.Sum(nil)), nil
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
