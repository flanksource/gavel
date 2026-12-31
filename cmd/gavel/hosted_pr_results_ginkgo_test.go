package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/flanksource/gavel/api"
	"github.com/flanksource/gavel/pr/model"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"golang.org/x/oauth2"
)

var _ = Describe("hosted check results", func() {
	It("retrieves only the logged-in server's exact head and deduplicates the verify link", func(ctx SpecContext) {
		const id = "fd94eb71-0305-4246-b7b2-a9717e09ba4e"
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/api/sandbox-runs":
				fmt.Fprintf(w, `[{"id":%q,"repo":"acme/demo","sha":"head","kind":"test","status":"failed","resultRuns":["run-1"]}]`, id)
			case "/api/projects/acme/demo/ci-runs/run-1":
				fmt.Fprint(w, `{"tests":[{"name":"TestA","failed":true}]}`)
			default:
				http.NotFound(w, r)
			}
		}))
		defer server.Close()
		client := gavelServer{session: &api.Session{Server: server.URL, Token: &oauth2.Token{AccessToken: "example"}}}
		links := model.StatusChecks{{Name: "Gavel / Test", DetailsURL: server.URL + "/runs/" + id}, {Name: "Gavel / Verify", DetailsURL: server.URL + "/runs/" + id}}
		snapshots, err := client.checkResults(ctx, "acme/demo", "head", links)
		Expect(err).NotTo(HaveOccurred())
		Expect(snapshots).To(HaveLen(1))
		Expect(json.Valid(snapshots[0])).To(BeTrue())
		_, err = client.checkResults(ctx, "acme/demo", "other", links)
		Expect(err).To(HaveOccurred())
	})
})
