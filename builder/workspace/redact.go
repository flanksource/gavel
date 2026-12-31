package workspace

import "regexp"

var (
	credential = regexp.MustCompile(`(?i)(authorization|cookie|password|passwd|secret|token|api[_-]?key|access[_-]?key|credentials?|bearer|private[_ -]?key|--user\b| -u |github_pat_|gh[pousr]_|AKIA[A-Z0-9]{16}|eyJ[\w-]+\.).*`)
	authURL    = regexp.MustCompile(`(://)[^/\s]+@`)
)

// LooksSecret reports whether text names or holds a credential, as Redact sees it.
func LooksSecret(text string) bool { return credential.MatchString(text) }

// Redact masks what looks like a credential in a line of text.
func Redact(text string) string {
	return credential.ReplaceAllString(authURL.ReplaceAllString(text, "$1[masked]@"), "[masked]")
}
