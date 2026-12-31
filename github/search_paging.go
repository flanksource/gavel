package github

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github/activity"
	"github.com/flanksource/gavel/github/resource"
)

const githubSearchResultCap = 1000

var errIncompletePRDiscovery = errors.New("incomplete PR discovery")

type prSearch struct {
	ctx   resource.LoadContext
	token string
	query string
	opts  PRSearchOptions
	rate  *RateLimit
}

func executeSearch(ctx resource.LoadContext, token, queryString string, opts PRSearchOptions) (PRSearchResults, *RateLimit, error) {
	return executeSearchThrough(ctx, token, queryString, opts, time.Now().UTC().Truncate(time.Second))
}

func executeSearchThrough(ctx resource.LoadContext, token, queryString string, opts PRSearchOptions, through time.Time) (PRSearchResults, *RateLimit, error) {
	if opts.Limit <= 0 || opts.Limit > 100 {
		opts.Limit = 50
	}
	search := prSearch{ctx: ctx, token: token, query: prSearchQuery, opts: opts}
	if opts.Status {
		search.query = prSearchQueryWithStatus
	}
	if !opts.Paginate {
		page, err := search.page(queryString, nil)
		return page.items(opts), search.rate, err
	}
	queryString += " sort:updated-desc"
	window := prUpdatedWindow{since: opts.Since.UTC().Truncate(time.Second), through: through}
	if through.Before(window.since) {
		return nil, nil, nil
	}
	var results prSearchResultSet
	if err := search.discover(queryString, window, &results); err != nil {
		return nil, search.rate, err
	}
	return results.items, search.rate, nil
}

type prUpdatedWindow struct {
	since   time.Time
	through time.Time
}

func (w prUpdatedWindow) qualifier() string {
	return "updated:" + w.since.Format(time.RFC3339) + ".." + w.through.Format(time.RFC3339)
}

func (s *prSearch) discover(query string, window prUpdatedWindow, results *prSearchResultSet) error {
	boundedQuery := query
	if !window.since.IsZero() {
		boundedQuery += " " + window.qualifier()
	}
	items, err := s.readPages(boundedQuery)
	if err == nil {
		results.add(items)
		return nil
	}
	if !errors.Is(err, errIncompletePRDiscovery) {
		return err
	}
	if window.since.IsZero() {
		return fmt.Errorf("%w: cannot subdivide a search without a since timestamp", err)
	}
	if !window.since.Before(window.through) {
		return fmt.Errorf("%w in the single-second window %s", err, window.since.Format(time.RFC3339))
	}
	// GitHub's timestamp ranges include both ends at second precision.
	midpoint := time.Unix(window.since.Unix()+(window.through.Unix()-window.since.Unix())/2, 0).UTC()
	if err := s.discover(query, prUpdatedWindow{since: midpoint.Add(time.Second), through: window.through}, results); err != nil {
		return err
	}
	return s.discover(query, prUpdatedWindow{since: window.since, through: midpoint}, results)
}

func (s *prSearch) readPages(query string) (PRSearchResults, error) {
	var results prSearchResultSet
	var after *string
	seen := map[string]bool{}
	count, fetched := 0, 0
	for {
		page, err := s.page(query, after)
		if err != nil {
			return nil, err
		}
		count = max(count, page.IssueCount)
		fetched += len(page.Nodes)
		if count > githubSearchResultCap || (fetched >= githubSearchResultCap && page.PageInfo.HasNextPage) {
			return nil, fmt.Errorf("%w: search exceeded the %d-result cap (%d reported)", errIncompletePRDiscovery, githubSearchResultCap, count)
		}
		for _, node := range page.Nodes {
			if node.Number < 1 {
				return nil, fmt.Errorf("PR discovery returned a search node without a pull request number")
			}
		}
		results.add(page.items(s.opts))
		if !page.PageInfo.HasNextPage {
			if count > len(results.items) {
				return nil, fmt.Errorf("%w: got %d of %d unique pull requests", errIncompletePRDiscovery, len(results.items), count)
			}
			return results.items, nil
		}
		cursor := page.PageInfo.EndCursor
		if cursor == "" || seen[cursor] || len(page.Nodes) == 0 {
			return nil, fmt.Errorf("invalid PR discovery cursor after %d records", len(results.items))
		}
		seen[cursor] = true
		after = &cursor
	}
}

func (s *prSearch) page(query string, after *string) (searchResult, error) {
	if searchRateExhausted(s.rate) {
		return searchResult{}, fmt.Errorf("PR discovery rate limit exhausted")
	}
	logger.Tracef("searching PRs via GraphQL: %s", query)
	body, rate, err := readGraphQL(s.ctx, s.token, graphqlEndpoint(), activity.KindSearch, s.query, map[string]any{
		"query": query, "first": s.opts.Limit, "after": after,
	})
	if rate != nil {
		s.rate = rate
	}
	if err != nil {
		return searchResult{}, err
	}
	var response searchResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return searchResult{}, fmt.Errorf("parse search response: %w", err)
	}
	if response.Data.Search.Nodes == nil {
		return searchResult{}, fmt.Errorf("PR search response is missing search nodes")
	}
	return response.Data.Search, nil
}

func searchRateExhausted(rate *RateLimit) bool { return rate != nil && rate.Remaining <= 0 }

type prSearchKey struct {
	repo   string
	number int
}

type prSearchResultSet struct {
	items     PRSearchResults
	positions map[prSearchKey]int
}

func (s *prSearchResultSet) add(items PRSearchResults) {
	if len(items) == 0 {
		return
	}
	if s.positions == nil {
		s.positions = make(map[prSearchKey]int, len(items))
	}
	for _, item := range items {
		key := prSearchKey{repo: strings.ToLower(item.Repo), number: item.Number}
		index, exists := s.positions[key]
		if !exists {
			s.positions[key] = len(s.items)
			s.items = append(s.items, item)
		} else if item.UpdatedAt.After(s.items[index].UpdatedAt) {
			s.items[index] = item
		}
	}
}
