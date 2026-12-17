// Tests loading the plan catalog: what each plan includes, the default plan, and every problem a
// catalog file can have, all reported at once.
package billing_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/flanksource/gavel/billing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const gib = 1 << 30

// writeCatalog writes content to a catalog file and returns its path.
func writeCatalog(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "plans.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

const plans = `
default: free
plans:
  - slug: free
    name: Free
    minutes: 15
    once: true
    storage: 20Gi
    stickySandboxes: 0
  - slug: hobby
    name: Hobby
    minutes: 200
    storage: 20Gi
    stickySandboxes: 1
`

func TestLoadReadsEachPlansAllowance(t *testing.T) {
	catalog, err := billing.Load(writeCatalog(t, plans))
	require.NoError(t, err)

	free, err := catalog.Plan("free")
	require.NoError(t, err)
	assert.Equal(t, billing.Plan{Slug: "free", Name: "Free", Minutes: 15, Once: true, Storage: "20Gi", StorageBytes: 20 * gib}, free)
	hobby, err := catalog.Plan("hobby")
	require.NoError(t, err)
	assert.Equal(t, billing.Plan{Slug: "hobby", Name: "Hobby", Minutes: 200, Storage: "20Gi", StorageBytes: 20 * gib, StickySandboxes: 1}, hobby)
	assert.Equal(t, free, catalog.DefaultPlan())
}

func TestPlanNamesTheSlugsTheCatalogHas(t *testing.T) {
	catalog, err := billing.Load(writeCatalog(t, plans))
	require.NoError(t, err)

	_, err = catalog.Plan("enterprise")
	require.ErrorIs(t, err, billing.ErrUnknownPlan)
	assert.EqualError(t, err, `unknown plan: "enterprise" is not in the plan catalog, which has free, hobby`)
}

func TestLoadReportsEveryProblemWithTheCatalog(t *testing.T) {
	for _, test := range []struct {
		name, content string
		want          []string
	}{
		{"no plans", `default: free`, []string{
			"the plan catalog has no plans",
			`default plan "free" is not one of the catalog's plans`,
		}},
		{"no default", `
plans:
  - {slug: hobby, name: Hobby, minutes: 200, storage: 20Gi}
`, []string{"the plan catalog needs a default: the plan of an organization with no subscription, Clerk's free plan"}},
		{"a default whose minutes reset", `
default: hobby
plans:
  - {slug: hobby, name: Hobby, minutes: 200, storage: 20Gi}
`, []string{`default plan "hobby" must be once: an organization with no subscription has no billing period its minutes could reset with`}},
		{"a plan's every problem", `
default: free
plans:
  - {slug: free, name: Free, minutes: 15, once: true, storage: 20Gi}
  - {slug: "", minutes: -1, storage: lots, stickySandboxes: -2}
  - {slug: free, name: Again, minutes: 10, storage: 0}
`, []string{
			"plan 2 has no slug: it must be the plan's slug in Clerk Billing",
			"plan 2 has no name",
			"plan 2's minutes must be 0 or more, got -1",
			`plan 2's storage must be a positive Kubernetes quantity such as 20Gi, got "lots"`,
			"plan 2's stickySandboxes must be 0 or more, got -2",
			`plan 3's slug "free" is plan 1's too`,
			`plan 3's storage must be a positive Kubernetes quantity such as 20Gi, got "0"`,
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := billing.Load(writeCatalog(t, test.content))
			require.Error(t, err)
			assert.Contains(t, err.Error(), "plan catalog ")
			for _, want := range test.want {
				assert.Contains(t, err.Error(), want)
			}
		})
	}
}

func TestLoadRefusesSettingsItDoesNotKnow(t *testing.T) {
	_, err := billing.Load(writeCatalog(t, `
default: free
plans:
  - {slug: free, name: Free, minute: 15, storage: 20Gi}
`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), `unknown field "minute"`)
}

func TestLoadSaysWhichFileItCouldNotRead(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.yaml")
	_, err := billing.Load(path)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "read the plan catalog "+path)
}
