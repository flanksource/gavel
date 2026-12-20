package jira

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	clickycache "github.com/flanksource/clicky/cache"
	"github.com/flanksource/clicky/cache/collection"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var jqlKeyPattern = regexp.MustCompile(`[A-Z][A-Z0-9_]*-[0-9]+`)

func changeMemory() clickycache.ChangeStore {
	return clickycache.NewMemory().(clickycache.ChangeStore)
}

func testIssueKey(i int) string { return fmt.Sprintf("EXAMPLE-%d", i) }

// fakeJira serves a mutable set of issues and counts each kind of request.
type fakeJira struct {
	mu      sync.Mutex
	updated map[string]string
	gone    map[string]bool
	// moved maps a key to the key its issue was moved to; Jira then answers the old key with the moved issue.
	moved map[string]string
	// strict makes a search naming a missing key fail with HTTP 400, as Jira does.
	strict bool

	total, searches, gets, comments, links atomic.Int32
	server                                 *httptest.Server
}

func newFakeJira(count int) *fakeJira {
	f := &fakeJira{updated: map[string]string{}, gone: map[string]bool{}, moved: map[string]string{}}
	for i := 1; i <= count; i++ {
		f.updated[testIssueKey(i)] = "2026-01-02T03:04:05.000+0000"
	}
	f.server = httptest.NewServer(http.HandlerFunc(f.serve))
	return f
}

func (f *fakeJira) keys(count int) []string {
	keys := make([]string, 0, count)
	for i := 1; i <= count; i++ {
		keys = append(keys, testIssueKey(i))
	}
	return keys
}

func (f *fakeJira) touch(key, updated string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.updated[key] = updated
}

func (f *fakeJira) move(old, current string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.updated[current] = "2026-01-02T03:04:05.000+0000"
	f.moved[old] = current
}

func (f *fakeJira) remove(key string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.gone[key] = true
}

// calls is the searches, issue GETs, comment reads and remote-link reads so far.
func (f *fakeJira) calls() []int32 {
	return []int32{f.searches.Load(), f.gets.Load(), f.comments.Load(), f.links.Load()}
}

func (f *fakeJira) issue(key string) (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if current, ok := f.moved[key]; ok {
		key = current
	}
	updated, ok := f.updated[key]
	if !ok || f.gone[key] {
		return "", false
	}
	return fmt.Sprintf(`{"id":"1","key":%q,"fields":{"summary":"Summary of %s","project":{"id":"10001","key":"EXAMPLE"},"updated":%q,`+
		`"status":{"id":"3","name":"In Progress","statusCategory":{"key":"indeterminate"}}}}`, key, key, updated), true
}

func (f *fakeJira) serve(w http.ResponseWriter, r *http.Request) {
	f.total.Add(1)
	w.Header().Set("Content-Type", "application/json")
	path := r.URL.Path
	switch {
	case strings.HasSuffix(path, "/myself"):
		fmt.Fprint(w, `{"accountId":"account"}`)
	case strings.HasSuffix(path, "/field"):
		fmt.Fprint(w, `[]`)
	case strings.HasSuffix(path, "/search/jql"):
		f.search(w, r)
	case strings.HasSuffix(path, "/comment"):
		f.comments.Add(1)
		fmt.Fprint(w, `{"total":0,"comments":[]}`)
	case strings.HasSuffix(path, "/remotelink"):
		f.links.Add(1)
		fmt.Fprint(w, `[]`)
	default:
		f.gets.Add(1)
		body, ok := f.issue(path[strings.LastIndex(path, "/")+1:])
		if !ok {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, body)
	}
}

func (f *fakeJira) search(w http.ResponseWriter, r *http.Request) {
	var body struct {
		JQL string `json:"jql"`
	}
	Expect(json.NewDecoder(r.Body).Decode(&body)).To(Succeed())
	f.searches.Add(1)
	issues, missing := []string{}, []string{}
	for _, key := range jqlKeyPattern.FindAllString(body.JQL, -1) {
		if issue, ok := f.issue(key); ok {
			issues = append(issues, issue)
		} else {
			missing = append(missing, key)
		}
	}
	if f.strict && len(missing) > 0 {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprintf(w, `{"errorMessages":["An issue with key '%s' does not exist for field 'key'."],"errors":{}}`, missing[0])
		return
	}
	fmt.Fprintf(w, `{"issues":[%s],"isLast":true}`, strings.Join(issues, ","))
}

