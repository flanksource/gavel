package ui

import (
	"encoding/json"
	"fmt"
	"html"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/prwatch"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/testrunner/ui/queryapp"
)

type GavelResultsSummary = prwatch.GavelResultsSummary

func aggregateGavelSummaries(shards []*GavelResultsSummary) *GavelResultsSummary {
	return prwatch.AggregateGavelSummaries(shards)
}

func computeGavelSummary(jsonBytes []byte, artifactID int64, artifactURL string) *GavelResultsSummary {
	return prwatch.ComputeGavelSummary(jsonBytes, github.GavelArtifact{ArtifactID: artifactID, ArtifactURL: artifactURL})
}

func fetchGavelArtifacts(opts github.Options, artifacts []github.GavelArtifact) []*GavelResultsSummary {
	return prwatch.FetchGavelArtifacts(opts, artifacts)
}

// listUploadedGavelArtifacts lists the gavel artifacts the PR head's workflow
// runs uploaded, logging the runs it could not list.
func listUploadedGavelArtifacts(opts github.Options, headRunIDs []int64) ([]github.GavelArtifact, error) {
	uploaded, err := github.FindRunGavelArtifacts(opts, headRunIDs)
	if err != nil && (opts.Context == nil || opts.Context.Err() == nil) {
		logger.Warnf("%s: %v", opts.Repo, err)
	}
	return uploaded, err
}

// unlinkedGavelArtifacts picks the uploaded artifacts no sticky comment links
// to, so results show when the action ran with `comment: false`. A workflow
// that ran more than once on the head commit (push and pull_request, or a
// re-run) uploads the same artifact each time, so each workflow's artifact name
// counts once: not at all when a comment links one copy, else its newest upload.
func unlinkedGavelArtifacts(linked, uploaded []github.GavelArtifact, runs map[int64]*model.WorkflowRun) []github.GavelArtifact {
	type key struct {
		workflow, run int64 // run only when the run's workflow is unknown
		name          string
	}
	keyOf := func(artifact github.GavelArtifact) key {
		if run := runs[artifact.RunID]; run != nil && run.WorkflowID != 0 {
			return key{workflow: run.WorkflowID, name: artifact.StickyID}
		}
		return key{run: artifact.RunID, name: artifact.StickyID}
	}
	commented := map[key]bool{}
	newest := map[key]int{}
	var order []key
	for i, artifact := range uploaded {
		k := keyOf(artifact)
		if slices.ContainsFunc(linked, func(l github.GavelArtifact) bool { return l.ArtifactID == artifact.ArtifactID }) {
			commented[k] = true
			continue
		}
		j, seen := newest[k]
		if !seen {
			order = append(order, k)
		}
		if !seen || artifact.CreatedAt.After(uploaded[j].CreatedAt) {
			newest[k] = i
		}
	}
	labels := map[string]bool{}
	for _, artifact := range linked {
		labels[artifact.StickyID] = true
	}
	var out []github.GavelArtifact
	for _, k := range order {
		if commented[k] {
			continue
		}
		artifact := uploaded[newest[k]]
		// Two workflows may both upload the default "gavel-results".
		if run := runs[artifact.RunID]; labels[artifact.StickyID] && run != nil {
			artifact.StickyID = run.Name + "/" + artifact.StickyID
		}
		labels[artifact.StickyID] = true
		out = append(out, artifact)
	}
	return out
}

// artifactCache keys a shard list by artifact IDs, prefixed in hosted mode by
// the organization and its repository workspace.
type artifactCache struct {
	mu      sync.RWMutex
	entries map[string]*artifactEntry
}

type artifactEntry struct {
	srv     *testui.Server
	handler http.Handler
}

var globalArtifactCache = &artifactCache{
	entries: make(map[string]*artifactEntry),
}

func (c *artifactCache) get(id string) (*artifactEntry, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	e, ok := c.entries[id]
	return e, ok
}

