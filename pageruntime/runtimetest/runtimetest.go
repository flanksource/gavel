// Package runtimetest installs named Facet runtimes for page-runtime host tests.
package runtimetest

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/onsi/gomega"
)

// NamedRuntime describes a named runtime build to install.
type NamedRuntime struct {
	Name, Version, ID, BuiltAt string
	// Git, when set, is recorded as the build's git state.
	Git map[string]any
}

// Install writes runtime into the FACET_CACHE_DIR-style cache: a build whose
// facet and clicky-ui packages are at the runtime's version.
func Install(cache string, runtime NamedRuntime) {
	root := filepath.Join(cache, "named-runtimes", runtime.Name)
	build := filepath.Join(root, runtime.Version, runtime.ID)
	packages := map[string]any{}
	for _, name := range []string{"@flanksource/facet", "@flanksource/clicky-ui"} {
		path := filepath.Join("node_modules", name)
		pkg := filepath.Join(build, path)
		dist := filepath.Join(pkg, "dist", "runtime")
		gomega.Expect(os.MkdirAll(dist, 0700)).To(gomega.Succeed())
		writeJSON(filepath.Join(pkg, "package.json"), map[string]string{"name": name, "version": runtime.Version})
		for _, file := range []string{"importmap.json", "barrels.json"} {
			writeJSON(filepath.Join(dist, file), map[string]string{})
		}
		packages[name+"@"+runtime.Version] = map[string]any{"name": name, "version": runtime.Version, "path": filepath.ToSlash(path), "direct": true}
	}
	manifest := map[string]any{"name": runtime.Name, "version": runtime.Version, "id": runtime.ID, "schema": 1, "browserPackages": packages, "builtAt": runtime.BuiltAt}
	if runtime.Git != nil {
		manifest["git"] = runtime.Git
	}
	writeJSON(filepath.Join(build, "facet-runtime.json"), manifest)
	writeJSON(filepath.Join(root, "index.json"), []map[string]string{{"version": runtime.Version, "id": runtime.ID, "builtAt": runtime.BuiltAt}})
}

func writeJSON(path string, value any) {
	data, err := json.Marshal(value)
	gomega.Expect(err).NotTo(gomega.HaveOccurred())
	gomega.Expect(os.WriteFile(path, data, 0600)).To(gomega.Succeed())
}
