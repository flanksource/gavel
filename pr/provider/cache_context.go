package provider

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/flanksource/commons-db/types"
)

func (t *RunTarget) CacheEnvironment(link string, number int) []types.EnvVar {
	u, err := url.Parse(link)
	if err != nil || u.Host == "" || number <= 0 || !commitSHA.MatchString(t.HeadSHA) {
		return nil
	}
	n := strconv.Itoa(number)
	var repo string
	var ok bool
	for _, marker := range []string{"/pull/", "/pullrequest/", "/-/merge_requests/"} {
		if repo, ok = strings.CutSuffix(strings.Trim(u.Path, "/"), marker+n); ok {
			break
		}
	}
	if !ok || !strings.Contains(repo, "/") {
		return nil
	}
	return []types.EnvVar{
		{Name: "GAVEL_PR_HOST", ValueStatic: strings.ToLower(u.Host)},
		{Name: "GAVEL_PR_NUMBER", ValueStatic: n},
		{Name: "GAVEL_PR_REPO", ValueStatic: repo},
		{Name: "GAVEL_PR_SHA", ValueStatic: t.HeadSHA},
		{Name: "GAVEL_PR_BRANCH", ValueStatic: t.Branch},
	}
}
