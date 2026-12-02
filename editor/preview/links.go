package preview

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var linkID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// RuntimeLink is a developer library link of a linked Facet runtime
// (`facet runtime install <checkout> --link`): the runtime origin serves
// Checkout at /links/{ID}/, and Build is its link manifest inside Checkout.
type RuntimeLink struct {
	ID       string `json:"id"`
	Library  string `json:"library"`
	Checkout string `json:"checkout"`
	Build    string `json:"build"`
}

// Link is the runtime's link with id.
func (r *NamedRuntime) Link(id string) (RuntimeLink, bool) {
	for _, link := range r.Links {
		if link.ID == id {
			return link, true
		}
	}
	return RuntimeLink{}, false
}

func validateLinks(links []RuntimeLink) error {
	ids := map[string]bool{}
	for _, link := range links {
		switch {
		case !linkID.MatchString(link.ID):
			return fmt.Errorf("invalid link id %q", link.ID)
		case ids[link.ID]:
			return fmt.Errorf("duplicate link id %q", link.ID)
		case !packageName.MatchString(link.Library):
			return fmt.Errorf("link %s: invalid library %q", link.ID, link.Library)
		case !filepath.IsAbs(link.Checkout) || filepath.Clean(link.Checkout) != link.Checkout:
			return fmt.Errorf("link %s: checkout must be an absolute clean path, got %q", link.ID, link.Checkout)
		case !fs.ValidPath(link.Build) || link.Build == "." || strings.Contains(link.Build, `\`):
			return fmt.Errorf("link %s: build must be a checkout-relative path, got %q", link.ID, link.Build)
		}
		ids[link.ID] = true
	}
	return nil
}

func checkLinkCheckouts(links []RuntimeLink) error {
	for _, link := range links {
		if err := checkRuntimeDirectory(link.Checkout); err != nil {
			return fmt.Errorf("link %s checkout: %w", link.ID, err)
		}
		info, err := os.Stat(link.Checkout)
		if err != nil {
			return fmt.Errorf("link %s checkout: %w", link.ID, err)
		}
		if !info.IsDir() {
			return fmt.Errorf("link %s checkout %s is not a directory", link.ID, link.Checkout)
		}
	}
	return nil
}