func (c *artifactCache) put(id string, e *artifactEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()
	// Cap at 50 entries — simple eviction: drop everything when full, closing
	// the trace stores the dropped runs reopened.
	if len(c.entries) >= 50 {
		for id, dropped := range c.entries {
			if err := dropped.srv.CloseTraces(); err != nil {
				logger.Errorf("close the trace stores of artifacts %s: %v", id, err)
			}
		}
		c.entries = make(map[string]*artifactEntry)
	}
	c.entries[id] = e
}

// getOrCreateArtifacts returns the cached server for the artifact list, or
// downloads and caches one. Several artifacts are merged into one run — the
// unified view across a PR's shards.
func (s *Server) getOrCreateArtifacts(artifactIDs []int64, repo, key string) (*artifactEntry, error) {
	if e, ok := globalArtifactCache.get(key); ok {
		return e, nil
	}
	opts := s.ghOpts
	opts.Repo = repo
	snap, err := loadArtifactSnapshot(opts, artifactIDs)
	if err != nil {
		return nil, err
	}
	srv := testui.NewServer()
	srv.LoadSnapshot(snap)
	srv.MarkDone()
	if s.hosted {
		srv.SetReadOnly()
	} else if len(artifactIDs) == 1 {
		// Only a local viewer may reopen a trace store named by an artifact.
		run, err := testui.TraceRunOf(snap.Metadata)
		if err != nil {
			return nil, fmt.Errorf("artifact %d: %w", artifactIDs[0], err)
		}
		if run != nil {
			if err := queryapp.Serve(srv); err != nil {
				return nil, fmt.Errorf("artifact %d: %w", artifactIDs[0], err)
			}
			if err := srv.ReopenTraces(*run); err != nil {
				return nil, fmt.Errorf("artifact %d: %w", artifactIDs[0], err)
			}
		}
	}
	entry := &artifactEntry{srv: srv, handler: srv.Handler()}
	globalArtifactCache.put(key, entry)
	return entry, nil
}

func loadArtifactSnapshot(opts github.Options, artifactIDs []int64) (testui.Snapshot, error) {
	if len(artifactIDs) > 1 {
		artifacts := make([]github.GavelArtifact, len(artifactIDs))
		for i, id := range artifactIDs {
			artifacts[i] = github.GavelArtifact{ArtifactID: id, StickyID: strconv.FormatInt(id, 10)}
		}
		merged, err := prwatch.MergeArtifactSnapshots(opts, artifacts)
		if err != nil {
			return testui.Snapshot{}, fmt.Errorf("artifacts %s: %w", joinArtifactIDs(artifactIDs), err)
		}
		return *merged, nil
	}
	data, err := github.DownloadArtifact(opts, artifactIDs[0])
	if err != nil {
		return testui.Snapshot{}, err
	}
	snap, err := prwatch.DecodeArtifactSnapshot(data)
	if err != nil {
		return testui.Snapshot{}, fmt.Errorf("artifact %d: %w", artifactIDs[0], err)
	}
	return snap, nil
}

// resultsPathPattern matches /results/{owner}/{repo}/{artifactId[,artifactId...]}[/rest...]
var resultsPathPattern = regexp.MustCompile(`^/results/([^/]+/[^/]+)/(\d+(?:,\d+)*)(/.*)?$`)

var snapshotExportPath = regexp.MustCompile(`^/(tests|lint|bench)(/.*)?\.(json|md)$`)

// resultsShard is one shard the results page can filter to. The PR dashboard
// lists every shard of the PR as ?shard={artifactId}:{label}; the path's
// artifact IDs are the ones currently shown.
type resultsShard struct {
	ArtifactID int64  `json:"artifactId"`
	Label      string `json:"label"`
	Selected   bool   `json:"selected"`
}

func parseArtifactIDs(list string) ([]int64, error) {
	parts := strings.Split(list, ",")
	ids := make([]int64, len(parts))
	for i, part := range parts {
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("artifact id %q: %w", part, err)
		}
		ids[i] = id
	}
	return ids, nil
}

