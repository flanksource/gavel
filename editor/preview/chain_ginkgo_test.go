package preview

import (
	"encoding/json"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const chainID = "bd4e64afa8d7b427e558dacbe5ce83a6861c6109e9c3c9c79287acf9ffecb0ae"

type rootPackage struct {
	name, version string
	direct        bool
}

// writeRoot writes a runtime root as facet publishes it: browser packages and
// an export catalog in runtime-layers.json, and for a named build its
// facet-runtime.json.
func writeRoot(dir string, named bool, catalog map[string]string, packages ...rootPackage) {
	records := map[string]any{}
	for _, pkg := range packages {
		path := "browser-packages/" + pkg.name + "@" + pkg.version
		Expect(os.MkdirAll(filepath.Join(dir, path, "dist", "runtime"), 0700)).To(Succeed())
		writeTestJSON(filepath.Join(dir, path, "package.json"), map[string]string{"name": pkg.name, "version": pkg.version})
		for _, file := range []string{"importmap.json", "barrels.json"} {
			writeTestJSON(filepath.Join(dir, path, "dist", "runtime", file), map[string]string{})
		}
		records[pkg.name+"@"+pkg.version] = map[string]any{"name": pkg.name, "version": pkg.version, "path": path, "direct": pkg.direct}
	}
	writeTestJSON(filepath.Join(dir, "runtime-layers.json"), map[string]any{"browserPackages": records,
		"browserCatalog": map[string]any{"imports": map[string]any{}, "scopes": map[string]any{}, "remaps": map[string]any{}, "integrity": map[string]any{}, "versions": catalog}})
	if named {
		writeTestJSON(filepath.Join(dir, "facet-runtime.json"), map[string]any{"schema": 1, "name": filepath.Base(filepath.Dir(filepath.Dir(dir))), "version": filepath.Base(filepath.Dir(dir)),
			"id": filepath.Base(dir), "browserPackages": records, "builtAt": "2026-12-03T10:00:00Z", "contract": 1})
	}
}

func writeTestJSON(path string, value any) {
	data, err := json.Marshal(value)
	Expect(err).NotTo(HaveOccurred())
	Expect(os.WriteFile(path, data, 0600)).To(Succeed())
}

// testChain is a clicky-ui runtime and a facet runtime published by their
// checkouts, and the CLI's bundled runtime, which carries its own copies of
// both libraries and the export catalog.
func testChain() (RuntimeChain, map[string]string) {
	base := canonicalTempDir()
	roots := map[string]string{
		"clicky":  filepath.Join(base, "clicky", "named-runtimes", "clicky-ui", "1.3.0", linkedID),
		"facet":   filepath.Join(base, "facet", "named-runtimes", "facet", "2.0.0", facetV2),
		"bundled": filepath.Join(base, "cache", "runtimes", "bundled"),
	}
	writeRoot(roots["clicky"], true, map[string]string{}, rootPackage{clickyPackage, "1.3.0", true}, rootPackage{"clsx", "2.1.1", false})
	writeRoot(roots["facet"], true, map[string]string{}, rootPackage{facetPackage, "2.0.0", true}, rootPackage{"clsx", "2.1.1", false}, rootPackage{"d3-array", "3.2.4", false})
	writeRoot(roots["bundled"], false, map[string]string{"react": "18.3.1", facetPackage: "1.0.0", clickyPackage: "1.0.0"},
		rootPackage{facetPackage, "1.0.0", true}, rootPackage{clickyPackage, "1.0.0", true}, rootPackage{"react", "18.3.1", false})
	return RuntimeChain{ID: chainID, Label: "facet@2.0.0 + clicky-ui@1.3.0", Roots: []ChainRoot{
		{Directory: roots["clicky"], Libraries: []string{clickyPackage}},
		{Directory: roots["facet"], Libraries: []string{facetPackage}},
		{Directory: roots["bundled"], Libraries: []string{}},
	}}, roots
}

var _ = Describe("Facet runtime chains", func() {
	It("serves each library from the runtime that owns it, other packages from the first root that has them, and the bundled export catalog", func() {
		chain, roots := testChain()

		runtime, err := OpenRuntimeChain(chain)
		Expect(err).NotTo(HaveOccurred())
		leases := func(root string) int { entries, _ := os.ReadDir(filepath.Join(root, ".leases")); return len(entries) }
		opened := map[string]int{"clicky": leases(roots["clicky"]), "facet": leases(roots["facet"]), "bundled": leases(roots["bundled"])}
		Expect(runtime.Close()).To(Succeed())

		Expect(map[string]any{"label": runtime.Label(), "id": runtime.ID, "versions": runtime.Versions, "packages": runtime.Packages, "leases": opened,
			"closed": leases(roots["clicky"]) + leases(roots["facet"])}).To(Equal(map[string]any{
			"label": "facet@2.0.0", "id": chainID,
			"versions": map[string]string{facetPackage: "2.0.0", clickyPackage: "1.3.0", "react": "18.3.1"},
			"packages": map[string]map[string]string{
				clickyPackage: {"1.3.0": filepath.Join(roots["clicky"], "browser-packages", clickyPackage+"@1.3.0")},
				facetPackage:  {"2.0.0": filepath.Join(roots["facet"], "browser-packages", facetPackage+"@2.0.0")},
				"clsx":        {"2.1.1": filepath.Join(roots["clicky"], "browser-packages", "clsx@2.1.1")},
				"d3-array":    {"3.2.4": filepath.Join(roots["facet"], "browser-packages", "d3-array@3.2.4")},
				"react":       {"18.3.1": filepath.Join(roots["bundled"], "browser-packages", "react@18.3.1")},
			},
			"leases": map[string]int{"clicky": 1, "facet": 1, "bundled": 0},
			"closed": 0,
		}))
		Expect(runtime.BrowserCatalog).NotTo(BeEmpty())
	})

	It("refuses a chain in which no runtime provides a library", func() {
		chain, _ := testChain()
		chain.Roots = chain.Roots[1:2]

		_, err := OpenRuntimeChain(chain)

		Expect(err).To(MatchError("Facet runtime chain facet@2.0.0 + clicky-ui@1.3.0: no runtime in it provides @flanksource/clicky-ui"))
	})

	It("opens the bare facet selector as the chain facet runtime resolve reports", func() {
		chain, roots := testChain()
		resolved := filepath.Join(canonicalTempDir(), "chain.json")
		writeTestJSON(resolved, chain)
		bin := canonicalTempDir()
		Expect(os.WriteFile(filepath.Join(bin, "facet"), []byte("#!/bin/sh\n[ \"$*\" = \"runtime resolve --json\" ] || exit 3\ncat \"$CHAIN_JSON\"\n"), 0700)).To(Succeed())
		GinkgoT().Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
		GinkgoT().Setenv("CHAIN_JSON", resolved)
		GinkgoT().Setenv("FACET_CACHE_DIR", canonicalTempDir())

		runtime, err := OpenNamedRuntime(GinkgoT().Context(), "facet", GinkgoT().TempDir())
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(runtime.Close)

		Expect(runtime.Packages[facetPackage]).To(Equal(map[string]string{"2.0.0": filepath.Join(roots["facet"], "browser-packages", facetPackage+"@2.0.0")}))
	})

	It("does not list a single library's runtime as a runtime of its own", func() {
		cache := canonicalTempDir()
		GinkgoT().Setenv("FACET_CACHE_DIR", cache)
		root := filepath.Join(cache, "named-runtimes", "facet", "2.0.0", facetV2)
		writeRoot(root, true, map[string]string{}, rootPackage{facetPackage, "2.0.0", true})
		writeTestJSON(filepath.Join(cache, "named-runtimes", "facet", "index.json"), []map[string]string{{"version": "2.0.0", "id": facetV2, "builtAt": "2026-12-03T10:00:00Z"}})

		Expect(ListNamedRuntimes(cache)).To(BeEmpty())
	})
})
