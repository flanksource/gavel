package job

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/flanksource/gavel/linkeddeps"
)

// Link is one linked checkout a job's source needs beside it: the snapshot
// SHA of the runner repository Repo, checked out at Path, relative to the
// source (one level up: "../clicky"). It travels as the gavel.link push option
// and as `__workspace job|sync --link`, both in String's form.
type Link struct {
	Path string `json:"path"`
	Repo string `json:"repo"`
	SHA  string `json:"sha"`
}

var (
	linkSHA         = regexp.MustCompile(`^[0-9a-f]{40}([0-9a-f]{24})?$`)
	linkRepoSegment = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)
)

// String is "<path>=<repo>@<sha>".
func (l Link) String() string { return l.Path + "=" + l.Repo + "@" + l.SHA }

// ParseLink reads a Link in String's form and validates it.
func ParseLink(s string) (Link, error) {
	p, rest, ok := strings.Cut(s, "=")
	repo, sha, ok2 := strings.Cut(rest, "@")
	if !ok || !ok2 {
		return Link{}, fmt.Errorf("link %q: want <path>=<repo>@<sha>", s)
	}
	link := Link{Path: p, Repo: repo, SHA: sha}
	return link, link.Validate()
}

// Validate keeps Path a sibling of the source and Repo a lowercase runner
// repository path (<owner>/<repo> or <repo>), with SHA a full object id.
func (l Link) Validate() error {
	if err := linkeddeps.ValidateSiblingPath(l.Path); err != nil {
		return fmt.Errorf("link %s: %w", l, err)
	}
	segments := strings.Split(l.Repo, "/")
	if len(segments) > 2 {
		return fmt.Errorf("link %s: repo %q: want <owner>/<repo> or <repo>", l, l.Repo)
	}
	for _, segment := range segments {
		if !linkRepoSegment.MatchString(segment) {
			return fmt.Errorf("link %s: repo %q: each segment must match %s", l, l.Repo, linkRepoSegment)
		}
	}
	if !linkSHA.MatchString(l.SHA) {
		return fmt.Errorf("link %s: sha %q: want a full lowercase hex object id", l, l.SHA)
	}
	return nil
}
