package linkeddeps

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

var nodePackage = regexp.MustCompile(`^(@[A-Za-z0-9~][A-Za-z0-9._~-]*/)?[A-Za-z0-9~][A-Za-z0-9._~-]*$`)

// String is the node link as a --node-link value: "<dir>=<package>=<target>".
func (l NodeLink) String() string { return l.Dir + "=" + l.Package + "=" + l.Target }

// ParseNodeLink reads a node link in String's form and validates it.
func ParseNodeLink(s string) (NodeLink, error) {
	parts := strings.Split(s, "=")
	if len(parts) != 3 {
		return NodeLink{}, fmt.Errorf("node link %q: want <dir>=<package>=<target>", s)
	}
	l := NodeLink{Dir: parts[0], Package: parts[1], Target: parts[2]}
	return l, l.Validate()
}

// ParseNodeLinks reads every --node-link value.
func ParseNodeLinks(values []string) ([]NodeLink, error) {
	links := make([]NodeLink, 0, len(values))
	for _, value := range values {
		link, err := ParseNodeLink(value)
		if err != nil {
			return nil, err
		}
		links = append(links, link)
	}
	return links, nil
}

// Validate keeps Dir inside the source, Package an npm package name and
// Target beside the source.
func (l NodeLink) Validate() error {
	switch {
	case l.Dir != "." && (path.IsAbs(l.Dir) || path.Clean(l.Dir) != l.Dir || l.Dir == ".." || strings.HasPrefix(l.Dir, "../")):
		return fmt.Errorf("node link dir %q: must be a clean path inside the source", l.Dir)
	case !nodePackage.MatchString(l.Package):
		return fmt.Errorf("node link package %q: must match %s", l.Package, nodePackage)
	}
	if err := ValidateSiblingPath(l.Target); err != nil {
		return fmt.Errorf("node link target: %w", err)
	}
	return nil
}

// ValidateSiblingPath accepts a clean "../<dir>[/...]" path: inside the
// source's parent, outside the source.
func ValidateSiblingPath(p string) error {
	rest, ok := strings.CutPrefix(p, "../")
	if !ok || path.Clean(p) != p || rest == "" || rest == ".." || strings.HasPrefix(rest, "../") {
		return fmt.Errorf("path %q: must be a clean ../<dir> path beside the source", p)
	}
	return nil
}
