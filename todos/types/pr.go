// A todo's pull request link: a GitHub, Azure DevOps or GitLab pull request URL, validated and
// stored with its number.
package types

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/flanksource/gavel/azuredevops"
)

func PRFromURL(ref string) (*PR, error) {
	u, err := url.Parse(strings.TrimSpace(ref))
	if err != nil {
		return nil, fmt.Errorf("invalid PR URL: %w", err)
	}
	if u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil, fmt.Errorf("PR link requires an HTTPS pull request URL without credentials, query or fragment")
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	var valid bool
	switch {
	case u.Host == "github.com":
		valid = len(parts) == 4 && parts[0] != "" && parts[1] != "" && parts[2] == "pull"
	case isAzureCloudHost(u.Hostname()):
		_, _, err := azuredevops.ParsePRURL(strings.TrimSuffix(u.String(), "/"))
		valid = err == nil
	default:
		valid = isGitLabMR(parts) || isAzureServerPR(strings.Split(strings.Trim(u.EscapedPath(), "/"), "/"))
	}
	if !valid {
		return nil, fmt.Errorf("unsupported PR URL %q", ref)
	}
	number, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil || number <= 0 {
		return nil, fmt.Errorf("invalid PR number in URL %q", ref)
	}
	return &PR{Number: number, URL: strings.TrimSuffix(u.String(), "/")}, nil
}

func isAzureCloudHost(host string) bool {
	host = strings.ToLower(host)
	return host == "dev.azure.com" || strings.HasSuffix(host, ".visualstudio.com")
}

func isAzureServerPR(parts []string) bool {
	n := len(parts)
	if n < 6 || parts[n-4] != "_git" || parts[n-2] != "pullrequest" {
		return false
	}
	return !slices.ContainsFunc(parts[:n-1], func(part string) bool {
		decoded, err := url.PathUnescape(part)
		return err != nil || decoded == "" || decoded == "." || decoded == ".." || strings.ContainsAny(decoded, "/\\")
	})
}

func (p *PR) Validate() error {
	if p == nil {
		return nil
	}
	parsed, err := PRFromURL(p.URL)
	if err != nil {
		return err
	}
	if p.Number != parsed.Number {
		return fmt.Errorf("PR number %d does not match URL number %d", p.Number, parsed.Number)
	}
	return nil
}

func (p PR) Value() (driver.Value, error) {
	data, err := json.Marshal(p)
	return string(data), err
}

func (p *PR) Scan(value any) error {
	switch data := value.(type) {
	case []byte:
		return json.Unmarshal(data, p)
	case string:
		return json.Unmarshal([]byte(data), p)
	default:
		return fmt.Errorf("cannot scan PR link from %T", value)
	}
}

// isGitLabMR reports whether parts, a URL's path segments, are a GitLab merge request's on any
// host: a project's path, then -/merge_requests and the number.
func isGitLabMR(parts []string) bool {
	n := len(parts)
	return n >= 5 && parts[n-3] == "-" && parts[n-2] == "merge_requests" && !slices.Contains(parts[:n-3], "")
}
