package github

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github/resource"
	"github.com/flanksource/gavel/pr/model"
)

const prSearchQuery = `query($query: String!, $first: Int!, $after: String) {
  search(query: $query, type: ISSUE, first: $first, after: $after) {
    pageInfo { hasNextPage endCursor }
    issueCount
    nodes {
      ... on PullRequest {
        number
        title
        author { login avatarUrl __typename }
        headRefOid
        headRefName
        baseRefName
        state
        isDraft
        reviewDecision
        mergeable
        autoMergeRequest { mergeMethod enabledAt }
        url
        createdAt
        updatedAt
        repository {
          nameWithOwner
          homepageUrl
          defaultBranchRef { name }
          owner { avatarUrl }
        }
      }
    }
  }
}`

const prSearchQueryWithStatus = `query($query: String!, $first: Int!, $after: String) {
  search(query: $query, type: ISSUE, first: $first, after: $after) {
    pageInfo { hasNextPage endCursor }
    issueCount
    nodes {
      ... on PullRequest {
        number
        title
        author { login avatarUrl __typename }
        headRefOid
        headRefName
        baseRefName
        state
        isDraft
        reviewDecision
        mergeable
        autoMergeRequest { mergeMethod enabledAt }
        url
        createdAt
        updatedAt
        repository {
          nameWithOwner
          homepageUrl
          defaultBranchRef { name }
          owner { avatarUrl }
        }
        commits(last: 1) {
          nodes {
            commit {
              statusCheckRollup {
                contexts(first: 100) {
                  nodes {
                    __typename
                    ... on CheckRun {
                      name
                      status
                      conclusion
                      detailsUrl
                    }
                    ... on StatusContext {
                      context
                      state
                      targetUrl
                    }
                  }
                }
              }
            }
          }
        }
      }
    }
  }
}`

type FailedCheck struct {
	Name        string   `json:"name"`
	DetailsURL  string   `json:"detailsUrl,omitempty"`
	FailedSteps []string `json:"failedSteps,omitempty"`
	LogTail     string   `json:"logTail,omitempty"`
}

type CheckSummary struct {
	Passed   int           `json:"passed"`
	Failed   int           `json:"failed"`
	Running  int           `json:"running"`
	Pending  int           `json:"pending"`
	Failures []FailedCheck `json:"failures,omitempty"`
}

func (cs CheckSummary) PrettySummary() api.Text {
	text := clicky.Text("", "")
	if cs.Passed > 0 {
		text = text.Append(fmt.Sprintf("✓%d", cs.Passed), "text-green-600")
	}
	if cs.Failed > 0 {
		text = text.Append(fmt.Sprintf(" ✗%d", cs.Failed), "text-red-600")
	}
	if cs.Running > 0 {
		text = text.Append(fmt.Sprintf(" ●%d", cs.Running), "text-yellow-600")
	}
	if cs.Pending > 0 {
		text = text.Append(fmt.Sprintf(" ○%d", cs.Pending), "text-gray-500")
	}
	return text
}

func (f FailedCheck) Pretty(indent string) api.Text {
	text := clicky.Text(indent+"✗ ", "text-red-600").Append(f.Name, "text-red-600")
	for _, step := range f.FailedSteps {
		text = text.NewLine().Append(indent+"  ✗ "+step, "text-red-600")
	}
	if f.LogTail != "" {
		for _, line := range strings.Split(strings.TrimSpace(f.LogTail), "\n") {
			if isActionsNoise(line) {
				continue
			}
			text = text.NewLine().Append(indent+"    "+line, "text-gray-500")
		}
	}
	return text
}

func isActionsNoise(line string) bool {
	line = strings.TrimSpace(line)
	return strings.HasPrefix(line, "[command]/usr/bin/git") ||
		strings.HasPrefix(line, "Post job cleanup") ||
		strings.HasPrefix(line, "Node.js 20 actions are deprecated") ||
		strings.HasPrefix(line, "Node.js 16") ||
		strings.HasPrefix(line, "Temporarily overriding HOME") ||
		strings.HasPrefix(line, "Adding repository directory") ||
		strings.HasPrefix(line, "Cleaning up orphan processes") ||
		strings.HasPrefix(line, "http.https://github.com/") ||
		strings.HasPrefix(line, "git version")
}

