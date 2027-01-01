package serve

import (
	"crypto/subtle"
	"fmt"
	"net/http"
	"net/http/cgi"
	"os"
	"os/exec"
	"strings"
	"unicode"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/remote"
)

// The smart-HTTP endpoints a push uses: the ref advertisement and the pack upload.
const (
	receivePackService = "git-receive-pack"
	infoRefsSuffix     = "/info/refs"
)

// HTTPUserHeader names the pusher, set by the authenticating proxy in front of
// the HTTP transport. It is logged and passed to hooks as GAVEL_PUSH_USER.
const HTTPUserHeader = "X-Gavel-User"

// HTTPEnvironmentHeader names the environment the proxy authorized the push
// for. Hooks get it as PushEnvironmentEnv, and templates as {{.Environment}}.
const HTTPEnvironmentHeader = "X-Gavel-Environment"

// PushEnvironmentEnv is the hook variable HTTPEnvironmentHeader sets.
const PushEnvironmentEnv = "GAVEL_PUSH_ENVIRONMENT"

// httpHandler serves pushes over git's smart-HTTP protocol through `git
// http-backend`, with the same repositories and hooks as SSH pushes. It is
// push-only, and every request must carry the bearer token: the transport is
// meant to sit behind a proxy that authenticates the pusher.
func (s *Server) httpHandler() (http.Handler, error) {
	gitPath, err := exec.LookPath("git")
	if err != nil {
		return nil, fmt.Errorf("git http-backend: %w", err)
	}
	s.httpRuns, err = newHTTPRunServer(s.opts.RepoDir, s.opts.HTTPPublicURL)
	if err != nil {
		return nil, err
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, remote.HTTPRunPrefix) {
			s.httpRuns.ServeHTTP(w, r)
			return
		}
		if !bearerMatches(r.Header.Get("Authorization"), s.opts.HTTPToken) {
			w.Header().Set("WWW-Authenticate", `Bearer realm="gavel"`)
			http.Error(w, "missing or wrong bearer token", http.StatusUnauthorized)
			return
		}
		repo, suffix, err := receivePackRequest(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		origin, err := s.httpRuns.publicOrigin(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		repoPath, err := cleanRepoPath(repo)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		user, environment := r.Header.Get(HTTPUserHeader), r.Header.Get(HTTPEnvironmentHeader)
		if strings.IndexFunc(user+environment, unicode.IsControl) >= 0 {
			http.Error(w, HTTPUserHeader+" and "+HTTPEnvironmentHeader+" may not contain control characters", http.StatusBadRequest)
			return
		}
		logger.Infof("http %s %s for %s from %s (user %q, environment %q)", r.Method, suffix, repoPath, r.RemoteAddr, user, environment)
		bareRepo, err := prepareReceiveRepo(repoPath, s.opts.RepoDir, s.hookOptions())
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		lease, err := leaseOffloadRepo(r.Context(), bareRepo, true, s.opts.RepoCacheMaxBytes)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer releaseOffloadRepo(lease)
		backend := &cgi.Handler{
			Path: gitPath,
			Args: []string{"http-backend"},
			Env: append(withoutGitEnv(os.Environ()),
				"GIT_PROJECT_ROOT="+s.opts.RepoDir,
				RepoDirEnv+"="+s.opts.RepoDir,
				"GIT_HTTP_EXPORT_ALL=1",
				"GIT_CONFIG_COUNT=3",
				"GIT_CONFIG_KEY_0=http.receivepack", "GIT_CONFIG_VALUE_0=true",
				"GIT_CONFIG_KEY_1=http.uploadpack", "GIT_CONFIG_VALUE_1=false",
				"GIT_CONFIG_KEY_2=receive.advertisePushOptions", "GIT_CONFIG_VALUE_2=true",
				"REMOTE_USER="+user, "GAVEL_PUSH_USER="+user, PushEnvironmentEnv+"="+environment,
			),
			Stderr: logWriter{},
		}
		if r.Method == http.MethodPost && origin != "" {
			backend.Env = append(backend.Env, httpPushRunDirEnv+"="+s.httpRuns.root, httpPushRunURLEnv+"="+origin)
		}
		r = r.Clone(r.Context())
		r.URL.Path = "/" + repoPath + ".git" + suffix
		// git sends a pack larger than its http.postBuffer chunked, and
		// net/http/cgi answers 400 to a chunked request. Without the marker
		// it streams the body of unknown length to stdin and leaves
		// CONTENT_LENGTH unset, and git http-backend reads to EOF.
		r.TransferEncoding = nil
		backend.ServeHTTP(flushingWriter{w}, r)
	}), nil
}

// receivePackRequest splits a smart-HTTP push request into its repository and
// endpoint. Fetches, and the dumb protocol, are refused.
func receivePackRequest(r *http.Request) (repo, suffix string, err error) {
	path := r.URL.Path
	switch {
	case r.Method == http.MethodGet && strings.HasSuffix(path, infoRefsSuffix):
		if service := r.URL.Query().Get("service"); service != receivePackService {
			return "", "", fmt.Errorf("only pushes are served: service %q is not %s", service, receivePackService)
		}
		suffix = infoRefsSuffix
	case r.Method == http.MethodPost && strings.HasSuffix(path, "/"+receivePackService):
		suffix = "/" + receivePackService
	default:
		return "", "", fmt.Errorf("only pushes are served: %s %s is not a git-receive-pack request", r.Method, path)
	}
	return strings.TrimSuffix(strings.TrimSuffix(path, suffix), ".git"), suffix, nil
}

func bearerMatches(header, token string) bool {
	got, ok := strings.CutPrefix(header, "Bearer ")
	return ok && token != "" && subtle.ConstantTimeCompare([]byte(got), []byte(token)) == 1
}

// flushingWriter flushes every write, so the hooks' progress reaches the
// pusher while the push runs instead of when it ends.
type flushingWriter struct{ http.ResponseWriter }

func (f flushingWriter) Write(p []byte) (int, error) {
	n, err := f.ResponseWriter.Write(p)
	if flusher, ok := f.ResponseWriter.(http.Flusher); ok {
		flusher.Flush()
	}
	return n, err
}

// logWriter sends git http-backend's stderr to the server log.
type logWriter struct{}

func (logWriter) Write(p []byte) (int, error) {
	logger.Infof("git http-backend: %s", strings.TrimSpace(string(p)))
	return len(p), nil
}
