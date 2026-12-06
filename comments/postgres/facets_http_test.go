package postgres_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"

	"github.com/flanksource/commons-db/dbtest"
	"github.com/flanksource/gavel/comments"
	"github.com/flanksource/gavel/comments/postgres"
	"github.com/flanksource/gavel/internal/database"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("include/exclude list filters over HTTP", func() {
	It("lists only the threads each status, phase, author and target kind filter admits, and refuses unknown values", func(ctx SpecContext) {
		db := dbtest.ForGinkgo(dbtest.Options{Name: "comments_facets_http"})
		Expect(database.Migrate(ctx, db.DSN())).To(Succeed())
		store, err := postgres.New(db.Gorm())
		Expect(err).NotTo(HaveOccurred())
		a := access{tenant: "tenant-facets"}
		svc, err := comments.New(comments.Options{Store: store, Access: a, Targets: a, Workflows: []comments.Workflow{comments.HumanReview()}})
		Expect(err).NotTo(HaveOccurred())
		router := commentsAPI(svc)
		const scope = "gavel://project/acme"
		// Each thread's label names it: where it lives and the status it ends in.
		threads := []struct {
			label, uri, selector, action string
		}{
			{"file-open", scope + "/files/main.go", "", ""},
			{"image-in-progress", scope + "/files/shot.png", "", "acknowledge"},
			{"region-resolved", scope + "/pages/home", `{"kind":"region","region":{"x":0,"y":0,"w":1,"h":1}}`, "resolve"},
			{"page-open", scope + "/pages/home", `{"kind":"dom"}`, ""},
		}
		for i, thread := range threads {
			target := comments.Target{URI: thread.uri, ScopeURI: scope, Kind: "document", Label: thread.label}
			if thread.selector != "" {
				target.Selector = json.RawMessage(thread.selector)
			}
			c, err := svc.Create(ctx, comments.CreateRequest{Target: target, Body: thread.label, WorkflowID: "human-review", RequestID: "facet-" + string(rune('a'+i))})
			Expect(err).NotTo(HaveOccurred())
			if thread.action != "" {
				_, err = svc.Act(ctx, comments.ActionRequest{ID: c.ID, ExpectedVersion: c.Version, Action: thread.action, Body: "done"})
				Expect(err).NotTo(HaveOccurred())
			}
		}
		list := func(query string) (int, []string) {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/comments?scope="+url.QueryEscape(scope)+"&limit=20&"+query, nil))
			if w.Code != http.StatusOK {
				return w.Code, nil
			}
			var listed struct {
				Items []struct {
					Target comments.Target `json:"target"`
				} `json:"data"`
			}
			Expect(json.Unmarshal(w.Body.Bytes(), &listed)).To(Succeed(), w.Body.String())
			labels := []string{}
			for _, c := range listed.Items {
				labels = append(labels, c.Target.Label)
			}
			slices.Sort(labels)
			return w.Code, labels
		}
		type result struct {
			Code   int
			Labels []string
		}
		got := map[string]result{}
		for _, query := range []string{
			"status=open,in_progress",
			"status=-open",
			"phase=-active",
			"author=reviewer",
			"author=-reviewer",
			"kind=image",
			"kind=-image,-page",
			"kind=page&status=-resolved",
			"kind=folder",
			"status=-",
		} {
			code, labels := list(query)
			got[query] = result{code, labels}
		}

		Expect(got).To(Equal(map[string]result{
			"status=open,in_progress":    {200, []string{"file-open", "image-in-progress", "page-open"}},
			"status=-open":               {200, []string{"image-in-progress", "region-resolved"}},
			"phase=-active":              {200, []string{"region-resolved"}},
			"author=reviewer":            {200, []string{"file-open", "image-in-progress", "page-open", "region-resolved"}},
			"author=-reviewer":           {200, []string{}},
			"kind=image":                 {200, []string{"image-in-progress", "region-resolved"}},
			"kind=-image,-page":          {200, []string{"file-open"}},
			"kind=page&status=-resolved": {200, []string{"page-open"}},
			"kind=folder":                {http.StatusBadRequest, nil},
			"status=-":                   {http.StatusBadRequest, nil},
		}))
	})
})
