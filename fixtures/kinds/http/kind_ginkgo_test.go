package http

import (
	"context"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	_ "github.com/flanksource/gavel/fixtures/types"
)

func TestHTTP(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "HTTP fixture kind")
}

func testHandler(polls *atomic.Int32) http.Handler {
	mux := http.NewServeMux()
	reply := func(w http.ResponseWriter, value any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(value)
	}
	mux.HandleFunc("/echo/", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		reply(w, map[string]any{"method": r.Method, "path": r.URL.RequestURI(), "body": string(body), "type": r.Header.Get("Content-Type"),
			"auth": r.Header.Get("Authorization"), "key": r.Header.Get("X-Api-Key"), "id": int64(10946006)})
	})
	mux.HandleFunc("/missing", func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "no such thing", http.StatusNotFound) })
	mux.HandleFunc("/moved", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/echo/moved", http.StatusFound) })
	mux.HandleFunc("/binary", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte{0xff, 0x00, 0xfe}) })
	mux.HandleFunc("/login", func(w http.ResponseWriter, _ *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "session", Value: "cookie-value-1"})
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, map[string]any{"access_token": "issued-token", "token_type": "Bearer", "expires_in": 3600})
	})
	mux.HandleFunc("/slow", func(w http.ResponseWriter, _ *http.Request) {
		if polls.Add(1) < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		reply(w, map[string]any{"ready": true})
	})
	return mux
}

