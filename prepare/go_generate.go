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

// goGeneratorProjects reports whether the module has generators and the Node
// projects that own a generator directive in the module.
func goGeneratorProjects(root string) (bool, []string, error) {
	var found bool
	var projects []string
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
		if bytes.HasPrefix(data, []byte("//go:generate ")) || bytes.Contains(data, []byte("\n//go:generate ")) {
			found = true
			if project := filepath.Dir(path); !slices.Contains(projects, project) {
				if _, err := os.Stat(filepath.Join(project, "package.json")); err == nil {
					projects = append(projects, project)
				} else if !os.IsNotExist(err) {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return false, nil, fmt.Errorf("find //go:generate under %s: %w", root, err)
	}
	return found, projects, nil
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
