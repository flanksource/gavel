package jira

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	clickycache "github.com/flanksource/clicky/cache"
	"github.com/flanksource/clicky/task"
	"github.com/flanksource/commons-db/connection"
	commonscontext "github.com/flanksource/commons/context"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// failingStore is a cache store whose backend is down.
type failingStore struct{ clickycache.Store }

var errStoreDown = errors.New("store unavailable")

func (failingStore) Get(context.Context, string) ([]byte, error) { return nil, errStoreDown }

var _ = Describe("Jira read through a cache store", func() {
	const (
		user, token = "store@example.test", "store-api-token"
		issueKey    = "EXAMPLE-7"
		title       = "Cached in the shared store"
		ttl         = time.Hour
	)
	var (
		issueFetches atomic.Int32
		server       *httptest.Server
		conn         *connection.JiraConnection
		cacheRoot    string
	)

	BeforeEach(func() {
		issueFetches.Store(0)
		cacheRoot = GinkgoT().TempDir()
		GinkgoT().Setenv("XDG_CACHE_HOME", cacheRoot)
		server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch filepath.Base(r.URL.Path) {
			case "myself":
				fmt.Fprint(w, `{"accountId":"account"}`)
			case "field", "remotelink":
				fmt.Fprint(w, `[]`)
			case "comment":
				fmt.Fprint(w, `{"total":0,"comments":[]}`)
			default:
				issueFetches.Add(1)
				fmt.Fprintf(w, `{"id":"123","key":%q,"fields":{"summary":%q,"project":{"id":"10001","key":"EXAMPLE"}}}`, issueKey, title)
			}
		}))
		DeferCleanup(server.Close)
		c := connectionFromCredentials(Credentials{Username: user, APIToken: token}, server.URL)
		conn = &c
	})

	read := func(store clickycache.Store, options ReadOptions) (Issue, error) {
		options.Key, options.Connection, options.Cache = issueKey, conn, store
		options.Store = CatalogStore{Dir: GinkgoT().TempDir()}
		return Read(context.Background(), options)
	}

	It("fetches once and serves the next read from the store", func() {
		store := clickycache.NewMemory()
		first, err := read(store, ReadOptions{TTL: ttl})
		Expect(err).NotTo(HaveOccurred())
		second, err := read(store, ReadOptions{TTL: ttl})
		Expect(err).NotTo(HaveOccurred())
		Expect([]string{first.Title, second.Title}).To(Equal([]string{title, title}))
		Expect(second.Site).To(Equal(server.URL))
		Expect(issueFetches.Load()).To(BeEquivalentTo(1))
	})

	It("writes nothing to the sync directory", func() {
		_, err := read(clickycache.NewMemory(), ReadOptions{TTL: ttl})
		Expect(err).NotTo(HaveOccurred())
		Expect(filepath.Join(cacheRoot, ".gavel", "jira")).NotTo(BeADirectory())
	})

	It("fetches every time and keeps nothing with NoCache or a zero TTL", func() {
		store := clickycache.NewMemory()
		for _, options := range []ReadOptions{{TTL: ttl, NoCache: true}, {}} {
			_, err := read(store, options)
			Expect(err).NotTo(HaveOccurred())
		}
		_, err := read(store, ReadOptions{TTL: ttl})
		Expect(err).NotTo(HaveOccurred())
		Expect(issueFetches.Load()).To(BeEquivalentTo(3))
	})

	It("refetches a fresh issue on Refresh and serves the refetched copy next", func() {
		store := clickycache.NewMemory()
		_, err := read(store, ReadOptions{TTL: ttl})
		Expect(err).NotTo(HaveOccurred())
		_, err = read(store, ReadOptions{TTL: ttl, Refresh: true})
		Expect(err).NotTo(HaveOccurred())
		_, err = read(store, ReadOptions{TTL: ttl})
		Expect(err).NotTo(HaveOccurred())
		Expect(issueFetches.Load()).To(BeEquivalentTo(2))
	})

	It("runs its Jira steps inside the caller's task group", func() {
		parent := task.StartGroup[struct{}]("sync issues", task.WithNoRender())
		parent.Add("sync "+issueKey, func(ctx commonscontext.Context, _ *task.Task) (struct{}, error) {
			_, err := Read(ctx, ReadOptions{Key: issueKey, TTL: ttl, Refresh: true, Connection: conn,
				Cache: clickycache.NewMemory(), Store: CatalogStore{Dir: GinkgoT().TempDir()}})
			return struct{}{}, err
		}, task.WithContext(context.Background()))
		Expect(parent.WaitFor().Error).NotTo(HaveOccurred())
		names := []string{}
		for _, snapshot := range task.SnapshotByID(parent.ID()) {
			names = append(names, snapshot.Name)
		}
		Expect(names).To(ContainElement("Get Jira issue "+issueKey), "the Jira task must be part of the caller's run")
	})

	It("keeps reads that ignore different fields apart", func() {
		store := clickycache.NewMemory()
		_, err := read(store, ReadOptions{TTL: ttl})
		Expect(err).NotTo(HaveOccurred())
		_, err = read(store, ReadOptions{TTL: ttl, Client: ClientOptions{IgnoreFields: []string{"comment"}}})
		Expect(err).NotTo(HaveOccurred())
		Expect(issueFetches.Load()).To(BeEquivalentTo(2))
	})

	It("fails rather than refetching when the store cannot be read", func() {
		_, err := read(failingStore{clickycache.NewMemory()}, ReadOptions{TTL: ttl})
		Expect(err).To(MatchError(errStoreDown))
		Expect(issueFetches.Load()).To(BeZero())
	})

	It("refuses a cache store together with a sync directory", func() {
		_, err := read(clickycache.NewMemory(), ReadOptions{TTL: ttl, Dir: GinkgoT().TempDir()})
		Expect(err).To(MatchError(ContainSubstring("not both")))
	})

	It("scopes the key to the site host and the upper-cased issue key", func() {
		key, err := issueStoreKey(server.URL, strings.ToLower(issueKey), nil)
		Expect(err).NotTo(HaveOccurred())
		host := strings.TrimPrefix(server.URL, "http://")
		Expect(key).To(HavePrefix("gavel:jira:issue:v1:" + host + ":" + issueKey + ":"))
	})
})