type PRSearchOptions struct {
	Author      string
	Since       time.Time
	State       string
	All         bool
	Org         string
	Repos       []string // explicit list of owner/repo to search
	Limit       int
	Paginate    bool     // follow every page of a dashboard discovery query
	Status      bool     // include GitHub Actions check status counts
	Verbose     bool     // with --status, enrich failed checks with failing step names
	FetchLogs   bool     // with --status -v, also fetch failing job log tails (extra API quota)
	ShowURL     bool     // show PR URL instead of #number
	ShowAuthor  bool     // show author name (when not filtered to @me)
	IgnoredOrgs []string // orgs to skip when ResolveDefaultOrg picks a default for --all
	// ExcludeAuthors emits a `-author:<login>` qualifier per entry so the
	// search drops those authors at the source (used to keep bot-authored PRs
	// out of the default fetch).
	ExcludeAuthors []string
}

// IsBotAuthor reports whether a PR author login belongs to a bot — GitHub App
// bots end in "[bot]"; some integration accounts just use a "bot" suffix.
func IsBotAuthor(login string) bool {
	return strings.HasSuffix(login, "[bot]") || strings.HasSuffix(login, "bot")
}

// BotExcludeQualifier returns the `author:` value that excludes a bot from a
// search. App bots are matched by their "<login>[bot]" identity (their GraphQL
// login drops that suffix); user-account bots by their plain login. Returns ""
// for non-bots so callers can skip them.
func BotExcludeQualifier(login string, isApp bool) string {
	switch {
	case isApp:
		return login + "[bot]"
	case IsBotAuthor(login):
		return login
	default:
		return ""
	}
}

type searchResponse struct {
	Data   searchData     `json:"data"`
	Errors []graphQLError `json:"errors"`
}

type searchData struct {
	Search searchResult `json:"search"`
}

type searchResult struct {
	PageInfo   graphQLPageInfo `json:"pageInfo"`
	IssueCount int             `json:"issueCount"`
	Nodes      []searchPRNode  `json:"nodes"`
}

type searchPRNode struct {
	HeadSHA        string               `json:"headRefOid"`
	Number         int                  `json:"number"`
	Title          string               `json:"title"`
	Author         graphQLAuthor        `json:"author"`
	HeadRefName    string               `json:"headRefName"`
	BaseRefName    string               `json:"baseRefName"`
	State          string               `json:"state"`
	IsDraft        bool                 `json:"isDraft"`
	ReviewDecision string               `json:"reviewDecision"`
	Mergeable      string               `json:"mergeable"`
	AutoMerge      *model.AutoMergeInfo `json:"autoMergeRequest"`
	URL            string               `json:"url"`
	CreatedAt      time.Time            `json:"createdAt"`
	UpdatedAt      time.Time            `json:"updatedAt"`
	Repository     struct {
		NameWithOwner string `json:"nameWithOwner"`
		HomepageURL   string `json:"homepageUrl"`
		Owner         struct {
			AvatarURL string `json:"avatarUrl"`
		} `json:"owner"`
		DefaultBranchRef struct {
			Name string `json:"name"`
		} `json:"defaultBranchRef"`
	} `json:"repository"`
	Commits graphQLCommits `json:"commits"`
}

type PRListItem struct {
	// Provider is the PR's host, a todos/types PRProvider; empty is GitHub, which search finds.
	Provider        string `json:"provider,omitempty"`
	HeadSHA         string `json:"headSha,omitempty"`
	Number          int    `json:"number"`
	Title           string `json:"title"`
	Author          string `json:"author"`
	AuthorAvatarURL string `json:"authorAvatarUrl,omitempty"`
	Repo            string `json:"repo"`
	RepoAvatarURL   string `json:"repoAvatarUrl,omitempty"`
	RepoHomepageURL string `json:"repoHomepageUrl,omitempty"`
	// RepoDefaultBranch lets a row leave out a target that is just the default.
	RepoDefaultBranch string `json:"repoDefaultBranch,omitempty"`
	Source            string `json:"source"`
	Target            string `json:"target"`
	State             string `json:"state"`
	IsDraft           bool   `json:"isDraft"`
	ReviewDecision    string `json:"reviewDecision,omitempty"`
	Mergeable         string `json:"mergeable,omitempty"`
	// AutoMerge is set while GitHub is to merge the PR on its own once its requirements pass.
	AutoMerge *model.AutoMergeInfo `json:"autoMerge,omitempty"`
	URL       string               `json:"url"`
	CreatedAt time.Time            `json:"createdAt,omitzero"`
	UpdatedAt time.Time            `json:"updatedAt"`
	// AuthorIsApp is true when the author is a GitHub App bot (GraphQL
	// __typename "Bot"), whose login lacks the "[bot]" suffix that the search
	// API needs to match it. Lets callers build a correct `-author:` exclusion.
	AuthorIsApp bool          `json:"authorIsApp,omitempty"`
	IsCurrent   bool          `json:"isCurrent,omitempty"`
	Ahead       int           `json:"ahead,omitempty"`
	Behind      int           `json:"behind,omitempty"`
	CheckStatus *CheckSummary `json:"checkStatus,omitempty"`
	ShowURL     bool          `json:"-"`
	ShowAuthor  bool          `json:"-"`
}

