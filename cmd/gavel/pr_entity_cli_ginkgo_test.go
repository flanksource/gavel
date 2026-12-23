package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"

	gavelctx "github.com/flanksource/gavel/context"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// prEntityTools are the pr entity's operations as tools: its list (the entity command itself), get
// and actions.
var prEntityTools = []string{"pr", "pr_approve", "pr_close", "pr_get", "pr_logs", "pr_merge", "pr_reopen",
	"pr_rerun", "pr_resolve-thread", "pr_status"}

// prPlainTools are the plain commands mounted under pr: tools, but never API operations.
var prPlainTools = []string{"pr_blame", "pr_comment", "pr_create", "pr_list", "pr_search"}

func prNames(names []string) []string {
	var pr []string
	for _, name := range names {
		if name == "pr" || strings.HasPrefix(name, "pr_") {
			pr = append(pr, name)
		}
	}
	slices.Sort(pr)
	return pr
}

// openAPIOperations are the /api/v1/pr operations the dashboard serves, as "METHOD path".
func openAPIOperations() []string {
	handler := ui.NewServer(gavelctx.New(context.Background()), 0, github.Options{}, ui.SearchConfig{}).Handler()
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/openapi.json", nil))
	Expect(recorder.Code).To(Equal(http.StatusOK))
	var spec struct {
		Paths map[string]map[string]struct {
			OperationID string `json:"operationId"`
		} `json:"paths"`
	}
	Expect(json.NewDecoder(recorder.Body).Decode(&spec)).To(Succeed())
	var operations []string
	for path, methods := range spec.Paths {
		if path != "/api/v1/pr" && !strings.HasPrefix(path, "/api/v1/pr/") {
			continue
		}
		for method := range methods {
			operations = append(operations, strings.ToUpper(method)+" "+path)
		}
	}
	slices.Sort(operations)
	return operations
}

var _ = Describe("gavel pr", func() {
	It("describes every pr subcommand, so help and its tools say what each does", func() {
		pr, _, err := rootCmd.Find([]string{"pr"})
		Expect(err).NotTo(HaveOccurred())
		undescribed := []string{}
		for _, child := range pr.Commands() {
			if child.IsAvailableCommand() && strings.TrimSpace(child.Short) == "" {
				undescribed = append(undescribed, child.Name())
			}
		}
		Expect(undescribed).To(BeEmpty())
	})

	It("publishes each pr tool exactly once in the chat catalog and gavel mcp, with the plain commands off the API", func() {
		catalog, err := newGavelToolCatalog(rootCmd, GinkgoT().TempDir())
		Expect(err).NotTo(HaveOccurred())
		set, err := catalog.ToolSet(GinkgoT().Context())
		Expect(err).NotTo(HaveOccurred())
		want := slices.Sorted(slices.Values(append(slices.Clone(prEntityTools), prPlainTools...)))
		Expect(prNames(toolNames(set))).To(Equal(want), "pr ai-fix runs an agent and stays out of the catalog")
		Expect(prNames(gavelMCPToolNames())).To(Equal(want))

		// One operation per entity tool; an action without an id is a collection operation, its PR
		// named in the body (id, repo or worktree).
		Expect(openAPIOperations()).To(Equal([]string{
			"GET /api/v1/pr", "GET /api/v1/pr/{id}",
			"POST /api/v1/pr/approve", "POST /api/v1/pr/close", "POST /api/v1/pr/logs", "POST /api/v1/pr/merge",
			"POST /api/v1/pr/reopen", "POST /api/v1/pr/rerun", "POST /api/v1/pr/resolve-thread", "POST /api/v1/pr/status",
		}))
	})

	It("exits non-zero once a pr status that is not green has rendered", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/repos/acme/widgets/actions/runs/101":
				fmt.Fprint(w, `{"id":101,"name":"CI","status":"completed","conclusion":"failure","head_sha":"abc123","head_branch":"main","pull_requests":[]}`)
			case "/repos/acme/widgets/actions/runs/101/jobs":
				fmt.Fprint(w, `{"total_count":1,"jobs":[{"id":8,"run_id":101,"name":"lint","status":"completed","conclusion":"failure"}]}`)
			default:
				http.Error(w, "unexpected request", http.StatusNotFound)
			}
		}))
		DeferCleanup(server.Close)
		GinkgoT().Setenv("GITHUB_API_URL", server.URL)
		GinkgoT().Setenv("GITHUB_TOKEN", "test-token")
		GinkgoT().Setenv("GAVEL_DB", "off")
		rootCmd.SetArgs([]string{"pr", "status", "https://github.com/acme/widgets/actions/runs/101", "--interval", "1ms"})
		DeferCleanup(func() { rootCmd.SetArgs(nil) })
		_, err := rootCmd.ExecuteC()
		Expect(err).To(MatchError("the Actions run is not green"))
	})
})
