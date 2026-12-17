package github

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github/activity"
	"github.com/flanksource/gavel/pr/model"
)

const prByNumberQuery = `query($owner: String!, $repo: String!, $number: Int!) {
  repository(owner: $owner, name: $repo) {
    pullRequest(number: $number) {
      ...prFields
    }
  }
}
`

const prByBranchQuery = `query($owner: String!, $repo: String!, $branch: String!) {
  repository(owner: $owner, name: $repo) {
    pullRequests(headRefName: $branch, states: OPEN, first: 1) {
      nodes {
        ...prFields
      }
    }
  }
}
`

const branchProtectionFields = `branchProtectionRule {
      requiredStatusCheckContexts requiredApprovingReviewCount requiresApprovingReviews
      requiresConversationResolution requiresCommitSignatures requiresStrictStatusChecks
    }`

const prFragment = `fragment prFields on PullRequest {
  id
  number
  title
  body
  author { login avatarUrl }
  headRefName
  baseRefName
  state
  isDraft
  reviewDecision
  mergeable
  mergeStateStatus
  autoMergeRequest { mergeMethod enabledAt }
  headRefOid
  headRepository { url }
  baseRef {
    target { oid }
    %s
  }
  url
  updatedAt
  additions
  deletions
  changedFiles
  commits(last: 100) {
    totalCount
    nodes {
      commit {
        id
        oid
        messageHeadline
        messageBody
        committedDate
        author { name user { login avatarUrl } }
        additions
        deletions
        changedFilesIfAvailable
        statusCheckRollup {
          contexts(first: 100) {
            pageInfo { hasNextPage endCursor }
            nodes {
              __typename
              ... on CheckRun {
                id
                name
                status
                conclusion
                detailsUrl
                checkSuite {
                  app { slug }
                  workflowRun {
                    workflow {
                      name
                    }
                  }
                }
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
  files(first: 100) {
    nodes {
      path
      additions
      deletions
      changeType
    }
  }
  comments(last: 100) {
    pageInfo { hasPreviousPage startCursor }
    nodes {
      databaseId
      body
      author { login avatarUrl }
      url
      createdAt
    }
  }
  reviews(last: 100) {
    nodes {
      databaseId
      body
      author { login avatarUrl }
      url
      createdAt
    }
  }
  reviewThreads(first: 50) {
    pageInfo { hasNextPage endCursor }
    nodes {
      id
      viewerCanResolve
      isResolved
      isOutdated
      comments(first: 10) {
        pageInfo { hasNextPage endCursor }
        nodes {
          databaseId
          body
          author { login avatarUrl }
          path
          line
          url
          createdAt
        }
      }
    }
  }
}`

// GraphQL response types

type graphQLResponse struct {
	Data   graphQLData    `json:"data"`
	Errors []graphQLError `json:"errors"`
}

type graphQLError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
	Path    []any  `json:"path"`
}

type graphQLData struct {
	Repository graphQLRepository `json:"repository"`
}

type graphQLRepository struct {
	PullRequest  *graphQLPR           `json:"pullRequest"`
	PullRequests *graphQLPRConnection `json:"pullRequests"`
}

type graphQLPRConnection struct {
	Nodes []graphQLPR `json:"nodes"`
}

type graphQLPR struct {
	AutoMerge      *model.AutoMergeInfo `json:"autoMergeRequest"`
	ID             string               `json:"id"`
	Number         int                  `json:"number"`
	Title          string               `json:"title"`
	Body           string               `json:"body"`
	Author         graphQLAuthor        `json:"author"`
	HeadRefName    string               `json:"headRefName"`
	BaseRefName    string               `json:"baseRefName"`
	State          string               `json:"state"`
	IsDraft        bool                 `json:"isDraft"`
	ReviewDecision string               `json:"reviewDecision"`
	Mergeable      string               `json:"mergeable"`
	MergeState     string               `json:"mergeStateStatus"`
	HeadRefOid     string               `json:"headRefOid"`
	HeadRepository struct {
		URL string `json:"url"`
	} `json:"headRepository"`
	BaseRef       *graphQLRef          `json:"baseRef"`
	URL           string               `json:"url"`
	UpdatedAt     time.Time            `json:"updatedAt"`
	Additions     int                  `json:"additions"`
	Deletions     int                  `json:"deletions"`
	ChangedFiles  int                  `json:"changedFiles"`
	Commits       graphQLCommits       `json:"commits"`
	Files         graphQLFileList      `json:"files"`
	Comments      graphQLCommentList   `json:"comments"`
	Reviews       graphQLCommentList   `json:"reviews"`
	ReviewThreads graphQLReviewThreads `json:"reviewThreads"`
}

