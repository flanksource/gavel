package github

import (
	"regexp"
	"time"
)

var fullSHA = regexp.MustCompile("^[0-9a-fA-F]{40}$")

func commitTTL(ref string) time.Duration {
	if fullSHA.MatchString(ref) {
		return time.Hour
	}
	return 5 * time.Second
}

type rateLimitError struct {
	limit *RateLimit
	cause error
}

func (e *rateLimitError) Error() string { return e.cause.Error() }
func (e *rateLimitError) Unwrap() error { return e.cause }
