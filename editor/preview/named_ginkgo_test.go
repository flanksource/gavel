package preview

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/flanksource/gavel/pageruntime/runtimetest"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const facetV1, facetV2, linkedID = "779fe4e5-c9e1-493d-9199-96d8effc4413", "579fe4e5-c9e1-493d-9199-96d8effc4413", "679fe4e5-c9e1-493d-9199-96d8effc4413"

func canonicalTempDir() string {
	dir, err := filepath.EvalSymlinks(GinkgoT().TempDir())
	Expect(err).NotTo(HaveOccurred())
	return dir
}

func linkJSON(link RuntimeLink) map[string]string {
	return map[string]string{"id": link.ID, "library": link.Library, "checkout": link.Checkout, "build": link.Build}
}

var _ = Describe("named Facet runtimes", func() {
	It("lists installed builds with the most recently built runtime first, with their build info and links", func() {
		cache := GinkgoT().TempDir()
		GinkgoT().Setenv("FACET_CACHE_DIR", cache)
		Expect(ListNamedRuntimes(cache)).To(BeEmpty())
		checkout := canonicalTempDir()
		link := RuntimeLink{ID: "clicky-ui", Library: "@flanksource/clicky-ui", Checkout: checkout, Build: "dist/runtime/link.json"}
		runtimetest.Install(cache, runtimetest.NamedRuntime{Name: "facet", Version: "1.0.0", ID: facetV1, BuiltAt: "2026-11-15T10:00:00Z"})
		runtimetest.Install(cache, runtimetest.NamedRuntime{Name: "facet", Version: "2.0.0", ID: facetV2, BuiltAt: "2026-11-16T10:00:00Z"})
		runtimetest.Install(cache, runtimetest.NamedRuntime{Name: "facet-link", Version: "1.0.0", ID: linkedID, BuiltAt: "2026-11-17T10:00:00Z", Links: []map[string]string{linkJSON(link)}})
		installed, err := ListNamedRuntimes(cache)
		Expect(err).NotTo(HaveOccurred())
		at := func(day int) *time.Time { t := time.Date(2026, 11, day, 10, 0, 0, 0, time.UTC); return &t }
		Expect(installed).To(Equal([]InstalledRuntime{
			{Selector: "facet-link@1.0.0", ID: linkedID, Build: BuildInfo{BuiltAt: at(17)}, Links: []RuntimeLink{link}},
			{Selector: "facet@2.0.0", ID: facetV2, Build: BuildInfo{BuiltAt: at(16)}},
			{Selector: "facet@1.0.0", ID: facetV1, Build: BuildInfo{BuiltAt: at(15)}},
		}))
	})

	DescribeTable("validates a linked runtime's links", func(mutate func(link map[string]string) []map[string]string, problem string) {
		cache := GinkgoT().TempDir()
		GinkgoT().Setenv("FACET_CACHE_DIR", cache)
		link := linkJSON(RuntimeLink{ID: "facet", Library: "@flanksource/facet", Checkout: canonicalTempDir(), Build: "dist/runtime/link.json"})
		links := mutate(link)
		runtimetest.Install(cache, runtimetest.NamedRuntime{Name: "facet-link", Version: "1.0.0", ID: linkedID, BuiltAt: "2026-11-17T10:00:00Z", Links: links})
		runtime, err := OpenNamedRuntime(GinkgoT().Context(), "facet-link@1.0.0", cache)
		if problem == "" {
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(runtime.Close)
			Expect(runtime.Links).To(Equal([]RuntimeLink{{ID: links[0]["id"], Library: links[0]["library"], Checkout: links[0]["checkout"], Build: links[0]["build"]}}))
			return
		}
		Expect(err).To(MatchError(ContainSubstring(problem)))
	},
		Entry("a valid link", func(link map[string]string) []map[string]string { return []map[string]string{link} }, ""),
		Entry("a relative checkout", func(link map[string]string) []map[string]string {
			link["checkout"] = "facet"
			return []map[string]string{link}
		}, "checkout must be an absolute clean path"),
		Entry("a missing checkout", func(link map[string]string) []map[string]string {
			link["checkout"] = filepath.Join(link["checkout"], "missing")
			return []map[string]string{link}
		}, "checkout"),
		Entry("a build path escaping the checkout", func(link map[string]string) []map[string]string {
			link["build"] = "../link.json"
			return []map[string]string{link}
		}, "build must be a checkout-relative path"),
		Entry("an invalid id", func(link map[string]string) []map[string]string {
			link["id"] = "facet/ui"
			return []map[string]string{link}
		}, "invalid link id"),
		Entry("duplicate ids", func(link map[string]string) []map[string]string {
			return []map[string]string{link, link}
		}, "duplicate link id"),
	)

	It("resolves exact versions and browser packages through the Facet cache", func() {
		cache := GinkgoT().TempDir()
		GinkgoT().Setenv("FACET_CACHE_DIR", cache)
		const name, version, id = "clicky-ui", "1.2.0", "579fe4e5-c9e1-493d-9199-96d8effc4413"
		dir := filepath.Join(cache, "named-runtimes", name, version, id)
		packages := map[string]map[string]any{}
		for _, library := range []string{"@flanksource/facet", "@flanksource/clicky-ui"} {
			path := filepath.Join("node_modules", library)
			pkg := filepath.Join(dir, path)
			Expect(os.MkdirAll(filepath.Join(pkg, "dist", "runtime"), 0700)).To(Succeed())
			manifest, err := json.Marshal(map[string]string{"name": library, "version": version})
			Expect(err).NotTo(HaveOccurred())
			Expect(os.WriteFile(filepath.Join(pkg, "package.json"), manifest, 0600)).To(Succeed())
			for _, file := range []string{"importmap.json", "barrels.json"} {
				Expect(os.WriteFile(filepath.Join(pkg, "dist", "runtime", file), []byte(`{}`), 0600)).To(Succeed())
			}
			packages[library+"@"+version] = map[string]any{"name": library, "version": version, "path": filepath.ToSlash(path), "direct": true}
		}
		builtAt := time.Date(2026, 11, 15, 10, 0, 0, 0, time.UTC)
		git := BuildGit{Commit: "0123456789abcdef0123456789abcdef01234567"}
		manifest, err := json.Marshal(map[string]any{"schema": 1, "name": name, "version": version, "id": id, "browserPackages": packages, "builtAt": builtAt, "git": git})
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(filepath.Join(dir, "facet-runtime.json"), manifest, 0600)).To(Succeed())
		index := filepath.Join(cache, "named-runtimes", name, "index.json")
		Expect(os.WriteFile(index, []byte(`[{"version":"`+version+`","id":"`+id+`","builtAt":"2026-11-15T10:00:00Z"}]`), 0600)).To(Succeed())

		runtime, err := OpenNamedRuntime(GinkgoT().Context(), name+"@"+version, cache)
		Expect(err).NotTo(HaveOccurred())
		Expect(runtime.Label()).To(Equal(name + "@" + version))
		Expect(runtime.Build).To(Equal(BuildInfo{BuiltAt: &builtAt, Git: &git}))
		entries, err := os.ReadDir(filepath.Join(dir, ".leases"))
		Expect(err).NotTo(HaveOccurred())
		Expect(entries).To(HaveLen(1))
		DeferCleanup(runtime.Close)
		cacheForPreview := &Cache{Pinned: runtime}
		Expect(cacheForPreview.Package(GinkgoT().Context(), "@flanksource/facet", version)).To(Equal(filepath.Join(dir, "node_modules", "@flanksource", "facet")))
		_, err = cacheForPreview.Metadata(GinkgoT().Context(), MetadataRequest{Name: "@example/missing"})
		Expect(err).To(MatchError(ContainSubstring("absent from Facet runtime " + name + "@" + version)))
		Expect(runtime.BrowserCatalog).To(BeEmpty())
		catalog := []byte(`{"imports":{},"scopes":{},"remaps":{},"integrity":{},"versions":{"@flanksource/facet":"1.2.0"}}`)
		Expect(os.WriteFile(filepath.Join(dir, "runtime-layers.json"), append(append([]byte(`{"browserCatalog":`), catalog...), '}'), 0600)).To(Succeed())
		layered, err := OpenNamedRuntime(GinkgoT().Context(), name+"@"+version, cache)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(layered.Close)
		Expect(layered.BrowserCatalog).To(MatchJSON(catalog))
	})
})
