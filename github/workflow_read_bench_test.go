package github

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"

	"github.com/flanksource/gavel/github/cache"
)

func BenchmarkWorkflowRead(b *testing.B) {
	const runPath = "/repos/acme/widgets/actions/runs/17"
	const run = `{"id":17,"run_attempt":1,"name":"CI","status":"completed","conclusion":"success"}`
	const jobs = `{"total_count":2,"jobs":[{"id":101,"run_id":17,"name":"lint","status":"completed","conclusion":"success"},{"id":102,"run_id":17,"name":"test","status":"completed","conclusion":"success"}]}`
	for _, mode := range []string{"cold", "warm", "forced"} {
		b.Run(mode, func(b *testing.B) {
			var calls atomic.Int64
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				switch r.URL.Path {
				case runPath:
					_, _ = io.WriteString(w, run)
				case runPath + "/attempts/1/jobs":
					_, _ = io.WriteString(w, jobs)
				default:
					http.NotFound(w, r)
				}
			}))
			defer server.Close()
			b.Setenv("GITHUB_API_URL", server.URL)
			opts := Options{Repo: "acme/widgets", Token: "example", Cache: &cache.Store{}}
			read := func(force bool) {
				result, err := FetchRunJobs(opts, 17, RunLogOptions{Revalidate: force})
				if err != nil {
					b.Fatal(err)
				}
				if len(result.Jobs) != 2 {
					b.Fatalf("expected two jobs, got %d", len(result.Jobs))
				}
			}
			read(false)
			calls.Store(0)
			for i := 0; b.Loop(); i++ {
				if mode == "cold" {
					opts.Token = "example-" + strconv.Itoa(i)
				}
				read(mode == "forced")
			}
			want := int64(2 * b.N)
			if mode == "warm" {
				want = 0
			}
			if calls.Load() != want {
				b.Fatalf("expected %d upstream requests, got %d", want, calls.Load())
			}
			b.ReportMetric(float64(calls.Load())/float64(b.N), "requests/op")
		})
	}
}
