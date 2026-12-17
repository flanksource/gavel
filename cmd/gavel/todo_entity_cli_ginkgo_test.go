package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"

	gavelctx "github.com/flanksource/gavel/context"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("gavel todo", func() {
	find := func(path string) (string, error) {
		command, _, err := rootCmd.Find(strings.Fields(path))
		if err != nil {
			return "", err
		}
		return command.CommandPath(), nil
	}

	It("is the todo entity alone: the plain todos group is gone", func() {
		todo, _, err := rootCmd.Find([]string{"todos"})
		Expect(err).NotTo(HaveOccurred())
		Expect(todo.Name()).To(Equal("todo"))
		for _, path := range []string{"todo create", "todo run", "todo check", "todo push", "todo export", "todo get"} {
			Expect(find(path)).To(Equal("gavel "+path), path)
		}
	})

	It("carries every ported flag on the entity commands", func() {
		for path, flags := range map[string][]string{
			"todo list":   {"all", "done", "group-by"},
			"todo check":  {"concurrency", "timeout"},
			"todo reopen": {"comment", "comment-file"},
			"todo push":   {"repo", "force", "issue", "labels", "plan", "update", "base-url"},
			"todo run": {"follow", "step", "preset", "no-presets", "max-budget", "max-turns", "model", "effort",
				"resume", "force", "reuse-branch", "dirty", "dry-run", "preview", "commit"},
		} {
			command, _, err := rootCmd.Find(strings.Fields(path))
			Expect(err).NotTo(HaveOccurred())
			for _, flag := range flags {
				Expect(command.Flags().Lookup(flag)).NotTo(BeNil(), "%s --%s", path, flag)
			}
		}
		run, _, _ := rootCmd.Find([]string{"todo", "run"})
		Expect(run.Flags().Lookup("commit").DefValue).To(Equal("true"))
	})

	It("re-attaches the plain plan, labels and land commands under the entity, off /api/v1", func() {
		for _, path := range []string{"todo plan approve", "todo plan reject", "todo plan revise", "todo plan recover",
			"todo labels set", "todo labels rm", "todo labels list", "todo land"} {
			Expect(find(path)).To(Equal("gavel "+path), path)
		}
		Expect(find("todo tags list")).To(Equal("gavel todo labels list"))
		Expect(find("todo label set")).To(Equal("gavel todo labels set"))

		handler := ui.NewServer(gavelctx.New(context.Background()), 0, github.Options{}, ui.SearchConfig{}).Handler()
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/openapi.json", nil))
		Expect(recorder.Code).To(Equal(http.StatusOK))
		var spec struct {
			Paths map[string]any `json:"paths"`
		}
		Expect(json.NewDecoder(recorder.Body).Decode(&spec)).To(Succeed())
		var todoPaths []string
		for path := range spec.Paths {
			if strings.HasPrefix(path, "/api/v1/todo/") {
				todoPaths = append(todoPaths, path)
			}
		}
		Expect(todoPaths).To(ContainElements("/api/v1/todo/{id}/plan", "/api/v1/todo/{id}/labels"))
		for _, path := range todoPaths {
			Expect(path).NotTo(MatchRegexp(`/(approve|reject|revise|recover|set|rm|land)$`), "plain command served: %s", path)
		}
		for _, path := range []string{"project add", "project update", "project delete", "project hide", "project unhide",
			"comments deliver", "comments dispatch", "comments agents get"} {
			Expect(find(path)).To(Equal("gavel "+path), path)
		}
		for path := range spec.Paths {
			Expect(path).NotTo(MatchRegexp(`^/api/v1/project/.*(add|update|delete|hide|unhide)$`), "plain command served: %s", path)
			Expect(path).NotTo(MatchRegexp(`^/api/v1/comments/(deliver/|dispatch|agents)`), "plain command served: %s", path)
		}
	})

	It("exits non-zero once a bulk result reporting failed TODOs has rendered", func() {
		// Without a database every reference fails to resolve, which the check
		// reports as a per-item failure rather than rejecting the request.
		rootCmd.SetArgs([]string{"todo", "check", "0a1b2c3d"})
		DeferCleanup(func() { rootCmd.SetArgs(nil) })
		_, err := rootCmd.ExecuteC()
		Expect(err).To(MatchError(ContainSubstring("check: 1 of 1 TODOs failed")))
	})

	DescribeTable("refuses a word where a subcommand belongs instead of listing",
		func(args ...string) {
			rootCmd.SetArgs(args)
			DeferCleanup(func() { rootCmd.SetArgs(nil) })
			_, err := rootCmd.ExecuteC()
			Expect(err).To(MatchError(ContainSubstring(`unknown command "verify"`)))
		},
		Entry("todo", "todo", "verify"),
		Entry("project", "project", "verify"),
	)
})
