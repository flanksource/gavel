package github

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/clicky/cache/limit"
	"github.com/flanksource/commons/http/middlewares"
	"github.com/flanksource/gavel/github/resource"
)

// limited is the transport of every GitHub API client: it stops a request whose
// budget is spent, whichever process spent it. It sends through
// http.DefaultTransport as it stands at the request, which traces instrument.
var limited http.RoundTripper = &limit.Transport{
	Next: middlewares.RoundTripperFunc(func(req *http.Request) (*http.Response, error) {
		return http.DefaultTransport.RoundTrip(req)
	}),
	Limits:   resource.Limits,
	Classify: classify,
}

// limitedClient is for callers that set their own deadline.
var limitedClient = &http.Client{Transport: limited}

type graphQLClassKey struct{}

func withGraphQLClass(ctx context.Context, class string) context.Context {
	return context.WithValue(ctx, graphQLClassKey{}, class)
}

// classify counts a request by its route. GitHub keeps several counters under
// one resource name ("core"), so the route, not the reported resource, decides
// which requests stop together. Requests to other hosts, such as signed
// downloads, carry no GitHub budget.
func classify(req *http.Request) (limit.Call, bool) {
	token, ok := strings.CutPrefix(req.Header.Get("Authorization"), "Bearer ")
	if !ok || !strings.HasPrefix(req.URL.String(), githubAPIBase()+"/") {
		return limit.Call{}, false
	}
	path := strings.TrimPrefix(req.URL.String(), githubAPIBase())
	path, _, _ = strings.Cut(path, "?")
	if path == "/rate_limit" {
		return limit.Call{}, false
	}
	call := limit.Call{Principal: limitPrincipal(token), Class: routeClass(path), Priority: limit.PriorityOf(req.Context())}
	if class, ok := req.Context().Value(graphQLClassKey{}).(string); ok && path == "/graphql" {
		call.Class = class
	} else if req.Method != http.MethodGet && path != "/graphql" {
		call.Class, call.Priority = "write", limit.Write
	}
	return call, true
}

// limitPrincipal names the account behind token without disclosing it.
func limitPrincipal(token string) string {
	mac := hmac.New(sha256.New, []byte(token))
	fmt.Fprintf(mac, "gavel:github:limits:%s", githubAPIBase())
	return fmt.Sprintf("%x", mac.Sum(nil))
}

var routeIDs = regexp.MustCompile(`/(?:\d+|[0-9a-fA-F]{40})(/|$)`)

// routeClass is path without the repository, IDs, refs and file names that
// tell one request on a route from another.
func routeClass(path string) string {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if parts[0] == "repos" && len(parts) > 3 {
		parts = parts[3:]
		switch {
		case parts[0] == "rules" || parts[0] == "contents" || parts[0] == "compare" || parts[0] == "commits":
			parts = parts[:min(len(parts), 1)]
		}
	} else if parts[0] == "repos" {
		return "repos"
	}
	route := "/" + strings.Join(parts, "/")
	for routeIDs.MatchString(route) {
		route = routeIDs.ReplaceAllString(route, "/*$1")
	}
	return strings.TrimPrefix(route, "/")
}

// rateLimitedUntil reports a refusal for rate, and when to try again if known.
func rateLimitedUntil(err error) (time.Time, bool) {
	if blocked, ok := errors.AsType[*limit.ErrBlocked](err); ok {
		return blocked.Until, true
	}
	if status, ok := errors.AsType[*restStatusError](err); ok && status.rateLimited {
		return time.Time{}, true
	}
	if status, ok := errors.AsType[*graphQLHTTPError](err); ok && status.rateLimited {
		return time.Time{}, true
	}
	return time.Time{}, false
}

// RetryAt is when a read refused for its rate may be tried again; zero when err
// says nothing of it.
func RetryAt(err error) time.Time {
	at, _ := rateLimitedUntil(err)
	return at
}

// RateLimits lists what is known of the budgets of the account opts acts as,
// the one closest to stopping requests first. It makes no request.
func RateLimits(opts Options) ([]RateLimit, error) {
	token, err := opts.token()
	if err != nil {
		return nil, err
	}
	limits, err := resource.Limits(opts.context())
	if err != nil {
		return nil, err
	}
	buckets, err := limits.Buckets(opts.context())
	if err != nil {
		return nil, fmt.Errorf("read GitHub rate limits: %w", err)
	}
	principal, now := limitPrincipal(token), time.Now()
	var out []RateLimit
	for _, b := range buckets {
		if b.Principal != principal || (!b.Blocked(now) && (b.Limit == 0 || !b.Reset.After(now))) {
			continue
		}
		rl := RateLimit{Class: b.Class, Resource: b.Resource, Limit: b.Limit, Remaining: b.Remaining, Used: b.Used, Reset: b.Reset.Unix()}
		if b.Blocked(now) {
			rl.BlockedUntil = b.BlockedUntil.Unix()
		}
		out = append(out, rl)
	}
	slices.SortFunc(out, CompareRateLimits)
	return out, nil
}

// CompareRateLimits orders blocked budgets first, then those with the least left.
func CompareRateLimits(a, b RateLimit) int {
	if (a.BlockedUntil > 0) != (b.BlockedUntil > 0) {
		if a.BlockedUntil > 0 {
			return -1
		}
		return 1
	}
	if left := a.Remaining*max(b.Limit, 1) - b.Remaining*max(a.Limit, 1); left != 0 {
		return left
	}
	return strings.Compare(a.Class, b.Class)
}
