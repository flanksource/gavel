package github

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/flanksource/clicky/cache/limit"
	"github.com/flanksource/gavel/github/activity"
	"github.com/flanksource/gavel/github/resource"
)

// graphqlEndpoint returns the GraphQL endpoint, honoring GITHUB_API_URL the
// same way githubAPIBase() does so tests and GitHub Enterprise can redirect it.
func graphqlEndpoint() string {
	return githubAPIBase() + "/graphql"
}

// readGraphQL is postGraphQL for a query, which only a collection's loader makes.
func readGraphQL(ctx resource.LoadContext, token, endpoint, kind, query string, variables map[string]any) ([]byte, *RateLimit, error) {
	return postGraphQL(ctx, token, endpoint, kind, query, variables)
}

// mutateGraphQL is postGraphQL for a mutation: it may use the last of the budget.
func mutateGraphQL(ctx context.Context, token, endpoint, kind, query string, variables map[string]any) ([]byte, *RateLimit, error) {
	return postGraphQL(limit.WithPriority(ctx, limit.Write), token, endpoint, kind, query, variables)
}

// postGraphQL runs a single GraphQL query against endpoint, records the call in
// the shared activity recorder, and returns the raw response body for the
// caller to unmarshal into its own typed shape. It surfaces HTTP-level failures
// and top-level GraphQL `errors[]` as Go errors — callers never have to repeat
// that boilerplate. kind tags the call for activity stats (e.g. KindSearch,
// KindGraphQL).
func postGraphQL(ctx context.Context, token, endpoint, kind, query string, variables map[string]any) ([]byte, *RateLimit, error) {
	ctx = withGraphQLClass(ctx, kind)
	body := map[string]any{"query": query, "variables": variables}

	client := newClient(token)

	start := time.Now()
	resp, err := client.R(ctx).
		Header("Content-Type", "application/json").
		Post(endpoint, body)
	if err != nil {
		activity.Shared().Record(activity.Entry{
			Method: "POST", URL: "/graphql", Kind: kind,
			Duration: time.Since(start), Error: err.Error(),
		})
		return nil, nil, fmt.Errorf("GraphQL request: %w", err)
	}
	rl := ParseRateLimit(resp.Header)
	if !resp.IsOK() {
		respBody, _ := resp.AsString()
		activity.Shared().Record(activity.Entry{
			Method: "POST", URL: "/graphql", Kind: kind,
			StatusCode: resp.StatusCode, Duration: time.Since(start),
			SizeBytes: len(respBody),
			Error:     fmt.Sprintf("status %d", resp.StatusCode),
		})
		rateLimited := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusForbidden &&
			(rl != nil && rl.Remaining == 0 || resp.Header.Get("Retry-After") != "" || strings.Contains(strings.ToLower(respBody), "secondary rate limit"))
		return nil, rl, &graphQLHTTPError{
			status:      resp.StatusCode,
			body:        respBody,
			retryAt:     retryDeadline(ctx, resp.Response, rateLimited),
			rateLimited: rateLimited,
		}
	}

	respBody, _ := resp.AsString()
	activity.Shared().Record(activity.Entry{
		Method: "POST", URL: "/graphql", Kind: kind,
		StatusCode: resp.StatusCode, Duration: time.Since(start),
		SizeBytes: len(respBody),
	})

	if errs := graphQLErrors([]byte(respBody)); errs != nil {
		return []byte(respBody), rl, errs
	}
	return []byte(respBody), rl, nil
}

type graphQLHTTPError struct {
	status      int
	body        string
	retryAt     time.Time
	rateLimited bool
}

func (e *graphQLHTTPError) Error() string {
	if e.rateLimited {
		return fmt.Sprintf("GraphQL request: status %d: GitHub rate limit reached", e.status)
	}
	return fmt.Sprintf("GraphQL request: status %d: %s", e.status, e.body)
}

// graphQLErrors decodes just the top-level `errors` array and returns a joined
// error if any are present, nil otherwise. Kept separate from response decoding
// so each caller can unmarshal its own `data` shape while sharing error checks.
func graphQLErrors(body []byte) error {
	var envelope struct {
		Errors []graphQLError `json:"errors"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return fmt.Errorf("parse GraphQL response: %w", err)
	}
	if len(envelope.Errors) == 0 {
		return nil
	}
	msgs := make([]string, len(envelope.Errors))
	types := make([]string, len(envelope.Errors))
	for i, e := range envelope.Errors {
		msgs[i] = e.String()
		types[i] = e.Type
	}
	return &GraphQLError{Messages: msgs, types: types}
}

func (e graphQLError) String() string {
	msg := e.Message
	if e.Type != "" {
		msg = e.Type + ": " + msg
	}
	var path strings.Builder
	for _, part := range e.Path {
		switch v := part.(type) {
		case string:
			if path.Len() > 0 {
				path.WriteByte('.')
			}
			path.WriteString(v)
		case float64: // JSON array index
			fmt.Fprintf(&path, "[%v]", v)
		}
	}
	if path.Len() > 0 {
		msg += " (" + path.String() + ")"
	}
	return msg
}

// GraphQLError is GitHub answering a request with errors[]: the request reached
// GitHub and it refused it, so the outcome is known — unlike a transport
// failure, where a mutation may or may not have been applied.
type GraphQLError struct {
	Messages []string
	types    []string
}

func (e *GraphQLError) Error() string {
	return "GraphQL errors: " + strings.Join(e.Messages, "; ")
}

// summarizeRollup classifies a status-check rollup's contexts into pass/fail/
// running/pending counts. Shared by the PR search path and the org default-
// branch status path so the classification logic lives in exactly one place.
func summarizeRollup(rollup *graphQLStatusCheckRollup) *CheckSummary {
	if rollup == nil {
		return nil
	}
	var cs CheckSummary
	for _, check := range rollup.Contexts.Nodes {
		sc := check.toStatusCheck()
		switch {
		case sc.Status == "COMPLETED" && (sc.Conclusion == "SUCCESS" || sc.Conclusion == "NEUTRAL" || sc.Conclusion == "SKIPPED"):
			cs.Passed++
		case sc.Status == "COMPLETED" && (sc.Conclusion == "FAILURE" || sc.Conclusion == "TIMED_OUT" || sc.Conclusion == "STARTUP_FAILURE"):
			cs.Failed++
			cs.Failures = append(cs.Failures, FailedCheck{
				Name:       sc.Name,
				DetailsURL: sc.DetailsURL,
			})
		case sc.Status == "IN_PROGRESS":
			cs.Running++
		default:
			cs.Pending++
		}
	}
	return &cs
}