// graphQLRef carries a branch's current tip. The PR's own `baseRefOid` is the
// base recorded when the PR last synchronized, not where the branch is now — so
// merging against it reports a clean merge for a PR GitHub calls CONFLICTING.
// `baseRef.target.oid` is the live tip and the commit GitHub actually merges into.
type graphQLRef struct {
	Protection *model.BranchProtectionInfo `json:"branchProtectionRule"`
	Target     struct {
		OID string `json:"oid"`
	} `json:"target"`
}

type graphQLCommentList struct {
	PageInfo graphQLPageInfo      `json:"pageInfo"`
	Nodes    []graphQLCommentNode `json:"nodes"`
}

type graphQLCommentNode struct {
	DatabaseID int64         `json:"databaseId"`
	Body       string        `json:"body"`
	Author     graphQLAuthor `json:"author"`
	URL        string        `json:"url"`
	CreatedAt  time.Time     `json:"createdAt"`
}

type graphQLReviewThreads struct {
	PageInfo graphQLPageInfo           `json:"pageInfo"`
	Nodes    []graphQLReviewThreadNode `json:"nodes"`
}

type graphQLReviewThreadNode struct {
	ID         string `json:"id"`
	CanResolve bool   `json:"viewerCanResolve"`
	IsResolved bool   `json:"isResolved"`
	IsOutdated bool   `json:"isOutdated"`
	Comments   struct {
		PageInfo graphQLPageInfo            `json:"pageInfo"`
		Nodes    []graphQLThreadCommentNode `json:"nodes"`
	} `json:"comments"`
}

type graphQLThreadCommentNode struct {
	DatabaseID int64         `json:"databaseId"`
	Body       string        `json:"body"`
	Author     graphQLAuthor `json:"author"`
	Path       string        `json:"path"`
	Line       int           `json:"line"`
	URL        string        `json:"url"`
	CreatedAt  time.Time     `json:"createdAt"`
}

type graphQLAuthor struct {
	Login     string `json:"login"`
	AvatarURL string `json:"avatarUrl"`
	// TypeName is GraphQL's __typename: "Bot" for GitHub App bots (whose login
	// lacks the "[bot]" suffix the search API expects), "User" otherwise.
	TypeName string `json:"__typename"`
}

type graphQLCommits struct {
	TotalCount int                 `json:"totalCount"`
	Nodes      []graphQLCommitNode `json:"nodes"`
}

type graphQLCommitNode struct {
	Commit graphQLCommit `json:"commit"`
}

type graphQLCommit struct {
	ID                      string                    `json:"id"`
	OID                     string                    `json:"oid"`
	MessageHeadline         string                    `json:"messageHeadline"`
	MessageBody             string                    `json:"messageBody"`
	CommittedDate           time.Time                 `json:"committedDate"`
	Author                  graphQLCommitAuthor       `json:"author"`
	Additions               int                       `json:"additions"`
	Deletions               int                       `json:"deletions"`
	ChangedFilesIfAvailable *int                      `json:"changedFilesIfAvailable"`
	StatusCheckRollup       *graphQLStatusCheckRollup `json:"statusCheckRollup"`
}

type graphQLCommitAuthor struct {
	Name string         `json:"name"`
	User *graphQLAuthor `json:"user"`
}

type graphQLFileList struct {
	Nodes []graphQLFileNode `json:"nodes"`
}

type graphQLFileNode struct {
	Path       string `json:"path"`
	Additions  int    `json:"additions"`
	Deletions  int    `json:"deletions"`
	ChangeType string `json:"changeType"`
}

type graphQLStatusCheckRollup struct {
	Contexts graphQLContexts `json:"contexts"`
}

type graphQLContexts struct {
	PageInfo graphQLPageInfo    `json:"pageInfo"`
	Nodes    []graphQLCheckNode `json:"nodes"`
}

type graphQLCheckNode struct {
	Required   *bool              `json:"isRequired"`
	ID         string             `json:"id"`
	Typename   string             `json:"__typename"`
	Name       string             `json:"name"`
	Status     string             `json:"status"`
	Conclusion *string            `json:"conclusion"`
	DetailsURL string             `json:"detailsUrl"`
	CheckSuite *graphQLCheckSuite `json:"checkSuite"`
	Context    string             `json:"context"`
	State      string             `json:"state"`
	TargetURL  string             `json:"targetUrl"`
}

type graphQLCheckSuite struct {
	App *struct {
		Slug string `json:"slug"`
	} `json:"app"`
	WorkflowRun *graphQLWorkflowRun `json:"workflowRun"`
}

type graphQLWorkflowRun struct {
	Workflow graphQLWorkflow `json:"workflow"`
}

type graphQLWorkflow struct {
	Name string `json:"name"`
}

