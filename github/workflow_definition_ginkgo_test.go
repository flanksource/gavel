package github

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Workflow definitions", func() {
	const (
		workflowID = int64(23)
		oldPath    = ".github/workflows/old file.yml"
		newPath    = ".github/workflows/new.yml"
		oldSHA     = "acb5820ced9479c074f688cc328bf03f341a511d"
	)
	var options Options
	var requests []string
	BeforeEach(func() {
		GinkgoT().Setenv(cache.EnvDatabaseDisable, "off")
		store, err := cache.Open()
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(store.Close)
		options = Options{Repo: "acme/widgets", Token: "test-token", Cache: store}
		requests = nil
		api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests = append(requests, r.URL.RequestURI())
			switch {
			case r.Header.Get("Authorization") != "Bearer test-token":
				http.Error(w, "access denied", http.StatusForbidden)
			case r.URL.Path == "/repos/acme/widgets/actions/workflows/23":
				fmt.Fprintf(w, `{"id":23,"path":%q}`, newPath)
			case r.URL.Path == "/repos/acme/widgets/contents/"+oldPath && r.URL.Query().Get("ref") == oldSHA:
				fmt.Fprint(w, "name: historical")
			case r.URL.Path == "/repos/acme/widgets/contents/"+newPath && r.URL.Query().Get("ref") == "HEAD":
				fmt.Fprint(w, "name: current")
			default:
				http.NotFound(w, r)
			}
		}))
		DeferCleanup(api.Close)
		GinkgoT().Setenv("GITHUB_API_URL", api.URL)
	})

	It("loads the historical path at its commit and recovers the path and YAML on a warm hit", func() {
		historical := model.WorkflowRun{WorkflowID: workflowID, HeadSHA: oldSHA, WorkflowPath: oldPath + "@main"}
		_, err := FetchWorkflowDefinition(options, &historical)
		Expect(err).NotTo(HaveOccurred())

		same := model.WorkflowRun{WorkflowID: workflowID, HeadSHA: strings.ToUpper(oldSHA)}
		_, err = FetchWorkflowDefinition(options, &same)
		Expect(err).NotTo(HaveOccurred())
		Expect(same.WorkflowYAML).To(Equal("name: historical"))
		Expect(same.WorkflowPath).To(Equal(oldPath))
		Expect(requests).To(Equal([]string{"/repos/acme/widgets/contents/.github/workflows/old%20file.yml?ref=" + oldSHA}))
	})

	It("keeps HEAD, pinned commits and credentials distinct", func() {
		historical := model.WorkflowRun{WorkflowID: workflowID, HeadSHA: oldSHA, WorkflowPath: oldPath}
		_, err := FetchWorkflowDefinition(options, &historical)
		Expect(err).NotTo(HaveOccurred())

		head := model.WorkflowRun{WorkflowID: workflowID, WorkflowPath: oldPath}
		yaml, err := FetchWorkflowDefinition(options, &head)
		Expect(err).NotTo(HaveOccurred())
		Expect(yaml).To(Equal("name: current"))
		Expect(head.WorkflowPath).To(Equal(newPath))

		other := options
		other.Token = "other-token"
		_, err = FetchWorkflowDefinition(other, &historical)
		Expect(err).To(MatchError(ContainSubstring("403")))
	})

	It("honors cancellation before using a cached definition", func() {
		run := model.WorkflowRun{WorkflowID: workflowID}
		_, err := FetchWorkflowDefinition(options, &run)
		Expect(err).NotTo(HaveOccurred())
		ctx, cancel := context.WithCancel(GinkgoT().Context())
		cancel()
		options.Context = ctx
		_, err = FetchWorkflowDefinition(options, &run)
		Expect(err).To(MatchError(context.Canceled))
	})
})
