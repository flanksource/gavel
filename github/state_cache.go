package github

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/gavel/internal/statecache"
	"github.com/flanksource/gavel/pr/model"
)

type cachedSearchPage struct {
	Rows PRSearchResults
	IDs  []string
}

// ReadPRList is the passive CLI read. CI and log reads use SearchPRs directly.
func ReadPRList(opts Options, search PRSearchOptions) (PRSearchResults, error) {
	if !statecache.IsReader(opts.context()) || search.Status || search.FetchLogs {
		rows, _, err := SearchPRs(opts, search)
		return rows, err
	}
	token, err := opts.token()
	if err != nil {
		return nil, err
	}
	identity := search
	if !identity.Since.IsZero() {
		identity.Since, err = time.Parse(time.DateOnly, identity.Since.Format(time.DateOnly))
		if err != nil {
			return nil, err
		}
	}
	group := statecache.Identity([]string{githubAPIBase(), token, opts.Repo, opts.WorkDir})
	page, err := statecache.ReadOne(opts.context(), statecache.SingleRequest[cachedSearchPage]{
		Domain: statecache.PR, Group: group, Key: "list:" + statecache.Identity(identity),
		Load: func(ctx context.Context) (cachedSearchPage, string, error) {
			options := opts
			options.Context = ctx
			rows, _, err := SearchPRs(options, search)
			if err != nil {
				return cachedSearchPage{}, "", err
			}
			page := cachedSearchPage{Rows: rows, IDs: make([]string, len(rows))}
			for i, row := range rows {
				page.IDs[i] = row.NodeID
			}
			return page, statecache.Identity(page), nil
		},
	})
	if err != nil {
		return nil, err
	}
	return authorizedPRRows(opts.context(), token, page, search)
}

func authorizedPRRows(ctx context.Context, token string, page cachedSearchPage, search PRSearchOptions) (PRSearchResults, error) {
	if len(page.Rows) != len(page.IDs) {
		return nil, fmt.Errorf("cached PR page is missing authorization identities")
	}
	visible := make(map[string]bool, len(page.IDs))
	for ids := range slices.Chunk(page.IDs, 100) {
		body, _, err := postGraphQL(ctx, token, graphqlEndpoint(), "graphql", `query($ids:[ID!]!){nodes(ids:$ids){... on PullRequest{id}}}`, map[string]any{"ids": ids})
		if err != nil {
			return nil, err
		}
		var result struct {
			Data struct {
				Nodes []struct{ ID string } `json:"nodes"`
			} `json:"data"`
		}
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, err
		}
		for _, node := range result.Data.Nodes {
			if node.ID != "" {
				visible[node.ID] = true
			}
		}
	}
	rows := make(PRSearchResults, 0, len(page.Rows))
	for i, item := range page.Rows {
		if visible[page.IDs[i]] {
			item.ShowAuthor, item.ShowURL = search.ShowAuthor, search.ShowURL
			rows = append(rows, item)
		}
	}
	return rows, nil
}

const prStateProbe = `query($owner:String!,$repo:String!,$number:Int!){
 repository(owner:$owner,name:$repo){pullRequest(number:$number){
  id number updatedAt state isDraft mergeable mergeStateStatus reviewDecision headRefOid
  baseRef { target { oid } } autoMergeRequest { mergeMethod enabledAt }
  commits(last:1){nodes{commit{id oid statusCheckRollup{contexts(first:100){pageInfo{hasNextPage endCursor} nodes{
   __typename ... on CheckRun{id name status conclusion detailsUrl checkSuite{app{slug} workflowRun{workflow{name}}}}
   ... on StatusContext{context state targetUrl}
  }}}}}}
 }}
}`

func ReadPRDetail(opts Options, number int, refresh bool) (*model.PRInfo, error) {
	ctx := opts.context()
	if !statecache.IsReader(ctx) {
		return FetchPR(opts, number)
	}
	token, err := opts.token()
	if err != nil {
		return nil, err
	}
	repo, err := opts.resolveRepo()
	if err != nil {
		return nil, err
	}
	live, err := readPRState(ctx, token, repo, number)
	if err != nil {
		return nil, err
	}
	cached, err := statecache.ReadOne(ctx, statecache.SingleRequest[model.PRInfo]{
		Domain: statecache.PR, Group: statecache.Identity([]string{githubAPIBase(), token, repo}),
		Key: PRDetailCachePrefix(repo, number) + live.HeadRefOID, Revision: prRevision(live), Refresh: refresh,
		Load: func(ctx context.Context) (model.PRInfo, string, error) {
			options := opts
			options.Context = ctx
			info, err := FetchPR(options, number)
			if err != nil {
				return model.PRInfo{}, "", err
			}
			if info.NodeID != live.NodeID || info.HeadRefOID != live.HeadRefOID {
				return model.PRInfo{}, "", fmt.Errorf("PR head changed during detail refresh")
			}
			info.StatusCheckRollup = nil
			return *info, prRevision(info), nil
		},
	})
	if err != nil {
		return nil, err
	}
	cached.StatusCheckRollup, cached.BaseRefOID = live.StatusCheckRollup, live.BaseRefOID
	cached.State, cached.IsDraft, cached.ReviewDecision = live.State, live.IsDraft, live.ReviewDecision
	cached.Mergeable, cached.MergeState, cached.AutoMerge = live.Mergeable, live.MergeState, live.AutoMerge
	return &cached, nil
}

func PRDetailCachePrefix(repo string, number int) string {
	return strings.ToLower(repo) + "#" + strconv.Itoa(number) + ":"
}

func prRevision(pr *model.PRInfo) string {
	return statecache.Identity([]any{pr.UpdatedAt, pr.HeadRefOID, pr.BaseRefOID})
}

func readPRState(ctx context.Context, token, repo string, number int) (*model.PRInfo, error) {
	owner, name, ok := strings.Cut(repo, "/")
	if !ok || owner == "" || name == "" || number <= 0 {
		return nil, fmt.Errorf("invalid pull request identity")
	}
	body, _, err := postGraphQL(ctx, token, graphqlEndpoint(), "graphql", prStateProbe,
		map[string]any{"owner": owner, "repo": name, "number": number})
	if err != nil {
		return nil, err
	}
	var response graphQLResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}
	pr := response.Data.Repository.PullRequest
	if pr == nil || pr.ID == "" || pr.HeadRefOid == "" {
		return nil, fmt.Errorf("PR access or head could not be verified")
	}
	if err := completeHeadChecks(ctx, token, pr); err != nil {
		return nil, err
	}
	return pr.toPRInfo(), nil
}