type PRSearchResults []PRListItem

func buildSearchQueryBase(searchOpts PRSearchOptions) []string {
	parts := []string{"is:pr"}

	if searchOpts.Author != "" {
		parts = append(parts, "author:"+searchOpts.Author)
	}

	for _, login := range searchOpts.ExcludeAuthors {
		parts = append(parts, "-author:"+login)
	}

	switch searchOpts.State {
	case "closed":
		parts = append(parts, "is:closed")
	case "merged":
		parts = append(parts, "is:merged")
	case "all":
		// no state filter
	default:
		parts = append(parts, "is:open")
	}

	if !searchOpts.Paginate && !searchOpts.Since.IsZero() {
		parts = append(parts, fmt.Sprintf("updated:>%s", searchOpts.Since.UTC().Format(time.RFC3339)))
	}

	return parts
}

func buildSearchQuery(opts Options, searchOpts PRSearchOptions, baseURL string) (string, error) {
	parts := buildSearchQueryBase(searchOpts)

	if searchOpts.All {
		org := searchOpts.Org
		if org == "" {
			// Ask GitHub for the user's default org rather than parsing
			// the local git remote — makes `--all` work from any directory
			// (CI, tmp checkouts, a fresh daemon bind-mount) and falls
			// back to the user's own login for solo developers.
			resolved, err := resolveDefaultOrg(opts, baseURL, searchOpts.IgnoredOrgs)
			if err != nil {
				return "", fmt.Errorf("cannot determine default org (use --org): %w", err)
			}
			org = resolved
		}
		parts = append(parts, "org:"+org)
	} else {
		repo, err := opts.resolveRepo()
		if err != nil {
			return "", err
		}
		parts = append(parts, "repo:"+repo)
	}

	return strings.Join(parts, " "), nil
}

// buildSearchQueryForRepos emits a single search expression with one
// `repo:<owner>/<name>` qualifier per supplied repo. GitHub search accepts
// multiple repo qualifiers in a single query; this lets callers coalesce
// what would otherwise be N separate GraphQL requests.
func buildSearchQueryForRepos(repos []string, searchOpts PRSearchOptions) string {
	parts := buildSearchQueryBase(searchOpts)
	for _, r := range repos {
		parts = append(parts, "repo:"+r)
	}
	return strings.Join(parts, " ")
}

func SearchPRs(opts Options, searchOpts PRSearchOptions) (PRSearchResults, *RateLimit, error) {
	if err := opts.context().Err(); err != nil {
		return nil, nil, err
	}
	if searchOpts.All && len(searchOpts.Repos) == 0 {
		opts.owner = searchOpts.Org
	}
	token, err := opts.token()
	if err != nil {
		return nil, nil, err
	}

	multi := len(searchOpts.Repos) > 0
	var query string
	if multi {
		query = buildSearchQueryForRepos(searchOpts.Repos, searchOpts)
	} else {
		queryOptions := opts
		queryOptions.Token, queryOptions.TokenSource = token, nil
		query, err = buildSearchQuery(queryOptions, searchOpts, githubAPIBase())
		if err != nil {
			return nil, nil, err
		}
	}

	id := fmt.Sprintf("%t:%t:%t:%d:%s:%q", multi, searchOpts.Paginate, searchOpts.Status, searchOpts.Limit, searchOpts.Since.UTC().Format(time.RFC3339), query)
	request := resource.Request{Name: "pull-request-searches", Scope: opts.readScope(token), ID: id, TTL: 5 * time.Second, Force: true}
	result, err := resource.Read(opts.context(), request, func(ctx context.Context) (prSearchRead, error) {
		return readPRSearch(ctx, token, query, searchOpts)
	})
	if err != nil {
		if limited, ok := errors.AsType[*rateLimitError](err); ok {
			return nil, limited.limit, limited.cause
		}
		return nil, nil, err
	}

	for i := range result.Items {
		result.Items[i].ShowURL = searchOpts.ShowURL
		result.Items[i].ShowAuthor = searchOpts.ShowAuthor
	}
	if !multi && searchOpts.Verbose && searchOpts.Status {
		enrichFailedChecks(opts, result.Items, searchOpts.FetchLogs)
	}
	if !multi && !searchOpts.All {
		markCurrentBranch(opts, result.Items)
	}
	return result.Items, result.Rate, nil
}

