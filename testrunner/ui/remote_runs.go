package testui

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/gavel/ai/aiuse"
	"github.com/flanksource/gavel/builder/client"
	"github.com/flanksource/gavel/sdk/status"
	"github.com/flanksource/gavel/testrunner/parsers"
	"github.com/flanksource/gavel/traces"
)

// aiUsePause is how often the page is told at most what the run's models used.
const aiUsePause = time.Second

type RemoteRunRef struct {
	ID         string              `json:"id"`
	Runner     string              `json:"runner"`
	Kind       string              `json:"kind"`
	URL        string              `json:"url"`
	ProcessRun string              `json:"process_run,omitempty"`
	Process    *traces.ProcessRefs `json:"process,omitempty"`
}

type ProcessSource struct {
	Run     string              `json:"run"`
	Label   string              `json:"label"`
	Process *traces.ProcessRefs `json:"process,omitempty"`
}

type remoteRunView struct {
	ref         RemoteRunRef
	tasks       []parsers.Test
	handler     http.Handler
	unavailable string
}

var remoteRunID = regexp.MustCompile(`^[a-f0-9]{24}$`)
var remoteTraceID = regexp.MustCompile(`^[a-zA-Z0-9-]+$`)

func (ref RemoteRunRef) label() string { return ref.Runner + " · " + ref.Kind }

func (ref RemoteRunRef) mountID() string { return "remote-" + ref.ID }

func remoteRunURL(ref RemoteRunRef) (*url.URL, error) {
	u, err := url.Parse(ref.URL)
	if err != nil || !remoteRunID.MatchString(ref.ID) || u.Scheme != "https" || u.Host == "" || u.User != nil ||
		u.Path != "/_gavel/runs/"+ref.ID || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("invalid remote run reference")
	}
	return u, nil
}

// SetRemoteRun adds the builder's task and process source to the local view.
// Trace rows stay in the builder's existing store.
func (s *Server) SetRemoteRun(ref RemoteRunRef, token string, tasks []parsers.Test) {
	view := makeRemoteView(ref, token, tasks)
	s.mu.Lock()
	if s.remoteRuns == nil {
		s.remoteRuns = map[string]remoteRunView{}
	}
	s.remoteRuns[ref.ID] = view
	s.mu.Unlock()
	s.notify()
}

func makeRemoteView(ref RemoteRunRef, token string, tasks []parsers.Test) remoteRunView {
	view := remoteRunView{ref: ref, tasks: tasks}
	switch {
	case token == "":
		view.unavailable = "The builder's run credential is unavailable on this machine."
	case ref.Process == nil || !remoteTraceID.MatchString(ref.ProcessRun):
		view.unavailable = "The builder has no process capture for this run."
	default:
		u, err := remoteRunURL(ref)
		if err != nil {
			view.unavailable = err.Error()
		} else {
			u.Path += QueryMount + "/" + ref.ProcessRun
			view.handler = remoteTraceProxy(u, token)
		}
	}
	return view
}

func remoteTraceProxy(upstream *url.URL, token string) http.Handler {
	proxy := &httputil.ReverseProxy{Rewrite: func(req *httputil.ProxyRequest) {
		req.SetURL(upstream)
		req.Out.Header.Set("Authorization", "Bearer "+token)
		req.Out.Header.Del("Cookie")
	}, ErrorHandler: func(w http.ResponseWriter, _ *http.Request, _ error) {
		http.Error(w, "The builder's process capture is unavailable.", http.StatusBadGateway)
	}}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || (!strings.HasPrefix(r.URL.Path, "/api/v1/traces/") && !strings.HasPrefix(r.URL.Path, "/api/v1/profile/")) {
			http.NotFound(w, r)
			return
		}
		proxy.ServeHTTP(w, r)
	})
}

