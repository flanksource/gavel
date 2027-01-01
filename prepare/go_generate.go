package prepare

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/flanksource/gavel/utils"
)

type generators struct {
	commands map[string]bool
	projects []string
	corepack map[string]bool
}

// runNode reports whether a generator starts Node.js or one of its package managers itself.
func (g generators) runNode() bool {
	return slices.ContainsFunc([]string{"node", "npm", "npx", "pnpm", "pnpx", "yarn", "bun", "bunx", "corepack"}, func(name string) bool { return g.commands[name] })
}

func goGeneratorProjects(root string) (generators, error) {
	g := generators{commands: map[string]bool{}, corepack: map[string]bool{}}
	err := utils.WalkGitIgnoredBounded(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return checkGeneratorDirectory(root, path, entry.Name())
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		directive := []byte("//go:generate")
		if !bytes.Contains(data, directive) {
			return nil
		}
		for line := range bytes.Lines(data) {
			rest, ok := bytes.CutPrefix(line, directive)
			if !ok || len(rest) == 0 || (rest[0] != ' ' && rest[0] != '\t') {
				continue
			}
			fields := bytes.Fields(rest)
			if len(fields) == 0 {
				continue
			}
			cmd := string(fields[0])
			g.commands[cmd] = true
			project := filepath.Dir(path)
			if cmd == "corepack" {
				g.corepack[project] = true
			}
			if !slices.Contains(g.projects, project) {
				if _, err := os.Stat(filepath.Join(project, "package.json")); err == nil {
					g.projects = append(g.projects, project)
				} else if !os.IsNotExist(err) {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return generators{}, fmt.Errorf("find //go:generate under %s: %w", root, err)
	}
	return g, nil
}

func checkGeneratorDirectory(root, path, name string) error {
	if path == root {
		return nil
	}
	if name == "vendor" || name == "testdata" || name == "node_modules" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
		return fs.SkipDir
	}
	if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
		return fs.SkipDir
	} else if !os.IsNotExist(err) {
		return err
	}
	return nil
}