type prSearchRead struct {
	Items PRSearchResults
	Rate  *RateLimit
}

func readPRSearch(ctx context.Context, token, query string, opts PRSearchOptions) (prSearchRead, error) {
	var result prSearchRead
	var err error
	if len(opts.Repos) > 0 {
		result.Items, result.Rate, err = searchMultipleRepos(ctx, token, opts)
	} else {
		result.Items, result.Rate, err = executeSearch(ctx, token, query, opts)
	}
	if err != nil {
		return prSearchRead{}, &rateLimitError{limit: result.Rate, cause: err}
	}
	return result, nil
}

// searchMultipleRepos collapses multi-repo searches into a single GraphQL
// call by combining multiple `repo:owner/name` qualifiers into one query string.
// GitHub's search API accepts any number of repo qualifiers; to stay within
// practical URL/query length limits we chunk into batches of maxReposPerQuery.
// Per-repo result limit is enforced client-side since `first:` is shared.
func searchMultipleRepos(ctx context.Context, token string, searchOpts PRSearchOptions) (PRSearchResults, *RateLimit, error) {
	const maxReposPerQuery = 20
	var all PRSearchResults
	var discovered prSearchResultSet
	var lastRL *RateLimit
	through := time.Now().UTC().Truncate(time.Second)

	chunks := chunkRepos(searchOpts.Repos, maxReposPerQuery)
	for _, chunk := range chunks {
		if searchOpts.Paginate && searchRateExhausted(lastRL) {
			return nil, lastRL, fmt.Errorf("PR discovery rate limit exhausted before searching %v", chunk)
		}
		queryString := buildSearchQueryForRepos(chunk, searchOpts)
		// Scale the first: limit so a chunk of N repos can return up to N×baseLimit.
		chunkOpts := searchOpts
		baseLimit := chunkOpts.Limit
		if baseLimit <= 0 {
			baseLimit = 50
		}
		chunkOpts.Limit = min(100, baseLimit*len(chunk))

		items, rl, err := executeSearchThrough(ctx, token, queryString, chunkOpts, through)
		if err != nil {
			return nil, rl, fmt.Errorf("discover PRs in %v: %w", chunk, err)
		}
		if searchOpts.Paginate {
			discovered.add(items)
		} else {
			all = append(all, items...)
		}
		if rl != nil {
			lastRL = rl
		}
	}
	if searchOpts.Paginate {
		return discovered.items, lastRL, nil
	}
	return all, lastRL, nil
}

func chunkRepos(repos []string, size int) [][]string {
	if size <= 0 || len(repos) <= size {
		return [][]string{repos}
	}
	var chunks [][]string
	for i := 0; i < len(repos); i += size {
		end := min(i+size, len(repos))
		chunks = append(chunks, repos[i:end])
	}
	return chunks
}

