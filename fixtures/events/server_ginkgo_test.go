package events

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
)

var _ = Describe("the events server", func() {
	var (
		server  *Server
		handler http.Handler
		file    string
		runs    *recorder
	)
	options := func(dir, name, path string) Options {
		return Options{File: filepath.Join(dir, name), WorkDir: dir, Host: Host{Loopback: true}, Run: runs.run, On: fixtures.Triggers{
			Sources: []fixtures.EventSource{{ID: "hook", Kind: "webhook", Config: json.RawMessage(`{"path":"` + path + `"}`)}},
			Batch:   fixtures.BatchPolicy{MaxEvents: 1}, MaxPending: 10}}
	}
	BeforeEach(func() {
		dir := GinkgoT().TempDir()
		runs = &recorder{}
		server, file = &Server{}, filepath.Join(dir, "a.fixture.yaml")
		Expect(server.Add(context.Background(), options(dir, "a.fixture.yaml", "deploys/prod"))).To(Succeed())
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() { done <- server.Serve(ctx) }()
		DeferCleanup(func() {
			cancel()
			Eventually(done).WithTimeout(10 * time.Second).Should(Receive(BeNil()))
			Expect(server.Close()).To(Succeed())
		})
		protect := func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer ui" {
					w.WriteHeader(http.StatusUnauthorized)
					return
				}
				next.ServeHTTP(w, r)
			})
		}
		handler = server.Handler(protect, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) }))
	})
	request := func(method, path, body string, headers ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		for i := 0; i < len(headers); i += 2 {
			r.Header.Set(headers[i], headers[i+1])
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	act := func(action string, body map[string]any) *httptest.ResponseRecorder {
		encoded, err := json.Marshal(body)
		Expect(err).NotTo(HaveOccurred())
		return request(http.MethodPost, "/api/events/"+action, string(encoded), "Authorization", "Bearer ui", "Content-Type", "application/json")
	}

	It("takes webhooks without the UI's token, and leaves the rest to the UI", func() {
		Expect(server.Webhooks()).To(Equal([]string{"/webhooks/deploys/prod"}))
		Expect(request(http.MethodPost, "/webhooks/deploys/prod", `{}`).Code).To(Equal(http.StatusAccepted))
		Expect(request(http.MethodPost, "/webhooks/other", `{}`).Code).To(Equal(http.StatusNotFound))
		Expect(request(http.MethodGet, "/api/tests", "").Code).To(Equal(http.StatusTeapot))
	})

	It("keeps its API behind the UI's token, and from forms of other sites", func() {
		Expect(request(http.MethodGet, "/api/events", "").Code).To(Equal(http.StatusUnauthorized))
		Expect(request(http.MethodPost, "/api/events/pause", "", "Authorization", "Bearer ui", "Content-Type", "text/plain").Code).To(Equal(http.StatusUnsupportedMediaType))
	})

	It("sends a test event, pauses, and replays", func() {
		Expect(act("send", map[string]any{"file": file, "source": "hook", "event": map[string]any{"n": 1}}).Body.String()).To(ContainSubstring("stored"))
		Eventually(runs.contents).WithTimeout(10 * time.Second).Should(Equal([][]string{{`{"n":1}`}}))
		var statuses Statuses
		Eventually(func() bool {
			Expect(json.Unmarshal(request(http.MethodGet, "/api/events", "", "Authorization", "Bearer ui").Body.Bytes(), &statuses)).To(Succeed())
			return statuses.Files[0].Batches[0].Status.Finished()
		}).WithTimeout(10 * time.Second).Should(BeTrue())
		Expect(act("pause", map[string]any{"file": file}).Code).To(Equal(http.StatusAccepted))
		Expect(act("replay", map[string]any{"file": file, "batch": statuses.Files[0].Batches[0].ID}).Code).To(Equal(http.StatusAccepted))
		Consistently(runs.contents).WithTimeout(300 * time.Millisecond).Should(HaveLen(1))
		Expect(act("resume", map[string]any{"file": file}).Code).To(Equal(http.StatusAccepted))
		Eventually(runs.contents).WithTimeout(10 * time.Second).Should(HaveLen(2))
		Expect(act("replay", map[string]any{"file": "other"}).Code).To(Equal(http.StatusNotFound))
	})

	It("gives a test event the headers it was sent with, named as a webhook's are", func() {
		server.listeners[0].source("hook").Key = `headers["X-Delivery"]`
		event := map[string]any{"file": file, "source": "hook", "event": 1, "headers": map[string]any{"x-delivery": "d1"}}
		Expect(act("send", event).Body.String()).To(ContainSubstring("stored"))
		Expect(act("send", event).Body.String()).To(ContainSubstring("duplicate"))
	})

	It("refuses two sources on one path", func() {
		dir, both := GinkgoT().TempDir(), &Server{}
		Expect(both.Add(context.Background(), options(dir, "a.fixture.yaml", "deploys/prod"))).To(Succeed())
		Expect(both.Add(context.Background(), options(dir, "b.fixture.yaml", "deploys/prod"))).To(MatchError(ContainSubstring("already receives /webhooks/deploys/prod")))
		Expect(both.Close()).To(Succeed())
	})
})