func (s *Server) remoteTasksLocked() []parsers.Test {
	var tasks []parsers.Test
	for _, id := range sortedRemoteRuns(s.remoteRuns) {
		view := s.remoteRuns[id]
		if len(view.tasks) != 0 {
			tasks = append(tasks, parsers.Test{Name: view.ref.label(), Framework: "task", TaskID: id, Children: view.tasks,
				Context: map[string]any{"kind": view.ref.Kind, "status": "running"}})
		}
	}
	return tasks
}

func sortedRemoteRuns(runs map[string]remoteRunView) []string {
	ids := make([]string, 0, len(runs))
	for id := range runs {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b string) int {
		if cmp := strings.Compare(runs[a].ref.label(), runs[b].ref.label()); cmp != 0 {
			return cmp
		}
		return strings.Compare(a, b)
	})
	return ids
}

// SetRemoteWork replaces what the page shows of the work the run's runners do.
func (s *Server) SetRemoteWork(work []RemoteWork) {
	defer s.notify()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.remoteWork = slices.Clone(work)
}

// SetRemoteTraces replaces where the runners' dashboards show the work, by its ID. The
// addresses are secret: only this server's own page gets them, never a Snapshot, which
// is saved and shared.
func (s *Server) SetRemoteTraces(traces map[string]string) {
	defer s.notify()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.remoteTraces = maps.Clone(traces)
}

// CountAIUse has the page show what the run's calls to models use, up to the next BeginRun.
func (s *Server) CountAIUse(meter *aiuse.Meter) {
	s.stopAIUse()
	stop := meter.Follow(aiUsePause, func([]client.AIUsage) { s.notify() })
	s.mu.Lock()
	s.aiUse, s.stopFollowing = meter, stop
	s.mu.Unlock()
	s.notify()
}

func (s *Server) stopAIUse() {
	s.mu.Lock()
	stop := s.stopFollowing
	s.aiUse, s.stopFollowing = nil, nil
	s.mu.Unlock()
	if stop != nil {
		stop()
	}
}

// SetRoutes replaces the shards remote.router placed so far.
func (s *Server) SetRoutes(routes []status.Route) {
	defer s.notify()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureMetadataLocked().Routes = slices.Clone(routes)
}

// SetBuilderJobs replaces the jobs the run started on builders so far.
func (s *Server) SetBuilderJobs(jobs []BuilderJob) {
	defer s.notify()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureMetadataLocked().BuilderJobs = slices.Clone(jobs)
}

type remoteRunCredential struct {
	URL   string `json:"url"`
	Token string `json:"token"`
}

func remoteCredentialPath(ref RemoteRunRef) (string, error) {
	if _, err := remoteRunURL(ref); err != nil {
		return "", err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "gavel", "remote-runs", ref.ID+".json"), nil
}

func SaveRemoteRunCredential(ref RemoteRunRef, token string) error {
	if token == "" {
		return errors.New("remote run credential is empty")
	}
	path, err := remoteCredentialPath(ref)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if err := errors.Join(json.NewEncoder(file).Encode(remoteRunCredential{URL: ref.URL, Token: token}), file.Close()); err != nil {
		return errors.Join(fmt.Errorf("save remote run credential: %w", err), os.Remove(path))
	}
	return nil
}

func restoreRemoteRuns(meta *SnapshotMetadata) map[string]remoteRunView {
	if meta == nil || len(meta.RemoteRuns) == 0 {
		return nil
	}
	views := make(map[string]remoteRunView, len(meta.RemoteRuns))
	for _, ref := range meta.RemoteRuns {
		path, err := remoteCredentialPath(ref)
		var cred remoteRunCredential
		if err == nil {
			data, readErr := os.ReadFile(path)
			if readErr != nil || json.Unmarshal(data, &cred) != nil || cred.URL != ref.URL {
				cred = remoteRunCredential{}
			}
		}
		views[ref.ID] = makeRemoteView(ref, cred.Token, nil)
	}
	return views
}