func (page searchResult) items(searchOpts PRSearchOptions) PRSearchResults {
	if len(page.Nodes) == 0 {
		return nil
	}
	items := make(PRSearchResults, 0, len(page.Nodes))
	for _, node := range page.Nodes {
		item := PRListItem{
			Number:            node.Number,
			HeadSHA:           node.HeadSHA,
			Title:             node.Title,
			Author:            node.Author.Login,
			AuthorAvatarURL:   node.Author.AvatarURL,
			AuthorIsApp:       node.Author.TypeName == "Bot",
			Repo:              node.Repository.NameWithOwner,
			RepoAvatarURL:     node.Repository.Owner.AvatarURL,
			RepoHomepageURL:   node.Repository.HomepageURL,
			RepoDefaultBranch: node.Repository.DefaultBranchRef.Name,
			Source:            node.HeadRefName,
			Target:            node.BaseRefName,
			State:             node.State,
			IsDraft:           node.IsDraft,
			ReviewDecision:    node.ReviewDecision,
			Mergeable:         node.Mergeable,
			AutoMerge:         node.AutoMerge,
			URL:               node.URL,
			CreatedAt:         node.CreatedAt,
			UpdatedAt:         node.UpdatedAt,
		}
		if searchOpts.Status {
			item.CheckStatus = computeCheckSummary(node)
		}
		item.ShowURL = searchOpts.ShowURL
		item.ShowAuthor = searchOpts.ShowAuthor
		items = append(items, item)
	}

	return items
}

func computeCheckSummary(node searchPRNode) *CheckSummary {
	if len(node.Commits.Nodes) == 0 {
		return nil
	}
	return summarizeRollup(node.Commits.Nodes[0].Commit.StatusCheckRollup)
}

func enrichFailedChecks(opts Options, items PRSearchResults, fetchLogs bool) {
	// Multiple failed checks across different PRs frequently point at the
	// same workflow run. Memoize so each run is fetched at most once per call.
	runCache := make(map[int64]*model.WorkflowRun)
	for i := range items {
		if items[i].CheckStatus == nil {
			continue
		}
		checks := make(model.StatusChecks, len(items[i].CheckStatus.Failures))
		for j, failure := range items[i].CheckStatus.Failures {
			checks[j] = model.StatusCheck{Status: "COMPLETED", DetailsURL: failure.DetailsURL}
		}
		for j := range items[i].CheckStatus.Failures {
			f := &items[i].CheckStatus.Failures[j]
			if f.DetailsURL == "" {
				continue
			}
			runID, err := ExtractRunID(f.DetailsURL)
			if err != nil {
				continue
			}
			run, ok := runCache[runID]
			if !ok {
				run, err = FetchRunJobs(opts, runID, RunLogOptions{FetchLogs: fetchLogs, TailLines: 20, Checks: checks})
				if err != nil {
					logger.Warnf("failed to fetch run %d: %v", runID, err)
					runCache[runID] = nil
					continue
				}
				runCache[runID] = run
			}
			if run == nil {
				continue
			}
			for _, job := range run.Jobs {
				if !model.IsFailureConclusion(job.Conclusion) {
					continue
				}
				for _, step := range job.Steps {
					if strings.EqualFold(step.Conclusion, "failure") {
						f.FailedSteps = append(f.FailedSteps, step.Name)
						if step.Logs != "" {
							f.LogTail = step.Logs
						}
					}
				}
				if f.LogTail == "" && job.Logs != "" {
					f.LogTail = job.Logs
				}
			}
		}
	}
}

func markCurrentBranch(opts Options, items PRSearchResults) {
	branch, err := opts.currentBranch()
	if err != nil || branch == "" {
		return
	}

	for i := range items {
		if items[i].Source == branch {
			items[i].IsCurrent = true
			items[i].Ahead, items[i].Behind = getAheadBehind(opts, items[i].Target)
			break
		}
	}
}

func getAheadBehind(opts Options, target string) (ahead, behind int) {
	cmd := exec.Command("git", "rev-list", "--left-right", "--count",
		fmt.Sprintf("origin/%s...HEAD", target))
	if opts.WorkDir != "" {
		cmd.Dir = opts.WorkDir
	}
	out, err := cmd.Output()
	if err != nil {
		return 0, 0
	}
	parts := strings.Fields(strings.TrimSpace(string(out)))
	if len(parts) != 2 {
		return 0, 0
	}
	behind, _ = strconv.Atoi(parts[0])
	ahead, _ = strconv.Atoi(parts[1])
	return ahead, behind
}

func StateIcon(state string, isDraft bool) api.Text {
	if isDraft {
		return clicky.Text("○", "text-gray-500")
	}
	switch state {
	case "OPEN":
		return clicky.Text("●", "text-green-600")
	case "MERGED":
		return clicky.Text("●", "text-purple-600")
	case "CLOSED":
		return clicky.Text("●", "text-red-600")
	default:
		return clicky.Text("?", "text-gray-500")
	}
}

