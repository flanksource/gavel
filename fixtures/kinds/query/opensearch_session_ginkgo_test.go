package query_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
)

// searchDelay holds the first search open long enough for an autoDiagnose -1
// sampler to read the cluster while the search task is running.
const searchDelay = 500 * time.Millisecond

// stubCluster is an OpenSearch that answers one scroll walk of two hits and
// the _tasks, _cluster/health and _nodes reads of the walk's sampler, listing
// the running search as a task under the X-Opaque-Id it was sent with.
// _tasks waits for the search to arrive, so a sampler that starts at once
// still sees the task the search runs as.
type stubCluster struct {
	mu        sync.Mutex
	opaqueID  string
	sampled   []string
	searching chan struct{}
	arrived   sync.Once
}

func newStubCluster() *stubCluster { return &stubCluster{searching: make(chan struct{})} }

func (c *stubCluster) serve(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	path := r.URL.Path
	switch {
	case r.Method == http.MethodHead:
		w.WriteHeader(http.StatusOK)
	case path == "/_tasks":
		select {
		case <-c.searching:
		case <-time.After(searchDelay):
		}
		c.mu.Lock()
		c.sampled = append(c.sampled, path)
		opaqueID := c.opaqueID
		c.mu.Unlock()
		_, _ = fmt.Fprintf(w, `{"tasks":[{"node":"n1","id":3,"action":"indices:data/read/search","running_time_in_nanos":250000000,"cancellable":true,"headers":{"X-Opaque-Id":%q}}]}`, opaqueID)
	case path == "/_cluster/health":
		_, _ = fmt.Fprint(w, `{"cluster_name":"logs-test","status":"yellow","active_shards_percent_as_number":50,"unassigned_shards":2}`)
	case strings.HasPrefix(path, "/_nodes/"):
		_, _ = fmt.Fprint(w, `{"nodes":{"n1":{"jvm":{"mem":{"heap_used_percent":61}},"thread_pool":{"search":{"active":1,"queue":3,"rejected":0}}}}}`)
	case path == "/_search/scroll" && r.Method == http.MethodDelete:
		_, _ = fmt.Fprint(w, `{"succeeded":true,"num_freed":1}`)
	case path == "/_search/scroll":
		_, _ = fmt.Fprint(w, `{"_scroll_id":"scroll-1","hits":{"total":{"value":2,"relation":"eq"},"hits":[]}}`)
	case strings.HasSuffix(path, "/_search"):
		c.mu.Lock()
		c.opaqueID = r.Header.Get("X-Opaque-Id")
		c.mu.Unlock()
		c.arrived.Do(func() { close(c.searching) })
		time.Sleep(searchDelay)
		_, _ = fmt.Fprint(w, `{"_scroll_id":"scroll-1","hits":{"total":{"value":2,"relation":"eq"},"hits":[`+
			`{"_index":"logs","_id":"a","_source":{"message":"first"},"sort":[1]},`+
			`{"_index":"logs","_id":"b","_source":{"message":"second"},"sort":[2]}]}}`)
	default:
		http.Error(w, `{"error":"stub opensearch does not answer `+r.Method+" "+path+`"}`, http.StatusNotFound)
	}
}

// searchFixture is a fixture with one query step reading the stored `logs`
// opensearch profile.
func searchFixture(extra string) string {
	return `
kind: Fixture
steps:
  - id: search
    kind: query
    query: {profile: logs}
    records: {threshold: -1}
` + extra
}

var _ = Describe("query step on an opensearch search", func() {
	var (
		cluster *stubCluster
		dir     string
	)
	BeforeEach(func() {
		cluster = newStubCluster()
		server := httptest.NewServer(http.HandlerFunc(cluster.serve))
		DeferCleanup(server.Close)
		GinkgoT().Setenv("XDG_CONFIG_HOME", GinkgoT().TempDir())
		dir = GinkgoT().TempDir()
		writeFile(filepath.Join(dir, ".profiles", "logs.yaml"), "profile: logs\nprovider:\n  type: opensearch\n  options:\n"+
			"    address: "+server.URL+"\n    index: logs\n    search:\n      query: {op: match_all}\n")
	})

	It("records the search's opaque id as its session and streams the task, cluster health, node pressure and progress", func() {
		result := runYAML(dir, searchFixture(`    autoDiagnose: -1
    cel: rowCount == 2 && session.engine == 'opensearch'
`), fixtures.RunOptions{})
		Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
		record := queryRecord(result)
		Expect(record).NotTo(HaveKey("diagnoseError"))
		Expect(record["session"]).To(And(
			HaveKeyWithValue("engine", "opensearch"),
			HaveKeyWithValue("queryId", cluster.opaqueID),
			HaveKeyWithValue("server", "logs-test"),
			HaveKeyWithValue("database", "logs"),
		))
		Expect(cluster.opaqueID).To(HavePrefix("commons-db-query-"))
		Expect(record["diagnose"]).To(ContainElement(And(
			HaveKeyWithValue("engine", "opensearch"),
			HaveKeyWithValue("state", "running"),
			HaveKeyWithValue("queryId", cluster.opaqueID),
			HaveKeyWithValue("taskId", "n1:3"),
			HaveKeyWithValue("cancellable", true),
			HaveKeyWithValue("cluster", "logs-test"),
			HaveKeyWithValue("status", "yellow"),
			HaveKeyWithValue("unassignedShards", BeNumerically("==", 2)),
			HaveKeyWithValue("heapPercent", BeNumerically("==", 61)),
			HaveKeyWithValue("searchQueue", BeNumerically("==", 3)),
		)))
	})

	It("takes no samples when autoDiagnose is 0s", func() {
		result := runYAML(dir, searchFixture(`    autoDiagnose: 0s
    cel: rowCount == 2
`), fixtures.RunOptions{})
		Expect(result.Status).To(Equal(task.StatusPASS), result.Error+result.CELTrace)
		Expect(queryRecord(result)).NotTo(HaveKey("diagnose"))
		Expect(cluster.sampled).To(BeEmpty())
	})
})
