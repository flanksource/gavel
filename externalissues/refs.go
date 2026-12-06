package externalissues

import (
	"regexp"
	"slices"
	"strings"
)

// Issue key grammar, shared by every provider that speaks Jira-style keys (PROJECT-123).
const (
	ProjectKeyPattern  = `[A-Z][A-Z0-9_]*`
	IssueNumberPattern = `[1-9][0-9]*`
	IssueKeyPattern    = ProjectKeyPattern + `-` + IssueNumberPattern
)

// NotIssueKeyProjects lists "projects" that match the key grammar but are
// encodings, hashes or standards in commit text (UTF-8, ISO-8859-1, SHA-256, ...).
// ExtractKeys and IsIssueKey reject keys with these project prefixes.
var NotIssueKeyProjects = []string{"UTF", "ISO", "SHA", "MD", "CP", "WINDOWS", "RFC", "HTTP", "TLS", "SSL", "AES", "RSA", "X"}

var (
	// A key ends at anything but a letter or digit: branch-style subjects
	// ("OBGLC-176_UAT_Security") put an underscore straight after the number.
	issueKeyInText = regexp.MustCompile(`\b(` + ProjectKeyPattern + `)-(` + IssueNumberPattern + `)(?:[^A-Za-z0-9]|$)`)
	issueKeyExact  = regexp.MustCompile(`^(` + ProjectKeyPattern + `)-` + IssueNumberPattern + `$`)
	portedTrailer  = regexp.MustCompile(`(?im)^[ \t]*(?:cherry-picked-from|originally-committed-as):(.*)$`)
	shaToken       = regexp.MustCompile(`(?i)\b[0-9a-f]{7,40}\b`)
)

// IsIssueKey reports whether key is exactly one issue key and not an excluded project.
func IsIssueKey(key string) bool {
	m := issueKeyExact.FindStringSubmatch(key)
	return m != nil && !slices.Contains(NotIssueKeyProjects, m[1])
}

// ExtractKeys returns the sorted, de-duplicated issue keys mentioned in text.
func ExtractKeys(text string) []string {
	keys := []string{}
	for _, m := range issueKeyInText.FindAllStringSubmatch(text, -1) {
		if !slices.Contains(NotIssueKeyProjects, m[1]) {
			keys = append(keys, m[1]+"-"+m[2])
		}
	}
	slices.Sort(keys)
	return slices.Compact(keys)
}

// PortedFrom returns the lower-cased SHAs (7-40 hex characters) named by the
// Cherry-picked-from and Originally-committed-as trailers of a commit message,
// in order of appearance and de-duplicated.
func PortedFrom(message string) []string {
	shas := []string{}
	for _, m := range portedTrailer.FindAllStringSubmatch(message, -1) {
		for _, sha := range shaToken.FindAllString(m[1], -1) {
			if sha = strings.ToLower(sha); !slices.Contains(shas, sha) {
				shas = append(shas, sha)
			}
		}
	}
	return shas
}
