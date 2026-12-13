// Tests the merged results page: /results/{repo}/{id,id,...} serves several
// shard artifacts as one run and hands the page the PR's shard list to filter by.
package ui

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sync/atomic"

	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/traces"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var shardsScript = regexp.MustCompile(`window\.__gavelShards = (.*?);</script>`)

var _ = Describe("merged shard results", func() {
	const mergedKey = "9001,9002"
	var base string
	var downloads *atomic.Int64

	BeforeEach(func() {
		base, downloads = dashboardResultArtifacts(map[string]testui.Snapshot{
			resultArtifactPath("acme/widgets", 9001): {Tests: []parsers.Test{{Name: "TestFromShardA", Passed: true}}},
			resultArtifactPath("acme/widgets", 9002): {Tests: []parsers.Test{{Name: "TestFromShardB", Failed: true}}},
			resultArtifactPath("acme/other", 9001):   {Tests: []parsers.Test{{Name: "TestFromOtherRepo", Passed: true}}},
		})
	})

	It("serves the merged run's API under the comma-separated artifact prefix", func() {
		resp := doRequest(newRequest(http.MethodGet, base+"/results/acme/widgets/"+mergedKey+"/api/tests", nil, nil))
		Expect(resp.StatusCode).To(Equal(http.StatusOK))
		body, err := io.ReadAll(resp.Body)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(body)).To(And(ContainSubstring("TestFromShardA"), ContainSubstring("TestFromShardB")))
		Expect(downloads.Load()).To(Equal(int64(2)))
		export := doRequest(newRequest(http.MethodGet, base+"/results/acme/widgets/"+mergedKey+"/tests.json", nil, nil))
		Expect(export.StatusCode).To(Equal(http.StatusOK))
		Expect(export.Header.Get("Cache-Control")).To(Equal("no-store"))
		Expect(resp.Header.Get("Cache-Control")).To(Equal("no-store"))
		Expect(downloads.Load()).To(Equal(int64(2)), "the export reuses the downloaded files")
	})

	It("hands the page every shard, marking the ones in the path selected", func() {
		resp := doRequest(newRequest(http.MethodGet, base+"/results/acme/widgets/"+mergedKey+"/lint?shard=9001:gavel-lint&shard=9002:gavel-test&shard=9003:gavel-bench", nil, nil))
		Expect(resp.StatusCode).To(Equal(http.StatusOK))
		body, err := io.ReadAll(resp.Body)
		Expect(err).NotTo(HaveOccurred())

		m := shardsScript.FindSubmatch(body)
		Expect(m).NotTo(BeNil(), string(body))
		var got struct {
			Base   string         `json:"base"`
			Shards []resultsShard `json:"shards"`
		}
		Expect(json.Unmarshal(m[1], &got)).To(Succeed())
		Expect(got.Base).To(Equal("/results/acme/widgets"))
		Expect(got.Shards).To(Equal([]resultsShard{
			{ArtifactID: 9001, Label: "gavel-lint", Selected: true},
			{ArtifactID: 9002, Label: "gavel-test", Selected: true},
			{ArtifactID: 9003, Label: "gavel-bench", Selected: false},
		}))
	})

	It("rejects a shard parameter without a label", func() {
		resp := doRequest(newRequest(http.MethodGet, base+"/results/acme/widgets/"+mergedKey+"/lint?shard=9001", nil, nil))
		Expect(resp.StatusCode).To(Equal(http.StatusBadRequest))
	})

	It("serves the static bundle even when the artifact is missing", func() {
		resp := doRequest(newRequest(http.MethodGet, base+"/results/acme/widgets/9999"+testui.BundlePath, nil, nil))
		Expect(resp.StatusCode).To(Equal(http.StatusOK))
		Expect(resp.Header.Get("Cache-Control")).To(Equal("public, max-age=300"))
		Expect(downloads.Load()).To(BeZero())
		page := doRequest(newRequest(http.MethodGet, base+"/results/acme/widgets/9999", nil, nil))
		Expect(page.StatusCode).To(Equal(http.StatusBadGateway))
		Expect(downloads.Load()).To(Equal(int64(1)), "the HTML response still validates its artifact")
	})

	It("loads each repository's result independently", func() {
		for _, expected := range []struct{ repo, test string }{{"widgets", "TestFromShardA"}, {"other", "TestFromOtherRepo"}} {
			resp := doRequest(newRequest(http.MethodGet, base+"/results/acme/"+expected.repo+"/9001/api/tests", nil, nil))
			Expect(resp.StatusCode).To(Equal(http.StatusOK))
			body, err := io.ReadAll(resp.Body)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(body)).To(ContainSubstring(expected.test))
		}
		Expect(downloads.Load()).To(Equal(int64(2)))
	})
})

var _ = Describe("artifact result traces", func() {
	It("reopens the trace per request and reports a store that has since moved", func(ctx SpecContext) {
		workDir := GinkgoT().TempDir()
		const runID = "artifact-replay"
		host, err := traces.Open(workDir, runID)
		Expect(err).NotTo(HaveOccurred())
		Expect(host.Close(ctx)).To(Succeed())
		base, downloads := dashboardResultArtifacts(map[string]testui.Snapshot{
			resultArtifactPath("acme/widgets", 9004): {Metadata: &testui.SnapshotMetadata{RunID: host.RunID(), StateRoot: workDir}},
		})
		runTraces := func() testui.RunTraces {
			resp := doRequest(newRequest(http.MethodGet, base+"/results/acme/widgets/9004/api/tests", nil, nil))
			Expect(resp.StatusCode).To(Equal(http.StatusOK))
			var snap testui.Snapshot
			Expect(json.NewDecoder(resp.Body).Decode(&snap)).To(Succeed())
			Expect(snap.Status.Traces).NotTo(BeNil())
			return snap.Status.Traces.Runs[host.RunID()]
		}
		Expect(runTraces().Mount).To(Equal(testui.QueryMount + "/" + host.RunID()))
		store := traces.StoreDir(workDir, host.RunID())
		Expect(os.Rename(store, store+"-moved")).To(Succeed())
		Expect(runTraces().Unavailable).To(ContainSubstring("is gone"))
		Expect(downloads.Load()).To(Equal(int64(1)))
	})
})

func resultArtifactPath(repo string, id int64) string {
	return fmt.Sprintf("/repos/%s/actions/artifacts/%d/zip", repo, id)
}

func dashboardResultArtifacts(snapshots map[string]testui.Snapshot) (string, *atomic.Int64) {
	GinkgoHelper()
	archives := make(map[string][]byte, len(snapshots))
	for path, snapshot := range snapshots {
		var data bytes.Buffer
		archive := zip.NewWriter(&data)
		entry, err := archive.Create("gavel-results.json")
		Expect(err).NotTo(HaveOccurred())
		Expect(json.NewEncoder(entry).Encode(snapshot)).To(Succeed())
		Expect(archive.Close()).To(Succeed())
		archives[path] = data.Bytes()
	}
	var downloads atomic.Int64
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		downloads.Add(1)
		archive, ok := archives[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(archive)
	}))
	DeferCleanup(upstream.Close)
	GinkgoT().Setenv("GITHUB_API_URL", upstream.URL)
	server := newDashboardTestServer(&Server{ghOpts: github.Options{Cache: &cache.Store{}, Token: "test-token", ArtifactCacheDir: GinkgoT().TempDir()}})
	return server.URL, &downloads
}