var _ = Describe("Jira read through a cache store keeps the description and attachments", func() {
	const (
		issueKey  = "EXAMPLE-8"
		mediaID   = "20001"
		fileName  = "screen.png"
		issueBody = `{"id":"124","key":"EXAMPLE-8","fields":{"summary":"With media","project":{"id":"10001","key":"EXAMPLE"},` +
			`"description":{"type":"doc","version":1,"content":[{"type":"paragraph","content":[{"type":"text","text":"See below"}]},` +
			`{"type":"mediaSingle","content":[{"type":"media","attrs":{"id":"20001","type":"file","alt":"screen.png"}}]}]},` +
			`"attachment":[{"id":"20001","filename":"screen.png","mimeType":"image/png","size":2048,"created":"2026-01-02T03:04:05.000+0000",` +
			`"content":"%s/rest/api/3/attachment/content/20001","author":{"displayName":"Alex"}}]}}`
	)

	It("serves the description Markdown and the attachments of the second, cached read", func() {
		var fetches atomic.Int32
		var server *httptest.Server
		server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch filepath.Base(r.URL.Path) {
			case "myself":
				fmt.Fprint(w, `{"accountId":"account"}`)
			case "field", "remotelink":
				fmt.Fprint(w, `[]`)
			case "comment":
				fmt.Fprint(w, `{"total":0,"comments":[]}`)
			default:
				fetches.Add(1)
				fmt.Fprintf(w, issueBody, server.URL)
			}
		}))
		DeferCleanup(server.Close)
		c := connectionFromCredentials(Credentials{Username: "store@example.test", APIToken: "store-api-token"}, server.URL)
		store := clickycache.NewMemory()
		read := func() Issue {
			issue, err := Read(context.Background(), ReadOptions{Key: issueKey, TTL: time.Hour, Connection: &c, Cache: store, Store: CatalogStore{Dir: GinkgoT().TempDir()}})
			Expect(err).NotTo(HaveOccurred())
			return issue
		}
		read()
		cached := read()
		Expect(fetches.Load()).To(BeEquivalentTo(1), "the second read must come from the store")
		Expect(cached.Attachments).To(HaveLen(1))
		Expect(cached.Attachments[0].ID).To(Equal(mediaID))
		Expect(cached.Attachments[0].MIMEType).To(Equal("image/png"))
		text, err := cached.DescriptionMarkdown()
		Expect(err).NotTo(HaveOccurred())
		Expect(text).To(Equal("See below\n\n![" + fileName + "](" + server.URL + "/rest/api/3/attachment/content/" + mediaID + ")"))
	})
})