func (item PRListItem) Pretty() api.Text {
	return item.prettyWithIndent("  ", true)
}

func (item PRListItem) prettyWithIndent(indent string, showRepo bool) api.Text {
	text := clicky.Text(indent, "")

	if item.IsCurrent {
		text = text.Append("→ ", "text-yellow-600")
	}

	text = text.Add(StateIcon(item.State, item.IsDraft))

	if showRepo && item.Repo != "" {
		parts := strings.SplitN(item.Repo, "/", 2)
		repoName := item.Repo
		if len(parts) == 2 {
			repoName = parts[1]
		}
		text = text.Append(" "+repoName, "font-bold text-cyan-600")
	}

	if item.ShowURL {
		text = text.Append(" "+item.URL, "text-gray-500")
	} else {
		text = text.Append(fmt.Sprintf(" #%d", item.Number), "text-gray-500")
	}
	if item.ShowAuthor {
		text = text.Append(" @"+item.Author, "text-blue-600")
	}
	text = text.Append(" "+item.Title, "")

	if item.IsDraft {
		text = text.Append(" DRAFT", "text-gray-500")
	}
	if item.ReviewDecision != "" {
		text = text.Append(" "+item.ReviewDecision, model.ReviewStyle(item.ReviewDecision))
	}

	text = text.Append(" "+item.Source, "text-cyan-600").
		Append(" → ", "text-gray-500").
		Append(item.Target, "text-cyan-600")

	if item.IsCurrent && (item.Ahead > 0 || item.Behind > 0) {
		text = text.Append(fmt.Sprintf(" ↑%d↓%d", item.Ahead, item.Behind), "text-yellow-600")
	}

	if item.CheckStatus != nil {
		text = text.Append(" ", "").Add(item.CheckStatus.PrettySummary())
		for _, f := range item.CheckStatus.Failures {
			text = text.NewLine().Add(f.Pretty(indent + "    "))
		}
	}

	return text
}

// prListDivider is the horizontal rule drawn between PR entries so each PR reads
// as a distinct block rather than a run-on list.
const prListDivider = "  ────────────────"

func (r PRSearchResults) Pretty() api.Text {
	if len(r) == 0 {
		return clicky.Text("No pull requests found", "text-gray-500")
	}

	if !r.hasMultipleRepos() {
		text := clicky.Text(fmt.Sprintf("Pull Requests (%d)", len(r)), "font-bold")
		for i, item := range r {
			if i > 0 {
				text = text.NewLine().Append(prListDivider, "text-gray-500")
			}
			text = text.NewLine().Add(item.Pretty())
		}
		return text
	}

	text := clicky.Text(fmt.Sprintf("Pull Requests (%d)", len(r)), "font-bold")
	groups := r.groupByRepo()
	for _, g := range groups {
		repoName := g.repo
		if parts := strings.SplitN(g.repo, "/", 2); len(parts) == 2 {
			repoName = parts[1]
		}
		text = text.NewLine().Append(fmt.Sprintf("\n  %s (%d)", repoName, len(g.items)), "font-bold text-cyan-600")
		for i, item := range g.items {
			if i > 0 {
				text = text.NewLine().Append(prListDivider, "text-gray-500")
			}
			text = text.NewLine().Add(item.prettyWithIndent("      ", false))
		}
	}
	return text
}

type repoGroup struct {
	repo  string
	items []PRListItem
}

func (r PRSearchResults) hasMultipleRepos() bool {
	if len(r) <= 1 {
		return false
	}
	first := r[0].Repo
	for _, item := range r[1:] {
		if item.Repo != first {
			return true
		}
	}
	return false
}

func (r PRSearchResults) groupByRepo() []repoGroup {
	order := make([]string, 0)
	groups := make(map[string]*repoGroup)
	for _, item := range r {
		if _, ok := groups[item.Repo]; !ok {
			order = append(order, item.Repo)
			groups[item.Repo] = &repoGroup{repo: item.Repo}
		}
		groups[item.Repo].items = append(groups[item.Repo].items, item)
	}
	result := make([]repoGroup, len(order))
	for i, repo := range order {
		result[i] = *groups[repo]
	}
	return result
}
