// Tests a hosted repository's runtime catalog: its organization's presets in captain's database,
// the repository's own and captain's built-ins, never another organization's or serve's own.
package lifecycle_test

import (
	"os"
	"path/filepath"

	"github.com/flanksource/captain/pkg/api"
	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/captain/pkg/runtimeprofiles"
	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/todos/lifecycle"
	"github.com/google/uuid"
	g "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// captainProvider is a provider over captain's database.
type captainProvider struct {
	fakeProvider
	db *captaindb.DB
}

func (p *captainProvider) Captain() *captaindb.DB { return p.db }

var _ = g.Describe("a hosted repository's runtime catalog", func() {
	g.It("holds its organization's presets, the repository's and captain's built-ins", func(ctx g.SpecContext) {
		handle := dbtest.ForGinkgo(dbtest.Options{Name: "gavel_lifecycle_hosted_catalog"})
		db, err := captaindb.Open(ctx, captaindb.WithDSN(handle.DSN()), captaindb.WithMigrations())
		Expect(err).NotTo(HaveOccurred())
		g.DeferCleanup(func() { Expect(db.Close()).To(Succeed()) })
		org, other := uuid.NewString(), uuid.NewString()
		for namespace, name := range map[string]string{org: "org-reviewer", other: "other-reviewer", "": "serve-reviewer"} {
			_, err := db.CreateRuntimePreset(ctx, namespace, captaindb.RuntimePresetInput{
				Name: name, Scope: api.SpecLayerContext, Spec: api.RuntimePresetSpec{}, Presets: []string{},
			})
			Expect(err).NotTo(HaveOccurred())
		}
		writePreset := func(dir, name string) {
			Expect(os.MkdirAll(dir, 0o700)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(dir, name+".yaml"), []byte("name: "+name+"\nscope: context\nspec: {}\npresets: []\n"), 0o600)).To(Succeed())
		}
		config := g.GinkgoT().TempDir()
		g.GinkgoT().Setenv("XDG_CONFIG_HOME", config)
		writePreset(filepath.Join(config, "captain", "presets"), "home-reviewer")
		repo := g.GinkgoT().TempDir()
		writePreset(filepath.Join(repo, ".captain", "presets"), "repo-reviewer")

		host, err := lifecycle.NewRepositoryHost(&captainProvider{db: db}, repo, lifecycle.HostDashboard, org)
		Expect(err).NotTo(HaveOccurred())
		catalog, err := host.RuntimeCatalog(ctx)
		Expect(err).NotTo(HaveOccurred())
		presets, err := catalog.ListPresets(ctx)
		Expect(err).NotTo(HaveOccurred())
		names := map[string]runtimeprofiles.SourceKind{}
		for _, preset := range presets {
			names[preset.Name] = preset.Source.Kind
		}

		Expect(names).To(HaveKey("org-reviewer"))
		Expect(names).To(HaveKey("repo-reviewer"))
		Expect(names).NotTo(HaveKey("other-reviewer"), "another organization's")
		Expect(names).NotTo(HaveKey("serve-reviewer"), "captain's own, outside every organization")
		Expect(names).NotTo(HaveKey("home-reviewer"), "serve's own config directory")
		Expect(names).To(ContainElement(runtimeprofiles.SourceBuiltin), "captain's built-ins")
	})
})
