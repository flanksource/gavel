package workspace

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

// MaxLinks bounds the linked checkouts of one workspace.
const MaxLinks = 32

// CommitPattern matches a full lowercase SHA-1 or SHA-256 commit ID.
var CommitPattern = regexp.MustCompile("^[0-9a-f]{40}([0-9a-f]{24})?$")

// sandboxRoot are the top-level entries of a job's root filesystem that a
// link must never shadow.
var sandboxRoot = []string{"workspace", "cache", "home", "pool", "run", "tmp", "proc", "dev", "etc", "usr", "bin", "sbin", "lib", "lib64", "opt"}

const maxLinkDepth = 8

// ValidateLinks checks each link is a clean ../<dir> sibling of src (never src
// itself or a sandbox entry) at a full commit, with no path equal to or nested
// in another. Repository names are the caller's to validate.
func ValidateLinks(links []Link) error {
	if len(links) > MaxLinks {
		return fmt.Errorf("at most %d links", MaxLinks)
	}
	for _, l := range links {
		if _, err := LinkPath(l.Path); err != nil {
			return err
		}
		if !CommitPattern.MatchString(l.SHA) {
			return fmt.Errorf("link %s: want a full commit, got %q", l.Path, l.SHA)
		}
	}
	return CheckLinks(LinkPaths(links))
}

// LinkPath is the link's location relative to the job root, where src is.
func LinkPath(p string) (string, error) {
	rel, ok := strings.CutPrefix(p, "../")
	if !ok || path.Clean(p) != p || rel == "src" {
		return "", fmt.Errorf("link path %q must be a clean ../<dir> beside src", p)
	}
	return rel, CheckLinks([]string{rel})
}

// LinkPaths assumes validated links.
func LinkPaths(links []Link) []string {
	paths := make([]string, len(links))
	for i, l := range links {
		paths[i] = strings.TrimPrefix(l.Path, "../")
	}
	return paths
}

// CheckLinks validates link paths relative to the job root: visible names of
// at most maxLinkDepth components, outside the sandbox's own entries, with no
// path equal to or nested in another.
func CheckLinks(links []string) error {
	for i, link := range links {
		parts := strings.Split(link, "/")
		if len(link) > 255 || len(parts) > maxLinkDepth || slices.Contains(sandboxRoot, parts[0]) {
			return fmt.Errorf("invalid link path %q", link)
		}
		for _, part := range parts {
			if !ValidName(part) || strings.HasPrefix(part, ".") {
				return fmt.Errorf("invalid link path component %q in %q", part, link)
			}
		}
		for _, other := range links[:i] {
			if link == other || strings.HasPrefix(link, other+"/") || strings.HasPrefix(other, link+"/") {
				return fmt.Errorf("link path %q overlaps %q", link, other)
			}
		}
	}
	return nil
}

// ValidName reports whether name is a single portable path component.
func ValidName(name string) bool {
	if name == "" || name == "." || name == ".." || len(name) > 255 {
		return false
	}
	for _, ch := range name {
		if !(ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch == '.' || ch == '_' || ch == '-') {
			return false
		}
	}
	return true
}
