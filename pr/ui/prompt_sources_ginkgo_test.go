package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"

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

	It("lets the request's gavelExecutable win over the host layer", func() {
		const requested = "/opt/acme/bin/gavel"
		result := renderShip(map[string]any{"worktree": caller["worktree"], "branch": caller["branch"], "gavelExecutable": requested})
		Expect(result.Input.Variables).To(HaveKeyWithValue("gavelExecutable", requested))
	})
})