func (pr graphQLPR) toPRInfo() *model.PRInfo {
	info := &model.PRInfo{
		AutoMerge:         pr.AutoMerge,
		NodeID:            pr.ID,
		Number:            pr.Number,
		Title:             pr.Title,
		Body:              pr.Body,
		Author:            model.PRAuthor{Login: pr.Author.Login, AvatarURL: pr.Author.AvatarURL},
		HeadRefName:       pr.HeadRefName,
		BaseRefName:       pr.BaseRefName,
		State:             pr.State,
		IsDraft:           pr.IsDraft,
		ReviewDecision:    pr.ReviewDecision,
		Mergeable:         pr.Mergeable,
		MergeState:        pr.MergeState,
		HeadRefOID:        pr.HeadRefOid,
		HeadRepositoryURL: pr.HeadRepository.URL,
		URL:               pr.URL,
		UpdatedAt:         pr.UpdatedAt,
		Additions:         pr.Additions,
		Deletions:         pr.Deletions,
		ChangedFiles:      pr.ChangedFiles,
	}

	// baseRef is null once the base branch is deleted, which leaves the merge
	// undefined rather than clean — an empty OID is what conflict detection
	// reports as unavailable.
	if pr.BaseRef != nil {
		info.BranchProtection = pr.BaseRef.Protection
		info.BaseRefOID = pr.BaseRef.Target.OID
	}

	// Use the last commit's statusCheckRollup for status checks (most recent).
	if len(pr.Commits.Nodes) > 0 {
		lastCommit := pr.Commits.Nodes[len(pr.Commits.Nodes)-1]
		rollup := lastCommit.Commit.StatusCheckRollup
		if rollup != nil {
			for _, node := range rollup.Contexts.Nodes {
				info.StatusCheckRollup = append(info.StatusCheckRollup, node.toStatusCheck())
			}
		}
	}
	if pr.BaseRef != nil && pr.BaseRef.Protection != nil {
		for _, name := range pr.BaseRef.Protection.RequiredContexts {
			found := false
			for _, check := range info.StatusCheckRollup {
				if check.Name == name {
					found = true
					break
				}
			}
			if !found {
				info.StatusCheckRollup = append(info.StatusCheckRollup, model.StatusCheck{Name: name, Status: "QUEUED"})
			}
		}
	}

	// Populate commit list.
	for _, cn := range pr.Commits.Nodes {
		c := cn.Commit
		ci := model.PRCommitInfo{
			OID:             c.OID,
			MessageHeadline: c.MessageHeadline,
			MessageBody:     c.MessageBody,
			CommittedDate:   c.CommittedDate.Format(time.RFC3339),
			Additions:       c.Additions,
			Deletions:       c.Deletions,
		}
		if c.ChangedFilesIfAvailable != nil {
			ci.ChangedFiles = *c.ChangedFilesIfAvailable
		}
		if c.Author.User != nil {
			ci.AuthorLogin = c.Author.User.Login
			ci.AuthorAvatarURL = c.Author.User.AvatarURL
		}
		if c.Author.Name != "" {
			ci.AuthorName = c.Author.Name
		}
		info.PRCommits = append(info.PRCommits, ci)
	}

	// Populate changed files list.
	for _, f := range pr.Files.Nodes {
		info.PRFiles = append(info.PRFiles, model.PRFileInfo(f))
	}

	// Flatten issue-level comments and top-level review bodies into Comments.
	// Preserves the behavior of the former FetchPRComments which concatenated
	// the three REST endpoints (issues, reviews, review-comments).
	for _, c := range pr.Comments.Nodes {
		comment := c.toPRComment()
		comment.IsIssueComment = true
		info.Comments = append(info.Comments, comment)
	}
	for _, r := range pr.Reviews.Nodes {
		if r.Body == "" {
			continue
		}
		info.Comments = append(info.Comments, r.toPRComment())
	}
	// Inline review comments come from reviewThreads — each thread's comments
	// carry the path/line context and the thread's resolved/outdated state.
	for _, thread := range pr.ReviewThreads.Nodes {
		for _, c := range thread.Comments.Nodes {
			comment := model.PRComment{
				ThreadID:   thread.ID,
				CanResolve: thread.CanResolve,
				ID:         c.DatabaseID,
				Body:       c.Body,
				Author:     c.Author.Login,
				AvatarURL:  c.Author.AvatarURL,
				URL:        c.URL,
				CreatedAt:  c.CreatedAt,
				Path:       c.Path,
				Line:       c.Line,
				IsResolved: thread.IsResolved,
				IsOutdated: thread.IsOutdated,
				// Set here and nowhere else: this is the only code that knows a
				// comment came from a resolvable thread. mergeThreadState joins
				// on ID across two independent GitHub ID spaces, so inferring it
				// there would be a guess.
				IsReviewThread: true,
			}
			info.Comments = append(info.Comments, comment)
			info.ReviewThreads = append(info.ReviewThreads, comment)
		}
	}

	return info
}

