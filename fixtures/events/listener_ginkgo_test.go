package events

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/records"
)

// recorder is a Run that keeps what it was given.
type recorder struct {
	mu      sync.Mutex
	batches []fixtures.EventBatch
	result  func(ctx context.Context, batch *fixtures.EventBatch) error
}

func (r *recorder) run(ctx context.Context, batch *fixtures.EventBatch) Run {
	r.mu.Lock()
	r.batches = append(r.batches, *batch)
	result := r.result
	r.mu.Unlock()
	if result == nil {
		return Run{ID: "run-" + batch.ID}
	}
	return Run{ID: "run-" + batch.ID, Err: result(ctx, batch)}
}

// contents are what each run's events carried.
func (r *recorder) contents() [][]string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var all [][]string
	for _, batch := range r.batches {
		var of []string
		for _, event := range batch.Events {
			of = append(of, event.Content)
		}
		all = append(all, of)
	}
	return all
}

var _ = Describe("a listener", func() {
	var (
		dir  string
		runs *recorder
		on   fixtures.Triggers
	)
	BeforeEach(func() {
		dir, runs = GinkgoT().TempDir(), &recorder{}
		on = fixtures.Triggers{Sources: []fixtures.EventSource{{ID: "hook", Kind: "webhook"}}, Batch: fixtures.BatchPolicy{MaxEvents: 1}, MaxPending: 100}
	})
	open := func(host Host) (*Listener, error) {
		return Open(context.Background(), Options{File: filepath.Join(dir, "e.fixture.yaml"), WorkDir: dir, Host: host, On: on, Run: runs.run})
	}
	// serve runs a listener until the returned stop, which releases its store.
	serve := func() (*Listener, func()) {
		listener, err := open(Host{Loopback: true})
		Expect(err).NotTo(HaveOccurred())
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() { done <- listener.Serve(ctx) }()
		stop := sync.OnceFunc(func() {
			cancel()
			Eventually(done).WithTimeout(10 * time.Second).Should(Receive(BeNil()))
			Expect(listener.Close()).To(Succeed())
		})
		DeferCleanup(stop)
		return listener, stop
	}
	post := func(listener *Listener, body string, headers ...string) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPost, "/webhooks/hook?ref=main&token=s3cret", strings.NewReader(body))
		for i := 0; i < len(headers); i += 2 {
			request.Header.Set(headers[i], headers[i+1])
		}
		answered := httptest.NewRecorder()
		listener.Webhooks()["hook"].ServeHTTP(answered, request)
		return answered
	}
	soon := func(check func() [][]string) AsyncAssertion { return Eventually(check).WithTimeout(10 * time.Second) }
	statuses := func(listener *Listener) func() []records.BatchStatus {
		return func() []records.BatchStatus {
			var all []records.BatchStatus
			for _, batch := range listener.Status().Batches {
				all = append(all, batch.Status)
			}
			return all
		}
	}

	It("runs once per event, without what proved who sent it", func() {
		listener, _ := serve()
		Expect(post(listener, `{"a":1}`, "X-Kind", "push", "Authorization", "Bearer x", "X-Hub-Signature-256", "sha256=x").Code).To(Equal(http.StatusAccepted))
		soon(runs.contents).Should(Equal([][]string{{`{"a":1}`}}))
		event := runs.batches[0].Events[0]
		Expect(event.Headers).To(Equal(map[string]string{"X-Kind": "push"}))
		Expect(event.Params).To(Equal(map[string]string{"ref": "main"}))
		Expect(string(event.JSON)).To(Equal(`{"a":1}`))
		Eventually(statuses(listener)).Should(Equal([]records.BatchStatus{records.BatchPassed}))
		Expect(listener.Status().Pending).To(BeZero())
	})

	It("batches by group", func() {
		on.Batch = fixtures.BatchPolicy{MaxEvents: 2, Quiet: new(fixtures.Duration(300 * time.Millisecond)), GroupBy: "json.repo"}
		listener, _ := serve()
		for _, body := range []string{`{"repo":"a","n":1}`, `{"repo":"b","n":2}`, `{"repo":"a","n":3}`} {
			Expect(post(listener, body).Code).To(Equal(http.StatusAccepted))
		}
		soon(runs.contents).Should(Equal([][]string{{`{"repo":"a","n":1}`, `{"repo":"a","n":3}`}, {`{"repo":"b","n":2}`}}))
		Expect(runs.batches[0].Group).To(Equal("a"))
	})

	It("drops what if: refuses and what key: has seen, and refuses what they cannot read", func() {
		on.Sources[0].If, on.Sources[0].Key = `json.ok`, `headers["X-Id"]`
		listener, _ := serve()
		Expect(post(listener, `{"ok":true}`, "X-Id", "1").Body.String()).To(ContainSubstring("stored"))
		Expect(post(listener, `{"ok":true}`, "X-Id", "1").Body.String()).To(ContainSubstring("duplicate"))
		Expect(post(listener, `{"ok":false}`, "X-Id", "2").Body.String()).To(ContainSubstring("filtered"))
		Expect(post(listener, `{"ok":true}`).Code).To(Equal(http.StatusUnprocessableEntity))
		soon(runs.contents).Should(HaveLen(1))
		Consistently(runs.contents).WithTimeout(300 * time.Millisecond).Should(HaveLen(1))
		Expect(listener.Status().Sources[0]).To(And(HaveField("Stored", 1), HaveField("Duplicate", 1), HaveField("Filtered", 1), HaveField("Refused", 1)))
	})

	It("answers 503 while maxPending events wait, and takes them again after", func() {
		on.MaxPending = 1
		listener, _ := serve()
		listener.Pause(true)
		Expect(post(listener, `1`).Code).To(Equal(http.StatusAccepted))
		full := post(listener, `2`)
		Expect(full.Code).To(Equal(http.StatusServiceUnavailable))
		Expect(full.Header().Get("Retry-After")).NotTo(BeEmpty())
		listener.Pause(false)
		soon(runs.contents).Should(HaveLen(1))
		Expect(post(listener, `2`).Code).To(Equal(http.StatusAccepted))
	})

	It("goes on after a failed run", func() {
		runs.result = func(_ context.Context, batch *fixtures.EventBatch) error {
			if batch.Events[0].Content == "1" {
				return errors.New("boom")
			}
			return nil
		}
		listener, _ := serve()
		post(listener, `1`)
		post(listener, `2`)
		Eventually(statuses(listener)).WithTimeout(10 * time.Second).Should(Equal([]records.BatchStatus{records.BatchPassed, records.BatchFailed}))
		Expect(listener.Status().Batches[1].Error).To(Equal("boom"))
	})

	It("runs an interrupted batch again with its id, then the events that waited", func() {
		started := make(chan struct{}, 1)
		runs.result = func(ctx context.Context, _ *fixtures.EventBatch) error {
			started <- struct{}{}
			<-ctx.Done()
			return ctx.Err()
		}
		listener, stop := serve()
		post(listener, `1`)
		Eventually(started).WithTimeout(10 * time.Second).Should(Receive())
		post(listener, `2`)
		stop()
		interrupted := runs.batches[0]
		runs.batches, runs.result = nil, nil

		serve()
		soon(runs.contents).Should(Equal([][]string{{"1"}, {"2"}}))
		Expect(runs.batches[0].ID).To(Equal(interrupted.ID))
		Expect(runs.batches[0].Attempt).To(Equal(2))
	})

	It("abandons a batch interrupted three times", func() {
		started := make(chan struct{}, 1)
		runs.result = func(ctx context.Context, _ *fixtures.EventBatch) error {
			started <- struct{}{}
			<-ctx.Done()
			return ctx.Err()
		}
		listener, stop := serve()
		post(listener, `1`)
		for attempt := range maxAttempts {
			Eventually(started).WithTimeout(10*time.Second).Should(Receive(), fmt.Sprint(attempt))
			stop()
			listener, stop = serve()
		}
		Expect(statuses(listener)()).To(Equal([]records.BatchStatus{records.BatchAbandoned}))
		Expect(runs.contents()).To(HaveLen(maxAttempts))
	})

	It("replays a finished batch as a new one", func(ctx context.Context) {
		listener, _ := serve()
		post(listener, `1`)
		Eventually(statuses(listener)).WithTimeout(10 * time.Second).Should(Equal([]records.BatchStatus{records.BatchPassed}))
		Expect(listener.Replay(ctx, listener.Status().Batches[0].ID)).To(Succeed())
		soon(runs.contents).Should(Equal([][]string{{"1"}, {"1"}}))
		Expect(runs.batches[0].ID).NotTo(Equal(runs.batches[1].ID))
		Expect(listener.Replay(ctx, "none")).To(MatchError(ErrUnknown))
	})

	Describe("a webhook", func() {
		It("without authentication is only for this machine, and not for its browsers", func() {
			_, err := open(Host{})
			Expect(err).To(MatchError(ContainSubstring("add authentication")))
			listener, _ := serve()
			Expect(post(listener, `1`, "Origin", "https://example.com").Code).To(Equal(http.StatusForbidden))
		})

		It("with authentication refuses who does not pass it", func() {
			on.Sources[0].Config = []byte(`{"authentication":{"basic":{"username":{"value":"u"},"password":{"value":"p"}}}}`)
			listener, _ := serve()
			Expect(post(listener, `1`).Code).To(Equal(http.StatusUnauthorized))
			Expect(post(listener, `1`, "Authorization", "Basic dTpw").Code).To(Equal(http.StatusAccepted))
		})

		It("takes only a POST of text", func() {
			listener, _ := serve()
			got := httptest.NewRecorder()
			listener.Webhooks()["hook"].ServeHTTP(got, httptest.NewRequest(http.MethodGet, "/", nil))
			Expect(got.Code).To(Equal(http.StatusMethodNotAllowed))
			Expect(post(listener, "\xff").Code).To(Equal(http.StatusUnsupportedMediaType))
		})
	})

	It("names the kinds there are for one there is not", func() {
		on.Sources[0].Kind = "sqs"
		_, err := open(Host{Loopback: true})
		Expect(err).To(MatchError(And(ContainSubstring("pgnotify, webhook"), ContainSubstring("event-sqs"))))
	})
})
