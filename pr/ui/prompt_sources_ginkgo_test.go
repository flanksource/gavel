package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"

	"github.com/flanksource/captain/pkg/api"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("prompt host layer", func() {
	type rendered struct {
		User  string `json:"user"`
		Input struct {
			Variables map[string]any `json:"variables"`
		} `json:"input"`
		Resolution struct {
			Spec       api.Spec `json:"spec"`
			Provenance map[string]struct {
				Source struct {
					Name string `json:"name"`
				} `json:"source"`
			} `json:"provenance"`
		} `json:"resolution"`
	}

	renderShip := func(variables map[string]any) rendered {
		GinkgoHelper()
		body, err := json.Marshal(map[string]any{"variables": variables})
		Expect(err).NotTo(HaveOccurred())
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodPost, "/api/v1/prompt/render?args=ship", strings.NewReader(string(body)))
		request.Header.Set("Content-Type", "application/json")
		(&Server{}).Handler().ServeHTTP(recorder, request)
		Expect(recorder.Code).To(Equal(http.StatusOK), recorder.Body.String())
		var result rendered
		Expect(json.Unmarshal(recorder.Body.Bytes(), &result)).To(Succeed(), recorder.Body.String())
		return result
	}
	caller := map[string]any{"worktree": "/src/acme/.worktrees/topic", "branch": "topic"}

	It("gives a run that omits gavelExecutable this binary from the host layer, with the schema defaults applied", func() {
		executable, err := os.Executable()
		Expect(err).NotTo(HaveOccurred())
		result := renderShip(caller)
		Expect(result.Input.Variables).To(SatisfyAll(
			HaveKeyWithValue("gavelExecutable", executable),
			HaveKeyWithValue("land", "auto"),
			HaveKeyWithValue("mergeMethod", "rebase"),
		))
		Expect(result.Resolution.Provenance["/variables/gavelExecutable"].Source.Name).To(Equal(gavelToolCatalogName))
		Expect(result.User).To(ContainSubstring("auto-merge with `rebase`"))
	})

	It("runs the run dialog's ship request in the picked worktree, its tools pinned to it rather than the checkout", func() {
		// The dialog's body for a prompt that declares setup.cwd: the picked fields, and no spec.
		const worktree = "/src/acme/.worktrees/topic"
		result := renderShip(map[string]any{"worktree": worktree, "branch": "topic", "land": "auto", "mergeMethod": "rebase"})
		spec := result.Resolution.Spec
		Expect(spec.Setup).NotTo(BeNil())
		Expect(spec.Setup.Cwd).To(Equal(worktree))
		selection := spec.MCP[gavelToolCatalogName]
		Expect(selection.Set).To(BeEmpty(), "entity operations take no catalog-level cwd")
		Expect(selection.Tools).NotTo(BeEmpty())
		for name, tool := range selection.Tools {
			Expect(tool.Set).To(Or(HaveKeyWithValue("id", worktree), HaveKeyWithValue("worktree", worktree)), name)
		}
	})

	It("lets the request's gavelExecutable win over the host layer", func() {
		const requested = "/opt/acme/bin/gavel"
		result := renderShip(map[string]any{"worktree": caller["worktree"], "branch": caller["branch"], "gavelExecutable": requested})
		Expect(result.Input.Variables).To(HaveKeyWithValue("gavelExecutable", requested))
	})
})