func (c graphQLCommentNode) toPRComment() model.PRComment {
	return model.PRComment{
		ID:        c.DatabaseID,
		Body:      c.Body,
		Author:    c.Author.Login,
		AvatarURL: c.Author.AvatarURL,
		URL:       c.URL,
		CreatedAt: c.CreatedAt,
	}
}

func (n graphQLCheckNode) toStatusCheck() model.StatusCheck {
	if n.Typename == "CheckRun" {
		return n.checkRunToStatusCheck()
	}
	return n.statusContextToStatusCheck()
}

func (n graphQLCheckNode) checkRunToStatusCheck() model.StatusCheck {
	sc := model.StatusCheck{
		NodeID:     n.ID,
		Name:       n.Name,
		Status:     strings.ToUpper(n.Status),
		DetailsURL: n.DetailsURL,
	}
	if n.Conclusion != nil {
		sc.Conclusion = strings.ToUpper(*n.Conclusion)
	}
	if n.CheckSuite != nil && n.CheckSuite.App != nil {
		sc.AppSlug = n.CheckSuite.App.Slug
	}
	if n.CheckSuite != nil && n.CheckSuite.WorkflowRun != nil {
		sc.WorkflowName = n.CheckSuite.WorkflowRun.Workflow.Name
	}
	return sc
}

func (n graphQLCheckNode) statusContextToStatusCheck() model.StatusCheck {
	sc := model.StatusCheck{
		Name:       n.Context,
		DetailsURL: n.TargetURL,
	}
	switch strings.ToUpper(n.State) {
	case "SUCCESS":
		sc.Status = "COMPLETED"
		sc.Conclusion = "SUCCESS"
	case "FAILURE", "ERROR":
		sc.Status = "COMPLETED"
		sc.Conclusion = "FAILURE"
	case "PENDING":
		sc.Status = "PENDING"
	case "EXPECTED":
		sc.Status = "QUEUED"
	default:
		sc.Status = strings.ToUpper(n.State)
	}
	return sc
}

func FetchPR(opts Options, prNumber int) (*model.PRInfo, error) {
	return fetchPR(opts, prNumber, "")
}

// FetchPRWithRequirements includes checks that haven't reported yet, so status
// watchers don't finish early. Ordinary PR reads don't need permission to read rules.
func FetchPRWithRequirements(opts Options, prNumber int) (*model.PRInfo, error) {
	return fetchPR(opts, prNumber, branchProtectionFields)
}

func fetchPR(opts Options, prNumber int, protectionFields string) (*model.PRInfo, error) {
	token, err := opts.token()
	if err != nil {
		return nil, err
	}
	repo, err := opts.resolveRepo()
	if err != nil {
		return nil, err
	}

	parts := strings.SplitN(repo, "/", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid repo format %q, expected owner/repo", repo)
	}
	owner, name := parts[0], parts[1]

	var query string
	variables := map[string]any{"owner": owner, "repo": name}

	if prNumber > 0 {
		query = prByNumberQuery
		variables["number"] = prNumber
	} else {
		branch, err := opts.currentBranch()
		if err != nil {
			return nil, fmt.Errorf("no PR number and cannot determine branch: %w", err)
		}
		query = prByBranchQuery
		variables["branch"] = branch
	}
	query += fmt.Sprintf(prFragment, protectionFields)

	ctx := opts.context()
	logger.Tracef("fetching PR via GraphQL (pr=%s, repo=%s)", formatPRArg(prNumber), repo)
	respBody, _, err := postGraphQL(ctx, token, graphqlEndpoint(), activity.KindGraphQL, query, variables)
	if err != nil {
		return nil, err
	}

	var result graphQLResponse
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("parse GraphQL response: %w", err)
	}

	var gqlPR *graphQLPR
	if prNumber > 0 {
		gqlPR = result.Data.Repository.PullRequest
	} else if result.Data.Repository.PullRequests != nil && len(result.Data.Repository.PullRequests.Nodes) > 0 {
		gqlPR = &result.Data.Repository.PullRequests.Nodes[0]
	}
	if gqlPR == nil {
		return nil, fmt.Errorf("no PR found for %s in %s", formatPRArg(prNumber), repo)
	}

	if err := completeReviewThreads(ctx, token, gqlPR); err != nil {
		return nil, err
	}
	if err := completeComments(ctx, token, gqlPR); err != nil {
		return nil, err
	}
	if err := completeHeadChecks(ctx, token, gqlPR); err != nil {
		return nil, err
	}
	pr := gqlPR.toPRInfo()
	logger.Debugf("fetched PR #%d %q (%s, %d checks)", pr.Number, pr.Title, pr.State, len(pr.StatusCheckRollup))
	return pr, nil
}

func formatPRArg(prNumber int) string {
	if prNumber > 0 {
		return "#" + strconv.Itoa(prNumber)
	}
	return "current branch"
}
