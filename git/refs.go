package git

import (
	"fmt"
	"strings"
)

// Ref is a branch, remote branch or tag by its short name.
type Ref struct {
	Name string
	Kind string
}

var refKinds = map[string]string{"heads": "Branch", "remotes": "Remote branch", "tags": "Tag"}

// ListRefs lists every branch, remote branch and tag of repo: branches first,
// each kind with the newest commit first. A remote's own HEAD is left out.
func ListRefs(repo string) ([]Ref, error) {
	var refs []Ref
	for _, namespace := range []string{"heads", "remotes", "tags"} {
		out, err := gitOutput(repo, "for-each-ref", "--sort=-creatordate", "--format=%(refname:short)%00%(symref)", "refs/"+namespace)
		if err != nil {
			return nil, err
		}
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			if line == "" {
				continue
			}
			name, symref, ok := strings.Cut(line, "\x00")
			if !ok {
				return nil, fmt.Errorf("git for-each-ref in %s: unexpected line %q", repo, line)
			}
			if symref == "" {
				refs = append(refs, Ref{Name: name, Kind: refKinds[namespace]})
			}
		}
	}
	return refs, nil
}
