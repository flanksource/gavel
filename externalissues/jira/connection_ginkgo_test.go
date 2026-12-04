package jira

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"time"

	"github.com/flanksource/commons-db/connection"
	"github.com/flanksource/commons-db/types"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Jira connection", func() {
	const connectionUser, connectionToken = "connection@example.test", "connection-api-token"

	basicConnection := func(site string) *connection.JiraConnection {
		conn := connectionFromCredentials(Credentials{Username: connectionUser, APIToken: connectionToken}, site)
		return &conn
	}

	ignoreEnvironment := func() {
		for key, value := range map[string]string{
			"JIRA_URL": "https://env-site.example.test", "JIRA_API_TOKEN": "env-api-token", "JIRA_EMAIL": "env@example.test",
			"JIRA_OAUTH_ACCESS_TOKEN": "env-oauth-token", "JIRA_CLOUD_ID": "env-cloud",
		} {
			GinkgoT().Setenv(key, value)
		}
	}

	connectionServer := func(handler http.HandlerFunc) *httptest.Server {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer GinkgoRecover()
			user, password, ok := r.BasicAuth()
			Expect(ok).To(BeTrue())
			Expect([]string{user, password}).To(Equal([]string{connectionUser, connectionToken}))
			w.Header().Set("Content-Type", "application/json")
			handler(w, r)
		}))
		DeferCleanup(server.Close)
		return server
	}

	It("sends the connection's credentials and ignores the environment", func() {
		ignoreEnvironment()
		server := connectionServer(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{"comments":[],"total":0}`) })
		client, err := NewClient(context.Background(), ClientOptions{Connection: basicConnection(server.URL)})
		Expect(err).NotTo(HaveOccurred())
		Expect(client.Site).To(Equal(server.URL))
		Expect(client.CloudID()).To(BeEmpty())
		_, err = client.Comments(context.Background(), "EXAMPLE-1")
		Expect(err).NotTo(HaveOccurred())
	})

	It("refuses a connection combined with another credential source", func() {
		_, err := NewClient(context.Background(), ClientOptions{Connection: basicConnection("https://example.atlassian.net"), Profile: "work"})
		Expect(err).To(MatchError(ContainSubstring("cannot be combined")))
	})

	It("refuses an unresolved connection credential", func() {
		conn := connection.JiraConnection{URL: "https://example.atlassian.net"}
		conn.Username = types.EnvVar{ValueStatic: connectionUser}
		conn.Password = types.EnvVar{ValueFrom: &types.EnvVarSource{}}
		_, err := NewClient(context.Background(), ClientOptions{Connection: &conn})
		Expect(err).To(HaveOccurred())
	})

	It("reads through the connection's site rather than the environment's", func() {
		root := GinkgoT().TempDir()
		GinkgoT().Setenv("XDG_CACHE_HOME", root)
		ignoreEnvironment()
		server := connectionServer(func(w http.ResponseWriter, r *http.Request) {
			switch filepath.Base(r.URL.Path) {
			case "myself":
				fmt.Fprint(w, `{"accountId":"account"}`)
			case "field", "remotelink":
				fmt.Fprint(w, `[]`)
			case "comment":
				fmt.Fprint(w, `{"total":0,"comments":[]}`)
			default:
				fmt.Fprint(w, `{"id":"123","key":"EXAMPLE-1","fields":{"summary":"From connection","project":{"id":"10001","key":"EXAMPLE"}}}`)
			}
		})
		issue, err := Read(context.Background(), ReadOptions{Key: "EXAMPLE-1", TTL: time.Hour, Connection: basicConnection(server.URL), Store: CatalogStore{Dir: GinkgoT().TempDir()}})
		Expect(err).NotTo(HaveOccurred())
		Expect(issue.Title).To(Equal("From connection"))
		Expect(issue.Site).To(Equal(server.URL))
		site, err := url.Parse(server.URL)
		Expect(err).NotTo(HaveOccurred())
		Expect(filepath.Join(root, ".gavel", "jira", site.Host, "EXAMPLE", "EXAMPLE-1.md")).To(BeAnExistingFile())
	})

	It("refuses a read given both ReadOptions.Connection and Client.Connection", func() {
		conn := basicConnection("https://example.atlassian.net")
		_, err := Read(context.Background(), ReadOptions{Key: "EXAMPLE-1", Dir: GinkgoT().TempDir(), Connection: conn, Client: ClientOptions{Connection: conn}})
		Expect(err).To(MatchError(ContainSubstring("not both")))
	})
})
