// Tests how gavel ci upload gets results to a hosted gavel that is restarting, slow, or older than
// this one: compressed, retried while the failure is temporary, and uncompressed for a server that
// doesn't read gzip.
package main

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ciAttempt is one upload a fake hosted gavel received.
type ciAttempt struct {
	Method, Path, Encoding, Body string
}

// fakeHostedGavel answers each upload with the next of answers, repeating the last one.
func fakeHostedGavel(t *testing.T, answers ...http.HandlerFunc) (string, *[]ciAttempt) {
	t.Helper()
	attempts := &[]ciAttempt{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body io.Reader = r.Body
		if r.Header.Get("Content-Encoding") == "gzip" {
			reader, err := gzip.NewReader(r.Body)
			if !assert.NoError(t, err) {
				return
			}
			body = reader
		}
		data, err := io.ReadAll(body)
		assert.NoError(t, err)
		*attempts = append(*attempts, ciAttempt{r.Method, r.URL.Path, r.Header.Get("Content-Encoding"), string(data)})
		answers[min(len(*attempts), len(answers))-1](w, r)
	}))
	t.Cleanup(server.Close)
	return server.URL, attempts
}

func ciAnswer(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Accept-Encoding", "gzip")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

func gitlabJob(key string) string {
	return map[string]string{"GITLAB_CI": "true", "GAVEL_ID_TOKEN": "gitlab-token"}[key]
}

func TestCIUploadRetries(t *testing.T) {
	const results, stored = `{"tests":[]}`, `{"runId":"run-2026-12-29T05-00-03Z"}`
	sent := ciAttempt{http.MethodPut, "/api/ci/results/run-2026-12-29T05-00-03Z", "gzip", results}
	raw := sent
	raw.Encoding = ""
	dropped := func(http.ResponseWriter, *http.Request) { panic(http.ErrAbortHandler) }
	brokenRefusal := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "100")
		w.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(w, `{"error"`)
	}
	oldServer := func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":"decode the results as a gavel snapshot: invalid character '\\x1f'"}`, http.StatusBadRequest)
	}
	for name, tc := range map[string]struct {
		answers []http.HandlerFunc
		want    []ciAttempt
		err     string
	}{
		"a server that answers takes one compressed upload": {
			answers: []http.HandlerFunc{ciAnswer(http.StatusOK, stored)}, want: []ciAttempt{sent}},
		"a restarting server is tried again": {
			answers: []http.HandlerFunc{ciAnswer(http.StatusServiceUnavailable, ""), ciAnswer(http.StatusBadGateway, ""), ciAnswer(http.StatusOK, stored)},
			want:    []ciAttempt{sent, sent, sent}},
		"a dropped connection is tried again": {
			answers: []http.HandlerFunc{dropped, ciAnswer(http.StatusOK, stored)}, want: []ciAttempt{sent, sent}},
		"a refusal is final": {
			answers: []http.HandlerFunc{ciAnswer(http.StatusForbidden, `{"error":"not linked"}`)}, want: []ciAttempt{sent},
			err: "upload the results: HTTP 403: not linked"},
		"a refusal whose reply breaks off is final": {
			answers: []http.HandlerFunc{brokenRefusal}, want: []ciAttempt{sent}, err: "upload the results: HTTP 403"},
		"results the server can't read are final": {
			answers: []http.HandlerFunc{ciAnswer(http.StatusBadRequest, `{"error":"not a snapshot"}`)}, want: []ciAttempt{sent},
			err: "upload the results: HTTP 400: not a snapshot"},
		"a server older than compressed uploads gets them uncompressed": {
			answers: []http.HandlerFunc{oldServer, ciAnswer(http.StatusOK, stored)}, want: []ciAttempt{sent, raw}},
		"a server that stays down fails with its last answer": {
			answers: []http.HandlerFunc{ciAnswer(http.StatusServiceUnavailable, "")}, want: []ciAttempt{sent, sent, sent},
			err: "gave up after 3 attempts: upload the results: HTTP 503"},
	} {
		t.Run(name, func(t *testing.T) {
			server, attempts := fakeHostedGavel(t, tc.answers...)
			runID, err := ciUpload{
				Server: server, RunID: "run-2026-12-29T05-00-03Z", Data: []byte(results), Getenv: gitlabJob,
				Client: http.DefaultClient, Waits: []time.Duration{time.Millisecond, time.Millisecond}, Log: io.Discard,
			}.Send(context.Background())
			assert.Equal(t, tc.want, *attempts)
			if tc.err != "" {
				require.EqualError(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, "run-2026-12-29T05-00-03Z", runID)
		})
	}
}

func TestCIUploadStopsWaitingWhenTheJobIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	server, attempts := fakeHostedGavel(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		cancel()
	})
	var log strings.Builder
	_, err := ciUpload{Server: server, Data: []byte(`{}`), Getenv: gitlabJob, Client: http.DefaultClient,
		Waits: []time.Duration{time.Hour}, Log: &log}.Send(ctx)
	require.ErrorIs(t, err, context.Canceled)
	assert.Len(t, *attempts, 1)
}

func TestARepetitiveSnapshotIsSentMuchSmaller(t *testing.T) {
	data, err := json.Marshal(map[string]string{"log_tail": strings.Repeat("=== RUN   TestSomething\n", 100_000)})
	require.NoError(t, err)
	var length int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		length = r.ContentLength
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"runId":"run-1"}`)
	}))
	t.Cleanup(server.Close)
	_, err = sendCIResults(context.Background(), http.DefaultClient, server.URL, ciCredential{token: "token"}, "", data)
	require.NoError(t, err)
	assert.Positive(t, length)
	assert.Less(t, length, int64(len(data)/20))
}
