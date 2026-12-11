// Tests pr status on Azure DevOps: the author, comments and reviewer votes it shows, read through
// commons-db, and the GitHub-only options it refuses.
package entity

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"

	"github.com/flanksource/gavel/prwatch"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const azurePR = "https://dev.azure.com/acme/product/_git/service/pullrequest/27"

// azureTestTransport sends every request to the test server, keeping its path.
type azureTestTransport struct {
	server    *url.URL
	transport http.RoundTripper
}

func (t azureTestTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	clone := request.Clone(request.Context())
	endpoint := *request.URL
	endpoint.Scheme, endpoint.Host = t.server.Scheme, t.server.Host
	clone.URL = &endpoint
	return t.transport.RoundTrip(clone)
}

// Unwrap and Rewrap let a client that configures the transport underneath (TLS for a connection)
// do so and keep the redirect to the test server around it.
func (t azureTestTransport) Unwrap() http.RoundTripper { return t.transport }

func (t azureTestTransport) Rewrap(inner http.RoundTripper) http.RoundTripper {
	return azureTestTransport{server: t.server, transport: inner}
}

var _ = Describe("Azure PR status output", func() {
	BeforeEach(func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reviewers := `[{"id":"alice-id","uniqueName":"alice@example.com","displayName":"Alice","vote":10,"isRequired":true},{"id":"bob-id","displayName":"Bob","vote":0}]`
			switch r.URL.Path {
			case "/acme/_apis/projects/product":
				fmt.Fprint(w, `{"id":"project-id","name":"product"}`)
			case "/acme/product/_apis/git/repositories/service/pullrequests/27":
				fmt.Fprint(w, `{"pullRequestId":27,"title":"Update parser","status":"active","sourceRefName":"refs/heads/feature","targetRefName":"refs/heads/main","mergeStatus":"succeeded","lastMergeSourceCommit":{"commitId":"head-sha"},"createdBy":{"displayName":"Casey Author","uniqueName":"casey@example.com"},"repository":{"id":"repo-id","name":"service","project":{"id":"project-id","name":"product"}},"reviewers":`+reviewers+`}`)
			case "/acme/product/_apis/git/repositories/service/pullrequests/27/reviewers":
				fmt.Fprint(w, `{"value":`+reviewers+`}`)
			case "/acme/product/_apis/git/repositories/service/pullrequests/27/threads":
				fmt.Fprint(w, `{"value":[
					{"id":7,"status":"active","comments":[
						{"id":1,"commentType":"text","content":"Check the parser","author":{"displayName":"Alice Reviewer","uniqueName":"alice@example.com"}},
						{"id":2,"parentCommentId":1,"commentType":"text","content":"I added coverage","author":{"uniqueName":"casey@example.com"}}
					]},
					{"id":8,"status":"fixed","threadContext":{"filePath":"/parser.go","rightFileStart":{"line":12}},"comments":[
						{"id":1,"commentType":1,"content":"Clarify the error","author":{"displayName":"Bob"}}
					]}
				]}`)
			case "/acme/product/_apis/git/repositories/repo-id/refs":
				fmt.Fprint(w, `{"value":[{"name":"refs/heads/feature","objectId":"head-sha"}]}`)
			case "/acme/product/_apis/policy/evaluations", "/acme/product/_apis/build/builds", "/acme/product/_apis/git/repositories/service/pullrequests/27/statuses":
				fmt.Fprint(w, `{"value":[]}`)
			default:
				http.NotFound(w, r)
			}
		}))
		DeferCleanup(server.Close)
		endpoint, err := url.Parse(server.URL)
		Expect(err).NotTo(HaveOccurred())
		original := http.DefaultTransport
		http.DefaultTransport = azureTestTransport{server: endpoint, transport: original}
		DeferCleanup(func() { http.DefaultTransport = original })
		GinkgoT().Setenv("AZURE_DEVOPS_EXT_PAT", "fixture-pat")
	})

	status := func() *prwatch.PRWatchResult {
		value, err := watch(GinkgoT().Context(), azurePR, StatusOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(value.Failure()).NotTo(HaveOccurred())
		return value.PRWatchResult
	}

	It("refuses GitHub-only --rules before reading the PR", func() {
		_, err := watch(GinkgoT().Context(), azurePR, StatusOptions{Rules: true})
		Expect(err).To(MatchError(ContainSubstring("--rules is only supported for GitHub PRs")))
	})

	It("shows the PR author and attributes discussion comments and replies by default", func() {
		result := status()
		Expect(result.Pretty().String()).To(And(
			ContainSubstring("| Casey Author |"),
			ContainSubstring("Alice Reviewer: Check the parser"),
			ContainSubstring("casey@example.com: I added coverage"),
			ContainSubstring("Bob: Clarify the error (resolved)"),
		))
		Expect(result.Comments).To(HaveLen(3))
		Expect(result.Comments[2].Line).To(Equal(12))
		data, err := json.Marshal(result.Comments[0])
		Expect(err).NotTo(HaveOccurred())
		Expect(string(data)).To(And(ContainSubstring(`"author":"alice@example.com"`), ContainSubstring(`"authorName":"Alice Reviewer"`)))
	})

	It("shows the approval and individual reviewer votes in terminal and JSON output", func() {
		result := status()
		Expect(result.Pretty().String()).To(And(ContainSubstring("Review: APPROVED"), ContainSubstring("Alice (required): Approved"), ContainSubstring("Bob: No vote")))
		data, err := json.Marshal(result)
		Expect(err).NotTo(HaveOccurred())
		var output struct {
			PR struct {
				ReviewDecision string          `json:"reviewDecision"`
				Reviewers      json.RawMessage `json:"reviewers"`
			} `json:"pr"`
		}
		Expect(json.Unmarshal(data, &output)).To(Succeed())
		Expect(output.PR.ReviewDecision).To(Equal("APPROVED"))
		Expect(output.PR.Reviewers).To(MatchJSON(`[
			{"id":"alice-id","login":"alice@example.com","name":"Alice","state":"APPROVED","required":true},
			{"id":"bob-id","login":"","name":"Bob","state":"NO_VOTE","required":false}
		]`))
	})
})
