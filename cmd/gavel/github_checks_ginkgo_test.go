package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"

	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/commons-db/models"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("native checks", func() {
	It("validates check limits on test, lint and verify before executing", func() {
		GinkgoT().Setenv("GAVEL_CHECK_OWNER", "action")
		repo := newRefRepo()
		for _, command := range []string{"test", "lint", "verify"} {
			out, stderr, code := repo.run(nil, command, "--github-checks", "--max-annotations=51")
			Expect(code).NotTo(BeZero(), command)
			Expect(out+stderr).To(ContainSubstring("max-annotations must not exceed 50"), command)
		}
	})
	It("publishes the action result once with a stable execution identity", func() {
		repo := newRefRepo()
		sha := strings.TrimSpace(repo.git(repo.clone, "rev-parse", "HEAD"))
		var start map[string]any
		done := make(chan map[string]any, 1)
		api := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			var body map[string]any
			if r.Method != "GET" {
				Expect(json.NewDecoder(r.Body).Decode(&body)).To(Succeed())
			}
			switch r.Method {
			case "POST":
				start = body
			case "GET":
				Expect(start).NotTo(BeNil())
			case "PATCH":
				done <- body
			}
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"id":17,"head_sha":%q,"external_id":%q,"name":"Gavel / Test"}`, sha, start["external_id"])
		}))
		defer api.Close()
		for name, value := range map[string]string{"GITHUB_REPOSITORY": "acme/app", "GITHUB_RUN_ID": "12", "GITHUB_RUN_ATTEMPT": "2", "GITHUB_SHA": sha} {
			GinkgoT().Setenv(name, value)
		}
		client, err := git.FromConnection(dbcontext.New(), models.Connection{Type: models.ConnectionTypeGithub, URL: api.URL, Password: "example", InsecureTLS: true})
		Expect(err).NotTo(HaveOccurred())
		invoke := func(args ...string) {
			cmd := ciCheckCommand(client.Provider.(git.PullRequestCheckWriter))
			cmd.SetArgs(append([]string{"--github-checks=required", "--check-name=Gavel / Test"}, args...))
			Expect(cmd.Execute()).To(Succeed())
		}
		invoke()
		Expect(start).To(HaveKeyWithValue("status", "in_progress"))
		Expect(start).To(HaveKeyWithValue("head_sha", sha))
		file := filepath.Join(repo.clone, "results.json")
		Expect(os.WriteFile(file, []byte(`{"tests":[{"name":"TestBroken","failed":true,"file":"api.go","line":2}]}`), 0600)).To(Succeed())
		invoke("--check-id=17", "--input="+file)
		Expect(done).To(Receive(And(HaveKeyWithValue("conclusion", "failure"), HaveKeyWithValue("output", HaveKeyWithValue("annotations", HaveLen(1))))))
	})
})
