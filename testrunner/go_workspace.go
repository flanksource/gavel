package testrunner

import (
	"os"
	"path/filepath"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/processruntime"
	"golang.org/x/mod/modfile"
)

// withoutWorkspace turns the Go workspace off, unless runtime sets GOWORK itself.
func withoutWorkspace(runtime processruntime.Options) processruntime.Options {
	return processruntime.Options{Env: map[string]string{"GOWORK": "off"}}.Merge(runtime)
}

// checkWorkspace finds whether the active go.work uses the module of workDir.
// Go refuses ./... in one that it does not use, so that runs without it.
func (o *TestOrchestrator) checkWorkspace(workDir string) {
	root := findNearestGoModRoot(workDir)
	workspace := activeWorkspace(workDir)
	if root == "" || workspace == "" {
		return
	}
	uses, err := workspaceUses(workspace, root)
	if err != nil {
		logger.Warnf("Cannot tell whether a Go workspace uses %s, so its tests keep it: %v", root, err)
		return
	}
	if !uses {
		logger.Infof("%s does not use %s: its Go tests run with GOWORK=off, unless their runtime sets GOWORK", workspace, root)
		o.outsideWorkspace = true
	}
}

// activeWorkspace is the go.work that Go uses in dir, or "" for none.
func activeWorkspace(dir string) string {
	switch path := os.Getenv("GOWORK"); path {
	case "", "auto":
	case "off":
		return ""
	default:
		return path
	}
	for {
		path := filepath.Join(dir, "go.work")
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
		if filepath.Dir(dir) == dir {
			return ""
		}
		dir = filepath.Dir(dir)
	}
}

func workspaceUses(workspace, root string) (bool, error) {
	data, err := os.ReadFile(workspace)
	if err != nil {
		return false, err
	}
	work, err := modfile.ParseWork(workspace, data, nil)
	if err != nil {
		return false, err
	}
	for _, use := range work.Use {
		dir := filepath.FromSlash(use.Path)
		if !filepath.IsAbs(dir) {
			dir = filepath.Join(filepath.Dir(workspace), dir)
		}
		if sameDir(dir, root) {
			return true, nil
		}
	}
	return false, nil
}
