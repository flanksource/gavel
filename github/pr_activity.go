package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/flanksource/gavel/github/activity"
	"github.com/flanksource/gavel/github/resource"
	"github.com/flanksource/gavel/pr/model"
)

// PRActivityBatch caps the number of pull requests in a head-status request.
const PRActivityBatch = 8

// PRActivity is a pull request's live metadata and checks on its current head.
type PRActivity struct {
	PR     *model.PRInfo
	Checks *CheckSummary
	Error  error `json:"-"`
}

type prActivityRead struct {
	Activities []*PRActivity
	Rate       *RateLimit
}

type incompleteActivityError struct {
	read prActivityRead
}

func (*incompleteActivityError) Error() string { return "incomplete PR activity batch" }

const prActivityFields = `
  number title state isDraft reviewDecision mergeable mergeStateStatus headRefOid baseRefName updatedAt
  autoMergeRequest { mergeMethod enabledAt }
  baseRef { target { oid } }
  commits(last: 1) { nodes { commit { id oid statusCheckRollup { contexts(first: 100) {
    pageInfo { hasNextPage endCursor }
    nodes {
      __typename
      ... on CheckRun { id name status conclusion detailsUrl checkSuite { app { slug databaseId } workflowRun { workflow { name } } } }
      ... on StatusContext { context state targetUrl }
    }
  } } } } }
`

// FetchPRActivities looks up a bounded set of known pull requests in one
// GraphQL request. Results follow the requested order. A missing PR has a nil
// result. Errors on individual pull requests are reported alongside the
// successful results.
func FetchPRActivities(opts Options, prs []PRListItem) ([]*PRActivity, *RateLimit, error) {
	if len(prs) == 0 || len(prs) > PRActivityBatch {
		return nil, nil, fmt.Errorf("PR activity needs 1 to %d pull requests", PRActivityBatch)
	}
	query, variables, err := prActivityQuery(prs)
	if err != nil {
		return nil, nil, err
	}
	token, err := opts.token()
	if err != nil {
		return nil, nil, err
	}
	var ids []string
	for _, pr := range prs {
		ids = append(ids, fmt.Sprintf("%q#%d", pr.Repo, pr.Number))
	}
	request := resource.Request{Name: "pull-request-activity", Scope: opts.readScope(token), ID: strings.Join(ids, ","), TTL: 5 * time.Second, Force: true}
	result, err := resource.Read(opts.context(), request, func(ctx context.Context) (prActivityRead, error) {
		activities, limit, err := readPRActivity(ctx, token, query, variables, prs)
		if err != nil {
			if prAccessDenied(err) {
				err = fmt.Errorf("%w: %w", ErrPRUnavailable, err)
			}
			return prActivityRead{}, &rateLimitError{limit: limit, cause: err}
		}
		if err := ctx.Err(); err != nil {
			return prActivityRead{}, err
		}
		result := prActivityRead{Activities: activities, Rate: limit}
		for _, row := range activities {
			if row != nil && row.Error != nil {
				return prActivityRead{}, &incompleteActivityError{read: result}
			}
		}
		return result, nil
	})
	if partial, ok := errors.AsType[*incompleteActivityError](err); ok {
		return partial.read.Activities, partial.read.Rate, nil
	}
	if limited, ok := errors.AsType[*rateLimitError](err); ok {
		return nil, limited.limit, limited.cause
	}
	return result.Activities, result.Rate, err
}

func readPRActivity(ctx context.Context, token, query string, variables map[string]any, prs []PRListItem) ([]*PRActivity, *RateLimit, error) {
	body, limit, requestErr := postGraphQL(ctx, token, graphqlEndpoint(), activity.KindGraphQL, query, variables)
	var graphqlErr *GraphQLError
	if requestErr != nil && !errors.As(requestErr, &graphqlErr) {
		return nil, limit, requestErr
	}
	var result struct {
		Data   map[string]*graphQLRepository `json:"data"`
		Errors []struct {
			graphQLError
			Path []any `json:"path"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, limit, fmt.Errorf("parse PR activity: %w", err)
	}
	if len(result.Data) == 0 && requestErr != nil {
		return nil, limit, requestErr
	}
	errs := make(map[string]error)
	for _, problem := range result.Errors {
		if len(problem.Path) == 0 {
			return nil, limit, requestErr
		}
		alias, ok := problem.Path[0].(string)
		if !ok {
			return nil, limit, requestErr
		}
		err := errors.New(problem.Message)
		if prGraphQLAccessDenied(problem.Type) {
			err = fmt.Errorf("%w: %w", ErrPRUnavailable, err)
		}
		errs[alias] = errors.Join(errs[alias], err)
	}
	activities := make([]*PRActivity, len(prs))
	for i := range prs {
		alias := fmt.Sprintf("r%d", i)
		if err := errs[alias]; err != nil {
			activities[i] = &PRActivity{Error: err}
			delete(errs, alias)
			continue
		}
		entry, ok := result.Data[alias]
		if !ok {
			activities[i] = &PRActivity{Error: fmt.Errorf("PR activity response is missing %s#%d", prs[i].Repo, prs[i].Number)}
			continue
		}
		if entry == nil {
			if requestErr != nil {
				activities[i] = &PRActivity{Error: requestErr}
			}
			continue
		}
		pr, err := entry.decodePullRequest()
		if err != nil {
			activities[i] = &PRActivity{Error: err}
			continue
		}
		if pr == nil {
			if requestErr != nil {
				activities[i] = &PRActivity{Error: requestErr}
			}
			continue
		}
		if pr.Number != prs[i].Number {
			activities[i] = &PRActivity{Error: fmt.Errorf("expected PR %s#%d, received #%d", prs[i].Repo, prs[i].Number, pr.Number)}
			continue
		}
		if err := completeHeadChecks(ctx, token, pr); err != nil {
			if prAccessDenied(err) {
				err = fmt.Errorf("%w: %w", ErrPRUnavailable, err)
			}
			activities[i] = &PRActivity{Error: err}
			continue
		}
		var checks *CheckSummary
		if len(pr.Commits.Nodes) > 0 {
			checks = summarizeRollup(pr.Commits.Nodes[0].Commit.StatusCheckRollup)
		}
		activities[i] = &PRActivity{PR: pr.toPRInfo(), Checks: checks}
	}
	if len(errs) > 0 {
		return nil, limit, requestErr
	}
	return activities, limit, nil
}

func prActivityQuery(prs []PRListItem) (string, map[string]any, error) {
	var args, fields []string
	variables := make(map[string]any, len(prs)*3)
	for i, pr := range prs {
		owner, repo, ok := strings.Cut(pr.Repo, "/")
		if !ok || owner == "" || repo == "" || strings.Contains(repo, "/") || pr.Number <= 0 {
			return "", nil, fmt.Errorf("invalid pull request %q #%d", pr.Repo, pr.Number)
		}
		suffix := fmt.Sprint(i)
		args = append(args, "$owner"+suffix+":String!", "$repo"+suffix+":String!", "$pr"+suffix+":Int!")
		variables["owner"+suffix], variables["repo"+suffix], variables["pr"+suffix] = owner, repo, pr.Number
		fields = append(fields, "r"+suffix+":repository(owner:$owner"+suffix+",name:$repo"+suffix+"){pullRequest(number:$pr"+suffix+"){"+prActivityFields+"}}")
	}
	return "query(" + strings.Join(args, ",") + "){\n" + strings.Join(fields, "\n") + "\n}", variables, nil
}
