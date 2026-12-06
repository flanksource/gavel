// Tests the PR client of a repository a git connection reaches: status with merge readiness,
// reviewers, branch tips and resolvable threads, resolving a thread once, merging or auto-merging
// the reviewed head, opening a PR on the default branch it was given, and finding the PR open from a
// branch.
package provider

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"

	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/commons-db/models"
	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("A git connection's PR client", func() {
	const head = "1111111111111111111111111111111111111111"
	const pulls = "/acme/Platform/_apis/git/repositories/rules/pullrequests"
	var (
		mu     sync.Mutex
		calls  []string
		sent   map[string]map[string]any
		remote *git.Repository
	)
	serve := func(routes map[string]string) Client {
		calls, sent = nil, map[string]map[string]any{}
		server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Method + " " + r.URL.Path
			mu.Lock()
			calls = append(calls, key)
			var body map[string]any
			if json.NewDecoder(r.Body).Decode(&body) == nil {
				sent[key] = body
			}
			mu.Unlock()
			reply, ok := routes[key]
			if !ok {
				http.Error(w, "no route "+key, http.StatusNotFound)
				return
			}
			_, _ = w.Write([]byte(reply))
		}))
		DeferCleanup(server.Close)
		client, err := git.FromConnection(dbcontext.New(), models.Connection{Name: "acme", Type: models.ConnectionTypeAzureDevops,
			URL: server.URL + "/acme", Password: "azure-pat", InsecureTLS: true})
		Expect(err).NotTo(HaveOccurred())
		remote, err = client.Repository(server.URL + "/acme/Platform/_git/rules")
		Expect(err).NotTo(HaveOccurred())
		return NewConnectionClient(remote, "main")
	}
	pull := `{"pullRequestId":9,"status":"active","title":"Tighten","mergeStatus":"succeeded","sourceRefName":"refs/heads/tighten",
		"targetRefName":"refs/heads/main","lastMergeSourceCommit":{"commitId":"` + head + `"},"repository":{"id":"rules-id","name":"rules","project":{"name":"Platform"}}}`
	statusRoutes := map[string]string{
		"GET " + pulls + "/9":                                     pull,
		"GET /acme/_apis/projects/Platform":                       `{"id":"platform-id"}`,
		"GET /acme/Platform/_apis/policy/evaluations":             `{"value":[]}`,
		"GET " + pulls + "/9/reviewers":                           `{"value":[]}`,
		"GET /acme/Platform/_apis/git/repositories/rules-id/refs": `{"value":[{"name":"refs/heads/tighten","objectId":"` + head + `"}]}`,
		"GET " + pulls + "/9/threads":                             `{"value":[{"id":5,"status":"active","comments":[{"id":1,"content":"Hm.","commentType":"text","author":{"displayName":"Grace Hopper"}}]}]}`,
		"GET /acme/Platform/_apis/build/builds":                   `{"value":[]}`,
		"GET " + pulls + "/9/statuses": `{"value":[{"id":1,"state":"succeeded","targetUrl":"https://lint.example.com/9",
			"context":{"genre":"acme-ci","name":"lint"}}]}`,
	}

	It("names its kind and reads a pull request with its readiness and resolvable threads", func(ctx SpecContext) {
		client := serve(statusRoutes)
		Expect(client.Kind()).To(Equal("azuredevops"))
		status, err := client.Status(ctx, 9, model.StatusOptions{Threads: true})
		Expect(err).NotTo(HaveOccurred())
		Expect(status.PR.Title).To(Equal("Tighten"))
		Expect(status.PR.State).To(Equal("OPEN"))
		Expect(status.PR.MergeReadiness).To(Equal(&model.MergeReadiness{State: "ready"}))
		Expect(status.PR.ReviewThreads).To(HaveLen(1))
		Expect(status.PR.ReviewThreads[0].CanResolve).To(BeTrue())
		Expect(status.PR.StatusCheckRollup).To(Equal(model.StatusChecks{{Name: "acme-ci/lint", Status: "COMPLETED", Conclusion: "SUCCESS",
			DetailsURL: "https://lint.example.com/9"}}), "a status another service posted on the pull request")
	})

	It("resolves an open thread, and leaves a resolved one alone", func(ctx SpecContext) {
		client := serve(map[string]string{
			"GET " + pulls + "/9/threads/5":   `{"id":5,"status":"active","comments":[{"id":1,"content":"Hm.","commentType":"text","author":{"displayName":"Grace Hopper"}}]}`,
			"PATCH " + pulls + "/9/threads/5": `{"id":5,"status":"fixed","comments":[{"id":1,"content":"Hm.","commentType":"text","author":{"displayName":"Grace Hopper"}}]}`,
			"GET " + pulls + "/9/threads/6":   `{"id":6,"status":"closed","comments":[{"id":1,"content":"Ok.","commentType":"text","author":{"displayName":"Grace Hopper"}}]}`,
		})
		Expect(client.ResolveThread(ctx, 9, "5")).To(Succeed())
		Expect(client.ResolveThread(ctx, 9, "6")).To(Succeed())
		Expect(calls).To(Equal([]string{"GET " + pulls + "/9/threads/5", "PATCH " + pulls + "/9/threads/5", "GET " + pulls + "/9/threads/6"}))
	})

	It("merges the reviewed head with the commit message written", func(ctx SpecContext) {
		client := serve(map[string]string{"PATCH " + pulls + "/9": `{"pullRequestId":9,"status":"completed"}`})
		input := model.MergeInput{Method: "squash", HeadSHA: head, CommitTitle: " Add widgets (#9) ", CommitBody: "* add widget\n* test widget\n"}
		Expect(client.MergePR(ctx, 9, input)).To(Succeed())
		Expect(sent["PATCH "+pulls+"/9"]["lastMergeSourceCommit"]).To(Equal(map[string]any{"commitId": head}))
		Expect(sent["PATCH "+pulls+"/9"]["completionOptions"]).To(HaveKeyWithValue("mergeCommitMessage", "Add widgets (#9)\n\n* add widget\n* test widget"))
	})

	It("auto-merges the reviewed head through Azure's auto-complete, as the connection's identity", func(ctx SpecContext) {
		const me = "342bacfe-06de-43fc-83a4-b9732983482c"
		client := serve(map[string]string{
			"GET /acme/_apis/connectionData": `{"authenticatedUser":{"id":"` + me + `"}}`,
			"GET " + pulls + "/9":            pull,
			"PATCH " + pulls + "/9":          `{"pullRequestId":9,"status":"active","autoCompleteSetBy":{"id":"` + me + `"}}`,
		})
		Expect(client.MergePR(ctx, 9, model.MergeInput{Method: "rebase", HeadSHA: head, Auto: true})).To(Succeed())
		Expect(sent["PATCH "+pulls+"/9"]).To(Equal(map[string]any{"autoCompleteSetBy": map[string]any{"id": me},
			"completionOptions": map[string]any{"mergeStrategy": "rebase", "bypassPolicy": false, "deleteSourceBranch": false}}))
	})

	DescribeTable("reads its reviewers' votes, and its review decision from them and its blocking reviewer policies",
		func(ctx SpecContext, policyStatus string, requiredReviewer bool, decision string) {
			routes := maps.Clone(statusRoutes)
			routes["GET "+pulls+"/9/reviewers"] = fmt.Sprintf(`{"value":[{"id":"alice","displayName":"Alice","uniqueName":"alice@example.com","imageUrl":"https://avatars.example/alice","vote":5},
				{"id":"bob","displayName":"Bob","uniqueName":"bob@example.com","vote":-5,"isRequired":%t},{"id":"team","displayName":"Platform team","isContainer":true,"vote":-10}]}`, requiredReviewer)
			routes["GET /acme/Platform/_apis/policy/evaluations"] = `{"value":[{"status":"` + policyStatus + `","configuration":{"id":17,"isEnabled":true,"isBlocking":true,
				"type":{"id":"fa4e907d-c16b-4a4c-9dfa-4906e5d171dd","displayName":"Minimum number of reviewers"},"settings":{"minimumApproverCount":1}}}]}`
			status, err := serve(routes).Status(ctx, 9, model.StatusOptions{})
			Expect(err).NotTo(HaveOccurred())
			Expect(status.PR.ReviewDecision).To(Equal(decision))
			Expect(status.PR.Reviewers).To(Equal([]model.PRReviewer{
				{ID: "alice", PRAuthor: model.PRAuthor{Login: "alice@example.com", Name: "Alice", AvatarURL: "https://avatars.example/alice"}, State: model.ReviewApprovedWithSuggestions},
				{ID: "bob", PRAuthor: model.PRAuthor{Login: "bob@example.com", Name: "Bob"}, State: model.ReviewWaitingForAuthor, Required: requiredReviewer},
				{ID: "team", PRAuthor: model.PRAuthor{Name: "Platform team"}, State: model.ReviewRejected},
			}))
		},
		Entry("a satisfied policy allows optional downvotes", "approved", false, model.ReviewApproved),
		Entry("an unsatisfied policy, though someone approved", "rejected", false, model.ReviewRequired),
		Entry("a required reviewer still waits for the author", "approved", true, model.ReviewRequired),
	)

	It("refuses a reviewer vote it doesn't know", func(ctx SpecContext) {
		routes := maps.Clone(statusRoutes)
		routes["GET "+pulls+"/9/reviewers"] = `{"value":[{"id":"alice","displayName":"Alice","vote":7}]}`
		_, err := serve(routes).Status(ctx, 9, model.StatusOptions{})
		Expect(err).To(MatchError(ContainSubstring(`unexpected reviewer vote 7 for "alice"`)))
	})

	It("names a thread comment's author by sign-in name, keeping the display name", func(ctx SpecContext) {
		routes := maps.Clone(statusRoutes)
		routes["GET "+pulls+"/9/threads"] = `{"value":[{"id":5,"status":"active","comments":[{"id":1,"content":"Hm.","commentType":1,
			"author":{"displayName":"Grace Hopper","uniqueName":"grace@example.com"}}]}]}`
		status, err := serve(routes).Status(ctx, 9, model.StatusOptions{Threads: true})
		Expect(err).NotTo(HaveOccurred())
		Expect(status.PR.ReviewThreads).To(HaveLen(1))
		Expect([]string{status.PR.ReviewThreads[0].Author, status.PR.ReviewThreads[0].AuthorName}).To(Equal([]string{"grace@example.com", "Grace Hopper"}))
	})

	It("reports its branches' current tips, and keeps the last trial merge's checks when only the target moved", func(ctx SpecContext) {
		const oldTarget, newTarget = "2222222222222222222222222222222222222222", "3333333333333333333333333333333333333333"
		routes := maps.Clone(statusRoutes)
		routes["GET "+pulls+"/9"] = strings.Replace(pull, `"repository":`, `"lastMergeTargetCommit":{"commitId":"`+oldTarget+`"},"lastMergeCommit":{"commitId":"merge-sha"},"repository":`, 1)
		routes["GET /acme/Platform/_apis/git/repositories/rules-id/refs"] = `{"value":[{"name":"refs/heads/tighten","objectId":"` + head + `"},{"name":"refs/heads/main","objectId":"` + newTarget + `"}]}`
		status, err := serve(routes).Status(ctx, 9, model.StatusOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect([]string{status.PR.HeadRefOID, status.PR.BaseRefOID}).To(Equal([]string{head, newTarget}))
		Expect(status.PR.MergeReadiness.WaitingForMerge).To(BeTrue())
		Expect(status.PR.MergeReadiness.Reasons).To(ContainElement("target branch advanced since the last trial merge; checks ran against the previous target"))
	})

	It("names the fork a pull request's head lives in, resolving one Azure names by ID", func(ctx SpecContext) {
		fork := strings.Replace(pull, `"repository":`, `"forkSource":{"repository":{"id":"fork-id"}},"repository":`, 1)
		routes := maps.Clone(statusRoutes)
		routes["GET "+pulls+"/9"] = fork
		routes["GET "+pulls] = `{"value":[` + fork + `]}`
		routes["GET /acme/_apis/git/repositories/fork-id"] = `{"id":"fork-id","name":"rules-fork","project":{"name":"Forks"}}`
		routes["GET /acme/Forks/_apis/git/repositories/fork-id/refs"] = `{"value":[{"name":"refs/heads/tighten","objectId":"` + head + `"}]}`
		routes["GET /acme/Forks/_apis/build/builds"] = `{"value":[]}`
		client := serve(routes)
		status, err := client.Status(ctx, 9, model.StatusOptions{})
		Expect(err).NotTo(HaveOccurred())
		Expect(status.PR.HeadRepositoryURL).To(HaveSuffix("/acme/Forks/_git/rules-fork"))
		open, err := client.OpenPRs(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(open).To(HaveExactElements(HaveField("HeadRepositoryURL", HaveSuffix("/acme/Forks/_git/rules-fork"))))
	})

	It("opens a pull request onto the default branch it was given", func(ctx SpecContext) {
		client := serve(map[string]string{"POST " + pulls: `{"pullRequestId":12,"status":"active","title":"Land run","sourceRefName":"refs/heads/run",
			"targetRefName":"refs/heads/main","repository":{"name":"rules","project":{"name":"Platform"}}}`})
		branch, err := client.DefaultBranch(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(branch).To(Equal("main"))
		created, err := client.CreatePR(ctx, model.CreatePRInput{Title: "Land run", Head: "run"})
		Expect(err).NotTo(HaveOccurred())
		Expect(created.Number).To(Equal(12))
		Expect(created.Base).To(Equal("main"))
		Expect(sent["POST "+pulls]["targetRefName"]).To(Equal("refs/heads/main"))
	})

	It("finds the pull request open from a branch, and none from a branch without one", func(ctx SpecContext) {
		routes := maps.Clone(statusRoutes)
		routes["GET "+pulls] = `{"value":[` + pull + `]}`
		serve(routes)
		open, err := OpenPRFrom(ctx, remote, "tighten")
		Expect(err).NotTo(HaveOccurred())
		Expect(open).To(And(HaveField("Number", 9), HaveField("Base", "main"), HaveField("State", "OPEN")))

		serve(map[string]string{"GET " + pulls: `{"value":[]}`})
		open, err = OpenPRFrom(ctx, remote, "tighten")
		Expect(err).NotTo(HaveOccurred())
		Expect(open).To(BeNil())
	})
})