var _ = Describe("Jira issue collections", func() {
	const count = 150
	var (
		fake   *fakeJira
		issues *IssueCollection
		keys   []string
	)

	open := func(refreshAfter time.Duration) *IssueCollection {
		conn := connectionFromCredentials(Credentials{Username: "coll@example.test", APIToken: "coll-api-token"}, fake.server.URL)
		c, err := NewIssueCollection(context.Background(), IssueCollectionOptions{
			Store: changeMemory(), Connection: &conn, CatalogStore: CatalogStore{Dir: GinkgoT().TempDir()}, RefreshAfter: refreshAfter,
			OnError: func(err error) { GinkgoWriter.Printf("collection error: %v\n", err) },
		})
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(c.Close(context.Background())).To(Succeed()) })
		return c
	}

	BeforeEach(func() {
		GinkgoT().Setenv("XDG_CACHE_HOME", GinkgoT().TempDir())
		fake = newFakeJira(count)
		DeferCleanup(fake.server.Close)
		keys = fake.keys(count)
		issues = open(time.Hour)
	})

	It("loads a cold list with batched searches and no per-issue calls", func() {
		values, err := issues.Issues(context.Background(), keys)
		Expect(err).NotTo(HaveOccurred())
		Expect(values).To(HaveLen(count))
		Expect(values[testIssueKey(7)].Title).To(Equal("Summary of EXAMPLE-7"))
		Expect(fake.calls()).To(Equal([]int32{2, 0, 0, 0}), "searches, issue gets, comments, links")
	})

	It("indexes the issues it loads by status, status category and project", func() {
		_, err := issues.Issues(context.Background(), keys)
		Expect(err).NotTo(HaveOccurred())
		page, err := issues.Query(context.Background(), collection.Query[Issue]{Scopes: []string{issues.Scope()}, Filters: map[string][]string{"statusCategory": {"in_progress"}, "project": {"EXAMPLE"}}})
		Expect(err).NotTo(HaveOccurred())
		Expect(page.Total).To(Equal(count))
	})

	It("serves a warm list without any HTTP call", func() {
		_, err := issues.Issues(context.Background(), keys)
		Expect(err).NotTo(HaveOccurred())
		before := fake.total.Load()
		values, err := issues.Issues(context.Background(), keys)
		Expect(err).NotTo(HaveOccurred())
		Expect(values).To(HaveLen(count))
		Expect(fake.total.Load()).To(Equal(before))
	})

	It("serves a held issue at once once it is past RefreshAfter and refreshes it in the background", func() {
		issues = open(100 * time.Millisecond)
		_, err := issues.Issues(context.Background(), keys[:20])
		Expect(err).NotTo(HaveOccurred())
		fake.touch(testIssueKey(5), "2026-02-02T03:04:05.000+0000")
		searches := fake.searches.Load()
		Eventually(func() time.Month {
			values, err := issues.Issues(context.Background(), keys[:20])
			Expect(err).NotTo(HaveOccurred())
			Expect(values).To(HaveLen(20), "a read never waits for or loses the held issues")
			return values[testIssueKey(5)].Updated.Month()
		}).WithTimeout(10 * time.Second).WithPolling(20 * time.Millisecond).Should(Equal(time.February))
		Expect(fake.searches.Load()).To(BeNumerically(">", searches))
	})

	It("writes only the changed issue on RefreshIssues", func() {
		_, err := issues.Issues(context.Background(), keys)
		Expect(err).NotTo(HaveOccurred())
		var heard []collection.Key
		var mu sync.Mutex
		stop := issues.Listen(func(change collection.Change[Issue]) {
			mu.Lock()
			defer mu.Unlock()
			heard = append(heard, change.Key)
		})
		defer stop()
		fake.touch(testIssueKey(5), "2026-02-02T03:04:05.000+0000")
		Expect(issues.RefreshIssues(context.Background(), keys)).To(Succeed())
		mu.Lock()
		defer mu.Unlock()
		Expect(heard).To(Equal([]collection.Key{{Scope: issues.Scope(), ID: testIssueKey(5)}}))
		key, err := issues.Key("example-5")
		Expect(err).NotTo(HaveOccurred())
		value, err := issues.Get(context.Background(), key)
		Expect(err).NotTo(HaveOccurred())
		Expect(value.Updated.Month()).To(Equal(time.February))
	})

	It("removes a key Jira no longer returns on RefreshIssues", func() {
		_, err := issues.Issues(context.Background(), keys)
		Expect(err).NotTo(HaveOccurred())
		fake.remove(testIssueKey(3))
		Expect(issues.RefreshIssues(context.Background(), keys)).To(Succeed())
		values, err := issues.Issues(context.Background(), keys)
		Expect(err).NotTo(HaveOccurred())
		Expect(values).To(HaveLen(count - 1))
		Expect(values).NotTo(HaveKey(testIssueKey(3)))
	})

	It("drops the keys a rejected search names and retries without them", func() {
		fake.strict = true
		fake.remove(testIssueKey(3))
		values, err := issues.Issues(context.Background(), keys[:10])
		Expect(err).NotTo(HaveOccurred())
		Expect(values).To(HaveLen(9))
		Expect(values).NotTo(HaveKey(testIssueKey(3)))
	})

	It("treats only an HTTP 400 naming a requested key as gone", func() {
		Expect(keysNamedByRejection(fmt.Errorf("jira search: HTTP 400: bad JQL"), []string{"EXAMPLE-1"})).To(BeEmpty())
		Expect(keysNamedByRejection(fmt.Errorf("jira search: HTTP 500: EXAMPLE-1"), []string{"EXAMPLE-1"})).To(BeEmpty())
	})

	Describe("a moved issue", func() {
		const old, current = "EXAMPLE-3", "EXAMPLE-900"

		BeforeEach(func() { fake.move(old, current) })

		It("is returned under the requested key with its current key, resolved once", func() {
			values, err := issues.Issues(context.Background(), []string{old})
			Expect(err).NotTo(HaveOccurred())
			Expect(values).To(HaveLen(1))
			Expect(values[old].Key).To(Equal(current))
			Expect(fake.calls()).To(Equal([]int32{1, 1, 0, 0}), "one search, one GET to follow the move")

			before := fake.total.Load()
			again, err := issues.Issues(context.Background(), []string{old, current})
			Expect(err).NotTo(HaveOccurred())
			Expect([]string{again[old].Key, again[current].Key}).To(Equal([]string{current, current}))
			Expect(fake.total.Load()).To(Equal(before), "the alias and the stored issue answer without Jira")
			Expect(issues.Aliases(context.Background(), current)).To(Equal([]string{old}))
		})

		It("is stored under its real key and refreshed through the alias", func() {
			_, err := issues.Issues(context.Background(), []string{old})
			Expect(err).NotTo(HaveOccurred())
			held, found, err := issues.Lookup(context.Background(), collection.Key{Scope: issues.Scope(), ID: current})
			Expect(err).NotTo(HaveOccurred())
			Expect([]any{found, held.Key}).To(Equal([]any{true, current}))

			fake.touch(current, "2026-02-02T03:04:05.000+0000")
			Expect(issues.RefreshIssues(context.Background(), []string{old})).To(Succeed())
			values, err := issues.Issues(context.Background(), []string{old})
			Expect(err).NotTo(HaveOccurred())
			Expect(values[old].Updated.Month()).To(Equal(time.February))
		})

		It("is followed by the detail collection too", func() {
			conn := connectionFromCredentials(Credentials{Username: "coll@example.test", APIToken: "coll-api-token"}, fake.server.URL)
			detail, err := NewIssueDetailCollection(context.Background(), IssueCollectionOptions{
				Store: changeMemory(), Connection: &conn, CatalogStore: CatalogStore{Dir: GinkgoT().TempDir()},
				OnError: func(err error) { GinkgoWriter.Printf("collection error: %v\n", err) },
			})
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(func() { Expect(detail.Close(context.Background())).To(Succeed()) })
			values, err := detail.Issues(context.Background(), []string{old})
			Expect(err).NotTo(HaveOccurred())
			Expect(values[old].Key).To(Equal(current))
			before := fake.total.Load()
			_, err = detail.Issues(context.Background(), []string{old})
			Expect(err).NotTo(HaveOccurred())
			Expect(fake.total.Load()).To(Equal(before))
		})
	})

	It("omits a key whose issue read answers HTTP 404", func() {
		fake.remove(testIssueKey(4))
		values, err := issues.Issues(context.Background(), []string{testIssueKey(4)})
		Expect(err).NotTo(HaveOccurred())
		Expect(values).To(BeEmpty())
		Expect(fake.calls()).To(Equal([]int32{1, 1, 0, 0}))
	})

	It("rejects keys that are not Jira issue keys", func() {
		_, err := issues.Issues(context.Background(), []string{"EXAMPLE-1) OR (project = X"})
		Expect(err).To(MatchError(ContainSubstring("invalid Jira issue key")))
	})

	It("caches comments and remote links in the detail collection", func() {
		conn := connectionFromCredentials(Credentials{Username: "coll@example.test", APIToken: "coll-api-token"}, fake.server.URL)
		detail, err := NewIssueDetailCollection(context.Background(), IssueCollectionOptions{
			Store: changeMemory(), Connection: &conn, CatalogStore: CatalogStore{Dir: GinkgoT().TempDir()},
			OnError: func(err error) { GinkgoWriter.Printf("collection error: %v\n", err) },
		})
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { Expect(detail.Close(context.Background())).To(Succeed()) })
		key, err := detail.Key("example-4")
		Expect(err).NotTo(HaveOccurred())
		first, err := detail.Get(context.Background(), key)
		Expect(err).NotTo(HaveOccurred())
		Expect(first.Fields).To(HaveKey("remoteLinks"))
		Expect(fake.calls()).To(Equal([]int32{0, 1, 1, 1}))
		second, err := detail.Get(context.Background(), key)
		Expect(err).NotTo(HaveOccurred())
		Expect(second.Fields).To(HaveKey("remoteLinks"))
		Expect(fake.calls()).To(Equal([]int32{0, 1, 1, 1}))
	})

	It("requires a store and an error handler", func() {
		_, err := NewIssueCollection(context.Background(), IssueCollectionOptions{})
		Expect(err).To(MatchError(ContainSubstring("change store")))
		_, err = NewIssueCollection(context.Background(), IssueCollectionOptions{Store: changeMemory()})
		Expect(err).To(MatchError(ContainSubstring("OnError")))
	})
})
