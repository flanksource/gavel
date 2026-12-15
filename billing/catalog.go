// Package billing keeps the plans organizations subscribe to in Clerk Billing and what each
// includes: compute minutes, the disk its sticky sandboxes hold, and how many sticky sandboxes.
package billing

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"k8s.io/apimachinery/pkg/api/resource"
	"sigs.k8s.io/yaml"
)

// Plan is what one Clerk Billing plan includes. Its price lives in Clerk.
type Plan struct {
	// Slug is the plan's slug in Clerk Billing, as its webhooks and session tokens name it.
	Slug string `json:"slug"`
	Name string `json:"name"`
	// Minutes are the compute minutes the plan includes each billing period for each seat paid
	// for: a run in a 2 CPU, 8 GiB sandbox for one minute is one. With Once, they are the
	// organization's whole allowance instead, which never resets.
	Minutes int  `json:"minutes"`
	Once    bool `json:"once,omitempty"`
	// Storage is the disk the organization's sticky sandboxes may hold at once, as a Kubernetes
	// quantity such as 20Gi; StorageBytes is it in bytes.
	Storage      string `json:"storage"`
	StorageBytes int64  `json:"-"`
	// StickySandboxes is how many sticky sandboxes the organization may keep.
	StickySandboxes int `json:"stickySandboxes"`
}

// Catalog is every plan organizations may subscribe to.
type Catalog struct {
	// Default is the plan of an organization with no subscription: Clerk's free plan.
	Default string `json:"default"`
	Plans   []Plan `json:"plans"`
}

// ErrUnknownPlan reports a plan slug the catalog doesn't have.
var ErrUnknownPlan = errors.New("unknown plan")

// Load reads the catalog at path and refuses one with any problem, naming each.
func Load(path string) (Catalog, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Catalog{}, fmt.Errorf("read the plan catalog %s: %w", path, err)
	}
	var catalog Catalog
	if err := yaml.UnmarshalStrict(data, &catalog); err != nil {
		return Catalog{}, fmt.Errorf("plan catalog %s: %w", path, err)
	}
	if err := catalog.check(); err != nil {
		return Catalog{}, fmt.Errorf("plan catalog %s: %w", path, err)
	}
	return catalog, nil
}

// check reports every problem with c at once, and fills in each plan's StorageBytes.
func (c *Catalog) check() error {
	var problems []error
	add := func(format string, args ...any) { problems = append(problems, fmt.Errorf(format, args...)) }
	if len(c.Plans) == 0 {
		add("the plan catalog has no plans")
	}
	first := map[string]int{}
	for i := range c.Plans {
		plan, n := &c.Plans[i], i+1
		if plan.Slug == "" {
			add("plan %d has no slug: it must be the plan's slug in Clerk Billing", n)
		} else if earlier, ok := first[plan.Slug]; ok {
			add("plan %d's slug %q is plan %d's too", n, plan.Slug, earlier)
		} else {
			first[plan.Slug] = n
		}
		if plan.Name == "" {
			add("plan %d has no name", n)
		}
		if plan.Minutes < 0 {
			add("plan %d's minutes must be 0 or more, got %d", n, plan.Minutes)
		}
		if storage, err := resource.ParseQuantity(plan.Storage); err != nil || storage.Sign() <= 0 {
			add("plan %d's storage must be a positive Kubernetes quantity such as 20Gi, got %q", n, plan.Storage)
		} else {
			plan.StorageBytes = storage.Value()
		}
		if plan.StickySandboxes < 0 {
			add("plan %d's stickySandboxes must be 0 or more, got %d", n, plan.StickySandboxes)
		}
	}
	switch _, ok := first[c.Default]; {
	case c.Default == "":
		add("the plan catalog needs a default: the plan of an organization with no subscription, Clerk's free plan")
	case !ok:
		add("default plan %q is not one of the catalog's plans", c.Default)
	case !c.Plans[first[c.Default]-1].Once:
		add("default plan %q must be once: an organization with no subscription has no billing period its minutes could reset with", c.Default)
	}
	return errors.Join(problems...)
}

// Plan is the catalog's plan with slug.
func (c Catalog) Plan(slug string) (Plan, error) {
	slugs := make([]string, len(c.Plans))
	for i, plan := range c.Plans {
		if plan.Slug == slug {
			return plan, nil
		}
		slugs[i] = plan.Slug
	}
	return Plan{}, fmt.Errorf("%w: %q is not in the plan catalog, which has %s", ErrUnknownPlan, slug, strings.Join(slugs, ", "))
}

// DefaultPlan is the plan of an organization with no subscription.
func (c Catalog) DefaultPlan() Plan {
	plan, _ := c.Plan(c.Default)
	return plan
}