var _ = Describe("http steps", func() {
	var server *httptest.Server
	var polls atomic.Int32
	BeforeEach(func() {
		polls.Store(0)
		server = httptest.NewServer(testHandler(&polls))
		DeferCleanup(server.Close)
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
	})
	run := func(document string) []fixtures.FixtureResult {
		GinkgoHelper()
		dir := GinkgoT().TempDir()
		document = "kind: Fixture\n" + strings.ReplaceAll(document, "SERVER", server.URL)
		node, err := fixtures.ParseFixtureDocuments(filepath.Join(dir, "http.fixture.yaml"), []byte(document), fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		results, _, err := fixtures.RunNodes(context.Background(), []*fixtures.FixtureNode{node}, fixtures.RunOptions{WorkDir: dir})
		Expect(err).NotTo(HaveOccurred())
		return results
	}
	expectPass := func(results []fixtures.FixtureResult) {
		GinkgoHelper()
		for _, result := range results {
			Expect(result.Status).To(Equal(task.StatusPASS), "%s: %s\n%s", result.Name, result.Error, result.CELTrace)
		}
	}
	reported := func(results []fixtures.FixtureResult) string {
		GinkgoHelper()
		raw, err := json.Marshal(results)
		Expect(err).NotTo(HaveOccurred())
		return string(raw)
	}

	It("gives the response to the step's cel and to later steps", func() {
		expectPass(run(`
steps:
  - {id: get, kind: http, url: "SERVER/echo/a?q=1", cel: "statusCode == 200 && json.id == 10946006 && json.path == '/echo/a?q=1' && headers['content-type'] == 'application/json' && timings.totalMs > 0.0"}
  - {id: post, kind: http, url: "SERVER/echo/b", body: {from: "{{.get.json.method}}", n: 2}, cel: "json.method == 'POST' && json.body == '{\"from\":\"GET\",\"n\":2}' && json.type == 'application/json'"}
  - {id: text, kind: http, url: "SERVER/echo/c", method: put, headers: {content-type: text/plain}, body: hi, cel: "json.method == 'PUT' && json.body == 'hi' && json.type == 'text/plain'"}
  - {id: moved, kind: http, url: "SERVER/moved", cel: "redirects == 1 && url.endsWith('/echo/moved')"}
  - {id: stayed, kind: http, url: "SERVER/moved", followRedirects: false, expectStatus: 302, cel: "headers.location == '/echo/moved'"}
  - {id: head, kind: http, url: "SERVER/echo/d", method: HEAD, cel: "statusCode == 200 && body == ''"}
  - {id: binary, kind: http, url: "SERVER/binary", cel: "body == '' && bodyBase64 == '/wD+'"}
`))
	})

	It("fails on a status it does not expect, quoting the response, and retries by it", func() {
		results := run(`
steps:
  - {id: missing, kind: http, url: "SERVER/missing", continueOnError: true}
  - {id: expected, kind: http, url: "SERVER/missing", expectStatus: [404, 410]}
  - {id: retried, kind: http, url: "SERVER/slow", retry: {attempts: 5, when: "statusCode == 503", delay: 1ms}, cel: json.ready}
`)
		Expect(results[0].Status).To(Equal(task.StatusFAIL))
		Expect(results[0].Error).To(Equal("GET " + server.URL + "/missing returned 404, want 2xx: no such thing"))
		Expect(results[1].Status).To(Equal(task.StatusPASS), results[1].Error)
		Expect(results[2].Status).To(Equal(task.StatusPASS), results[2].Error)
		Expect(results[2].Metadata["attempts"]).To(HaveLen(3))
	})

	It("waits for a server that refuses, then answers", func() {
		expectPass(run(`
steps:
  - {id: ready, kind: http, url: "SERVER/slow", wait: {until: "statusCode == 200 && json.ready", interval: 1ms, timeout: 20s}, cel: "statusCode == 200"}
`))
		Expect(polls.Load()).To(BeEquivalentTo(3))
	})

	It("says why nothing answered, while it waits and when it does not", func() {
		server.Close()
		results := run(`
steps:
  - {id: once, kind: http, url: "SERVER/echo/", continueOnError: true}
  - {id: waited, kind: http, url: "SERVER/echo/", wait: {until: "statusCode == 200", interval: 1ms, attempts: 2}}
`)
		Expect(results[0].Status).To(Equal(task.StatusERR))
		Expect(results[0].Error).To(ContainSubstring("could not connect"))
		Expect(results[1].Status).To(Equal(task.StatusFAIL))
		Expect(results[1].Error).To(ContainSubstring("could not connect"))
	})

	DescribeTable("refuses what a wait would get wrong", func(step, problem string) {
		results := run("steps:\n  - {id: a, kind: http, url: SERVER/echo/, wait: {until: 'true'}, " + step + "}\n")
		Expect(results[0].Status).To(Equal(task.StatusERR))
		Expect(results[0].Error).To(ContainSubstring(problem))
	},
		Entry("a repeated write", "method: POST", "over and over"),
		Entry("two judges", "expectStatus: 200", "wait.until"),
	)

	It("ends at the step's timeout", func() {
		hang := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
		defer hang.Close()
		results := run("steps:\n  - {id: hung, kind: http, url: " + hang.URL + ", timeout: 1s}\n")
		Expect(results[0].TimedOut).To(BeTrue(), results[0].Error)
	})

	It("logs in as its connection, at its connection's address", func() {
		results := run(`
connections:
  basic: {type: http, url: "SERVER/echo/", username: me, password: "p@ss:word"}
  bearer: {type: http, url: SERVER/echo, properties: {bearer: bearer-token-1}}
  key: {type: http, url: SERVER/echo, properties: {headers: '[{"name":"X-Api-Key","value":"api-key-1"}]'}}
  oauth: {type: http, url: SERVER/echo, properties: {clientID: app, clientSecret: client-secret-1, tokenURL: SERVER/token}}
steps:
  - {id: basic, kind: http, connection: basic, url: "a/b?x=1", cel: "json.auth == 'Basic bWU6cEBzczp3b3Jk' && json.path == '/echo/a/b?x=1'"}
  - {id: bearer, kind: http, connection: bearer, url: /c, cel: "json.auth == 'Bearer bearer-token-1' && json.path == '/echo/c'"}
  - {id: key, kind: http, connection: key, url: "SERVER/echo/d", cel: "json.key == 'api-key-1'"}
  - {id: oauth, kind: http, connection: oauth, url: /e, cel: "json.auth == 'Bearer issued-token'"}
`)
		expectPass(results)
		for _, credential := range []string{"p@ss:word", "\"Basic bWU6", "bearer-token-1", "api-key-1", "issued-token", "client-secret-1"} {
			Expect(reported(results)).NotTo(ContainSubstring(credential))
		}
	})

	It("never sends a connection's credentials to another address", func() {
		results := run(`
connections:
  key: {type: http, url: SERVER/echo, properties: {headers: '[{"name":"X-Api-Key","value":"api-key-1"}]'}}
steps:
  - {id: elsewhere, kind: http, connection: key, url: "https://example.invalid/", continueOnError: true}
  - {id: redirected, kind: http, connection: key, url: /a, followRedirects: true, continueOnError: true}
  - {id: twice, kind: http, connection: key, url: /a, headers: {x-api-key: mine}}
`)
		Expect(results[0].Error).To(ContainSubstring("example.invalid"))
		Expect(results[1].Error).To(ContainSubstring("followRedirects"))
		Expect(results[2].Error).To(ContainSubstring("X-Api-Key"))
	})

	It("redacts the credentials the step itself sends, and the session it is given", func() {
		results := run(`
steps:
  - {id: login, kind: http, url: SERVER/login, headers: {Authorization: "Bearer own-token-1"}}
  - {id: use, kind: http, url: SERVER/echo/, headers: {Authorization: "Bearer own-token-1"}, cel: "json.auth == 'Bearer own-token-1' && login.headers['set-cookie'] == 'session=cookie-value-1'"}
`)
		expectPass(results)
		Expect(reported(results)).NotTo(Or(ContainSubstring("own-token-1"), ContainSubstring("cookie-value-1")))
	})

	It("trusts the certificate of its connection, and takes curl's own options", func() {
		secure := httptest.NewTLSServer(testHandler(&polls))
		defer secure.Close()
		ca := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: secure.Certificate().Raw}))
		quoted, err := json.Marshal(ca)
		Expect(err).NotTo(HaveOccurred())
		results := run(fmt.Sprintf(`
connections:
  trusted: {type: http, url: %[1]s/echo, properties: {ca: %[2]s}}
steps:
  - {id: untrusted, kind: http, url: %[1]s/echo/, continueOnError: true}
  - {id: trusted, kind: http, connection: trusted}
  - {id: skipped, kind: http, url: %[1]s/echo/, curl: {tls: {insecureSkipVerify: true}, connection: {connectTimeout: 5s}}}
`, secure.URL, quoted))
		Expect(results[0].Status).To(Equal(task.StatusERR))
		expectPass(results[1:])
	})

	It("goes through the proxy that a trace gives the step's processes", func() {
		var proxied atomic.Int32
		proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			proxied.Add(1)
			_, _ = w.Write([]byte("via proxy"))
		}))
		defer proxy.Close()
		expectPass(run("env: {http_proxy: " + proxy.URL + "}\nsteps:\n  - {id: a, kind: http, url: 'http://example.invalid/', cel: \"body == 'via proxy'\"}\n"))
		Expect(proxied.Load()).To(BeEquivalentTo(1))
	})

	DescribeTable("joins a path to the connection's URL", func(base, target, want string) {
		parsed, err := url.Parse(base)
		Expect(err).NotTo(HaveOccurred())
		Expect(beneath(parsed, target)).To(Equal(want))
	},
		Entry("none", "https://a.test/v1?t=1", "", "https://a.test/v1?t=1"),
		Entry("a path", "https://a.test/v1/", "/users/", "https://a.test/v1/users/"),
		Entry("queries", "https://a.test/v1?t=1", "users?q=a%20b", "https://a.test/v1/users?t=1&q=a%20b"),
		Entry("an escaped path", "https://a.test", "a%2Fb", "https://a.test/a%2Fb"),
		Entry("the same origin", "https://a.test/v1", "https://A.test:443/other", "https://A.test:443/other"),
	)
})