func joinArtifactIDs(ids []int64) string {
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = strconv.FormatInt(id, 10)
	}
	return strings.Join(parts, ",")
}

func parseResultsShards(values []string, selected []int64) ([]resultsShard, error) {
	shards := make([]resultsShard, 0, len(values))
	for _, value := range values {
		idText, label, ok := strings.Cut(value, ":")
		if !ok || label == "" {
			return nil, fmt.Errorf("shard %q: want {artifactId}:{label}", value)
		}
		id, err := strconv.ParseInt(idText, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("shard %q: %w", value, err)
		}
		shards = append(shards, resultsShard{ArtifactID: id, Label: label, Selected: slices.Contains(selected, id)})
	}
	return shards, nil
}

func (s *Server) handleGavelResults(w http.ResponseWriter, r *http.Request) {
	m := resultsPathPattern.FindStringSubmatch(r.URL.Path)
	if len(m) < 3 {
		http.NotFound(w, r)
		return
	}
	repo := m[1]
	artifactIDs, err := parseArtifactIDs(m[2])
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	rest := m[3] // e.g. "/api/tests" or "/tests/..." or "" or "/"
	asset := strings.HasPrefix(rest, testui.AssetsMount+"/")
	data := strings.HasPrefix(rest, "/api/") || strings.HasPrefix(rest, testui.QueryMount+"/") || isExportPath(rest)

	key := joinArtifactIDs(artifactIDs)
	if s.hosted {
		// Even the read-only local viewer can serve host files and trace queries.
		snapshot := rest == "/api/tests" || rest == "/api/tests/stream" || rest == "/api/benchmarks" || snapshotExportPath.MatchString(rest)
		if s.workspaces == nil || (data && !snapshot) {
			http.NotFound(w, r)
			return
		}
		workspace, err := s.workspaces.GitHubWorkspace(r.Context(), s.orgID(), repo)
		if err != nil {
			writeJSONError(w, http.StatusInternalServerError, err)
			return
		}
		if workspace == "" {
			http.NotFound(w, r)
			return
		}
		key = s.orgID().String() + "/" + workspace + "/" + key
		w.Header().Set("Cache-Control", "private, no-store")
	}
	entry, err := s.getOrCreateArtifacts(artifactIDs, repo, key)
	if err != nil {
		logger.Warnf("artifacts %s: %v", m[2], err)
		http.Error(w, fmt.Sprintf("failed to load artifact: %v", err), http.StatusBadGateway)
		return
	}

	prefix := fmt.Sprintf("/results/%s/%s", repo, m[2])

	if data || asset {
		http.StripPrefix(prefix, entry.handler).ServeHTTP(w, r)
		return
	}

	// HTML page: serve testrunner UI with back button
	shards, err := parseResultsShards(r.URL.Query()["shard"], artifactIDs)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	backTo := r.URL.Query().Get("backTo")
	w.Header().Set("Content-Type", "text/html")
	fmt.Fprint(w, resultsPageHTML(resultsPage{BackTo: backTo, Prefix: prefix, ShardBase: "/results/" + repo, Shards: shards}))
}

func isExportPath(path string) bool {
	return strings.HasSuffix(path, ".json") || strings.HasSuffix(path, ".md")
}

type resultsPage struct {
	BackTo string
	Prefix string
	// ShardBase is the /results/{repo} path a shard selection's artifact IDs
	// are appended to.
	ShardBase string
	Shards    []resultsShard
}

func resultsPageHTML(page resultsPage) string {
	shards := "null"
	if len(page.Shards) > 0 {
		shards = jsonString(map[string]any{"base": page.ShardBase, "shards": page.Shards})
	}
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Gavel Results</title>
    <script>window.__gavelBackTo = %s; window.__gavelBasePath = %s; window.__gavelShards = %s;</script>
</head>
<body>
    <div id="root"></div>
    <script type="module" src="%s"></script>
</body>
</html>`, jsonString(page.BackTo), jsonString(page.Prefix), shards, html.EscapeString(page.Prefix+testui.BundlePath))
}

func jsonString(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
