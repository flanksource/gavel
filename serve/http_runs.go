package serve

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/flanksource/commons-db/blob"
	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/snapshots"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/testrunner/ui/queryapp"
)

const (
	httpPushRunDirEnv = "GAVEL_HTTP_PUSH_RUN_DIR"
	httpPushRunURLEnv = "GAVEL_HTTP_PUSH_PUBLIC_URL"
	httpRunManifest   = "run.json"
)

var httpRunID = regexp.MustCompile(`^[a-f0-9]{24}$`)

type httpRunServer struct {
	root, publicURL string
	replays         *testui.MultiServer
	mu              sync.Mutex
}

type httpRunManifestData struct {
	TokenHash  [32]byte `json:"tokenHash"`
	Port       int      `json:"port,omitempty"`
	ChildToken string   `json:"childToken,omitempty"`
	SavedRun   string   `json:"savedRun,omitempty"`
}

func newHTTPRunServer(repoDir, publicURL string) (*httpRunServer, error) {
	if publicURL != "" {
		u, err := url.Parse(publicURL)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "" && u.Path != "/" {
			return nil, errors.New("--public-url must be a public HTTPS origin")
		}
	}
	root, err := filepath.Abs(filepath.Join(repoDir, ".gavel-http-runs"))
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, err
	}
	return &httpRunServer{root: root, publicURL: strings.TrimSuffix(publicURL, "/"), replays: testui.NewMultiServer()}, nil
}

func (s *httpRunServer) publicOrigin(r *http.Request) (string, error) {
	if s.publicURL != "" {
		return s.publicURL, nil
	}
	if r.TLS == nil && !strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") {
		return "", nil
	}
	origin := "https://" + r.Host
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" || u.Host != r.Host {
		return "", errors.New("invalid Host for HTTPS push run URL")
	}
	return origin, nil
}

func writeHTTPRun(dir string, manifest httpRunManifestData) error {
	data, err := json.Marshal(manifest)
	if err != nil {
		return err
	}
	return blob.Local(dir).Write(context.Background(), httpRunManifest, bytes.NewReader(data))
}

func (s *httpRunServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id, rest, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, remote.HTTPRunPrefix), "/")
	if !httpRunID.MatchString(id) {
		http.NotFound(w, r)
		return
	}
	dir := filepath.Join(s.root, id)
	data, err := os.ReadFile(filepath.Join(dir, httpRunManifest))
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	var manifest httpRunManifestData
	if err != nil || json.Unmarshal(data, &manifest) != nil {
		http.Error(w, "read run registration", http.StatusInternalServerError)
		return
	}
	prefix := remote.HTTPRunPrefix + id
	if !authorizeHTTPRun(w, r, prefix, manifest.TokenHash) {
		return
	}
	if !testui.RunReadRequest(r.Method, "/"+rest) {
		http.NotFound(w, r)
		return
	}
	http.StripPrefix(prefix, s.handler(id, dir, manifest)).ServeHTTP(w, r)
}

func authorizeHTTPRun(w http.ResponseWriter, r *http.Request, prefix string, want [32]byte) bool {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if token := r.URL.Query().Get("token"); token != "" && (r.URL.Path == prefix || r.URL.Path == prefix+"/") {
		if httpRunTokenMatches(token, want) {
			http.SetCookie(w, &http.Cookie{Name: testui.TokenCookie, Value: token, Path: prefix + "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode})
			http.Redirect(w, r, prefix+"/", http.StatusSeeOther)
			return false
		}
	} else if scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " "); strings.EqualFold(scheme, "Bearer") && httpRunTokenMatches(token, want) {
		return true
	} else if cookie, err := r.Cookie(testui.TokenCookie); err == nil && httpRunTokenMatches(cookie.Value, want) {
		return true
	}
	w.Header().Set("WWW-Authenticate", `Bearer realm="gavel-run"`)
	http.Error(w, "this run requires its own token", http.StatusUnauthorized)
	return false
}

func httpRunTokenMatches(token string, want [32]byte) bool {
	got := sha256.Sum256([]byte(token))
	return token != "" && subtle.ConstantTimeCompare(got[:], want[:]) == 1
}

func (s *httpRunServer) handler(id, dir string, manifest httpRunManifestData) http.Handler {
	if manifest.SavedRun == "" {
		return &httputil.ReverseProxy{
			Rewrite: func(req *httputil.ProxyRequest) {
				req.SetURL(&url.URL{Scheme: "http", Host: "127.0.0.1:" + strconv.Itoa(manifest.Port)})
				req.Out.Header.Set("Authorization", "Bearer "+manifest.ChildToken)
				req.Out.Header.Del("Cookie")
				q := req.Out.URL.Query()
				q.Del("token")
				req.Out.URL.RawQuery = q.Encode()
			},
			FlushInterval: -1,
		}
	}
	srv, err := s.replay(id, dir, manifest.SavedRun)
	if err != nil {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "open stored run: "+err.Error(), http.StatusInternalServerError)
		})
	}
	return srv.Handler()
}

func (s *httpRunServer) replay(id, dir, saved string) (*testui.Server, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if srv, ok := s.replays.Get(id); ok {
		return srv, nil
	}
	snap, err := snapshots.LoadRun(dir, saved)
	if err != nil {
		return nil, err
	}
	srv := testui.NewServer()
	srv.SetBasePath(remote.HTTPRunPrefix + id)
	srv.SetReadOnly()
	srv.LoadSnapshot(*snap)
	trace, err := testui.TraceRunOf(snap.Metadata)
	if err != nil {
		return nil, err
	}
	if trace != nil {
		if trace.WorkDir != dir {
			return nil, fmt.Errorf("trace storage is outside the push run")
		}
		if err := queryapp.Serve(srv); err != nil {
			return nil, err
		}
		if err := srv.ReopenTraces(*trace); err != nil {
			return nil, err
		}
	}
	s.replays.Put(id, srv)
	return srv, nil
}
