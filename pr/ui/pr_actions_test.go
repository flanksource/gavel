package ui

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
)

// TestPRMergeEndpointValidation verifies the POST /api/prs/merge handler
// rejects bad input before contacting either hosted PR provider.
func TestPRMergeEndpointValidation(t *testing.T) {
	s := &Server{refreshCh: make(chan struct{}, 1)}

	tests := []struct {
		name    string
		method  string
		body    string
		wantSts int
	}{
		{"wrong method", "GET", `{}`, 405},
		{"malformed json", "POST", `{not json`, 400},
		{"missing URL", "POST", `{"method":"rebase"}`, 400},
		{"blank URL", "POST", `{"url":"  ","method":"rebase"}`, 400},
		{"invalid method", "POST", `{"url":"https://github.com/acme/service/pull/27","method":"invalid"}`, 400},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/api/prs/merge", bytes.NewBufferString(tc.body))
			rec := httptest.NewRecorder()
			s.handlePRMerge(rec, req)
			if rec.Code != tc.wantSts {
				t.Errorf("status = %d, want %d; body = %q", rec.Code, tc.wantSts, rec.Body.String())
			}
		})
	}
}

// TestHostedPRMergeUsesTheOrganizationsToken verifies a hosted merge reaches GitHub with the
// organization's App token, never the host's own GITHUB_TOKEN.
func TestHostedPRMergeUsesTheOrganizationsToken(t *testing.T) {
	useHostedTenancy(t)
	var authorizations []string
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorizations = append(authorizations, r.Header.Get("Authorization"))
		http.Error(w, "stop after the first request", http.StatusInternalServerError)
	}))
	t.Cleanup(gh.Close)
	t.Setenv("GITHUB_API_URL", gh.URL)
	t.Setenv("GITHUB_TOKEN", "host_token")

	org := uuid.New()
	ctx := tenant.WithScope(t.Context(), tenant.Scope{OrgID: org})
	s := &Server{org: org, refreshCh: make(chan struct{}, 1), ghOpts: github.Options{Context: ctx, TokenSource: func() (string, error) { return "ghs_org", nil }}}
	s.SetHostedMode(true)
	req := httptest.NewRequestWithContext(ctx, "POST", "/api/prs/merge", bytes.NewBufferString(`{"url":"https://github.com/acme/service/pull/27","method":"squash"}`))
	rec := httptest.NewRecorder()
	s.handlePRMerge(rec, req)

	if len(authorizations) == 0 {
		t.Fatalf("merge never reached GitHub; status = %d, body = %q", rec.Code, rec.Body.String())
	}
	for _, got := range authorizations {
		if got != "Bearer ghs_org" {
			t.Errorf("Authorization = %q, want the organization's token ghs_org", got)
		}
	}
}

// TestPRApproveEndpointValidation verifies the POST /api/prs/approve handler
// applies the same shared validation.
func TestPRApproveEndpointValidation(t *testing.T) {
	s := &Server{refreshCh: make(chan struct{}, 1)}

	tests := []struct {
		name    string
		method  string
		body    string
		wantSts int
	}{
		{"wrong method", "GET", `{}`, 405},
		{"malformed json", "POST", `{nope`, 400},
		{"missing number", "POST", `{"repo":"owner/name"}`, 400},
		{"missing repo", "POST", `{"number":42}`, 400},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/api/prs/approve", bytes.NewBufferString(tc.body))
			rec := httptest.NewRecorder()
			s.handlePRApprove(rec, req)
			if rec.Code != tc.wantSts {
				t.Errorf("status = %d, want %d; body = %q", rec.Code, tc.wantSts, rec.Body.String())
			}
		})
	}
}

// TestPRDraftEndpoint verifies POST /api/prs/draft sends the requested direction to GitHub, and
// that a refused or invalid request answers 4xx without requesting a refresh.
func TestPRDraftEndpoint(t *testing.T) {
	const ok = `{"data":{}}`
	tests := []struct {
		name, method, body, response string
		wantSts                      int
		wantMutation, wantBody       string
	}{
		{name: "to draft", method: "POST", body: `{"repo":"acme/widget","number":7,"draft":true}`, response: ok, wantSts: 200, wantMutation: "convertPullRequestToDraft"},
		{name: "to ready", method: "POST", body: `{"repo":"acme/widget","number":7,"draft":false}`, response: ok, wantSts: 200, wantMutation: "markPullRequestReadyForReview"},
		{name: "refused by GitHub", method: "POST", body: `{"repo":"acme/widget","number":7,"draft":true}`,
			response: `{"errors":[{"message":"Draft pull requests are not supported"}]}`, wantSts: 422,
			wantMutation: "convertPullRequestToDraft", wantBody: "Draft pull requests are not supported"},
		{name: "wrong method", method: "GET", body: `{}`, wantSts: 405},
		{name: "missing repo", method: "POST", body: `{"number":7,"draft":true}`, wantSts: 400},
		{name: "missing draft", method: "POST", body: `{"repo":"acme/widget","number":7}`, wantSts: 400, wantBody: "draft is required"},
		{name: "connection pull request", method: "POST", body: `{"repo":"acme/Platform/rules","number":9,"draft":true}`, wantSts: 422, wantBody: "azure"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var mutation string
			gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				request, _ := io.ReadAll(r.Body)
				if !strings.Contains(string(request), "mutation(") {
					_, _ = w.Write([]byte(`{"data":{"repository":{"pullRequest":{"id":"PR_node_7","number":7,"state":"OPEN"}}}}`))
					return
				}
				mutation = string(request)
				_, _ = w.Write([]byte(tc.response))
			}))
			t.Cleanup(gh.Close)
			t.Setenv("GITHUB_API_URL", gh.URL)

			s := &Server{refreshCh: make(chan struct{}, 1), ghOpts: github.Options{Token: "tok"},
				prs: github.PRSearchResults{{Provider: "azure", Repo: "acme/Platform/rules", Number: 9}}}
			rec := httptest.NewRecorder()
			s.handlePRDraft(rec, httptest.NewRequest(tc.method, "/api/prs/draft", strings.NewReader(tc.body)))

			if rec.Code != tc.wantSts || !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Fatalf("status = %d, body = %q; want %d containing %q", rec.Code, rec.Body.String(), tc.wantSts, tc.wantBody)
			}
			if (tc.wantMutation == "") != (mutation == "") || !strings.Contains(mutation, tc.wantMutation) {
				t.Errorf("mutation = %q, want %q", mutation, tc.wantMutation)
			}
			if refreshed := len(s.refreshCh) == 1; refreshed != (tc.wantSts == http.StatusOK) {
				t.Errorf("refresh requested = %v with status %d", refreshed, rec.Code)
			}
		})
	}
}

// TestPRDisableAutoMergeEndpoint verifies POST /api/prs/disable-auto-merge turns auto-merge off on
// GitHub, and that a refused or invalid request answers 4xx without requesting a refresh.
func TestPRDisableAutoMergeEndpoint(t *testing.T) {
	tests := []struct {
		name, method, body, response string
		wantSts                      int
		wantMutation                 bool
		wantBody                     string
	}{
		{name: "disabled", method: "POST", body: `{"repo":"acme/widget","number":7}`, response: `{"data":{}}`, wantSts: 200, wantMutation: true},
		{name: "refused by GitHub", method: "POST", body: `{"repo":"acme/widget","number":7}`,
			response: `{"errors":[{"message":"Can't disable auto-merge for this pull request"}]}`, wantSts: 422,
			wantMutation: true, wantBody: "disable auto-merge"},
		{name: "wrong method", method: "GET", body: `{}`, wantSts: 405},
		{name: "missing repo", method: "POST", body: `{"number":7}`, wantSts: 400},
		{name: "connection pull request", method: "POST", body: `{"repo":"acme/Platform/rules","number":9}`, wantSts: 422, wantBody: "azure"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var mutation string
			gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				request, _ := io.ReadAll(r.Body)
				if !strings.Contains(string(request), "mutation(") {
					_, _ = w.Write([]byte(`{"data":{"repository":{"pullRequest":{"id":"PR_node_7","number":7,"state":"OPEN"}}}}`))
					return
				}
				mutation = string(request)
				_, _ = w.Write([]byte(tc.response))
			}))
			t.Cleanup(gh.Close)
			t.Setenv("GITHUB_API_URL", gh.URL)

			s := &Server{refreshCh: make(chan struct{}, 1), ghOpts: github.Options{Token: "tok"},
				prs: github.PRSearchResults{{Provider: "azure", Repo: "acme/Platform/rules", Number: 9}}}
			rec := httptest.NewRecorder()
			s.handlePRDisableAutoMerge(rec, httptest.NewRequest(tc.method, "/api/prs/disable-auto-merge", strings.NewReader(tc.body)))

			if rec.Code != tc.wantSts || !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Fatalf("status = %d, body = %q; want %d containing %q", rec.Code, rec.Body.String(), tc.wantSts, tc.wantBody)
			}
			if sent := strings.Contains(mutation, "disablePullRequestAutoMerge") && strings.Contains(mutation, "PR_node_7"); sent != tc.wantMutation {
				t.Errorf("mutation = %q, want sent = %v", mutation, tc.wantMutation)
			}
			if refreshed := len(s.refreshCh) == 1; refreshed != (tc.wantSts == http.StatusOK) {
				t.Errorf("refresh requested = %v with status %d", refreshed, rec.Code)
			}
		})
	}
}

// TestHostedPRActionsStayWithinTheOrganizationsRepositories verifies a hosted action reaches GitHub
// with the token of the source that grants the repository, though the organization has no GitHub App,
// and that a repository no source grants is refused before any request.
func TestHostedPRActionsStayWithinTheOrganizationsRepositories(t *testing.T) {
	useHostedTenancy(t)
	actions := []struct {
		name, body string
		handler    func(*Server) http.HandlerFunc
	}{
		{"approve", `{"repo":%q,"number":7}`, func(s *Server) http.HandlerFunc { return s.handlePRApprove }},
		{"to draft", `{"repo":%q,"number":7,"draft":true}`, func(s *Server) http.HandlerFunc { return s.handlePRDraft }},
		{"to ready", `{"repo":%q,"number":7,"draft":false}`, func(s *Server) http.HandlerFunc { return s.handlePRDraft }},
		{"disable auto-merge", `{"repo":%q,"number":7}`, func(s *Server) http.HandlerFunc { return s.handlePRDisableAutoMerge }},
		{"update branch", `{"repo":%q,"number":7}`, func(s *Server) http.HandlerFunc { return s.handlePRUpdateBranch }},
	}
	for _, action := range actions {
		for repo, wantSts := range map[string]int{"acme/granted": http.StatusOK, "acme/excluded": http.StatusNotFound} {
			t.Run(action.name+" "+repo, func(t *testing.T) {
				var authorizations []string
				gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					authorizations = append(authorizations, r.Header.Get("Authorization"))
					_, _ = w.Write([]byte(`{"data":{"repository":{"pullRequest":{"id":"PR_node_7","number":7,"state":"OPEN"}}}}`))
				}))
				t.Cleanup(gh.Close)
				t.Setenv("GITHUB_API_URL", gh.URL)
				t.Setenv("GITHUB_TOKEN", "host_token")

				org := uuid.New()
				ctx := tenant.WithScope(t.Context(), tenant.Scope{OrgID: org})
				s := &Server{org: org, refreshCh: make(chan struct{}, 1), ghOpts: github.Options{
					TokenSource: func() (string, error) { return "", errors.New("GitHub is not connected") },
				}}
				s.SetHostedMode(true)
				syncer := NewDetailSyncer(s, nil, s.ghOpts)
				syncer.SetSources(func(context.Context) ([]PRDetailSource, error) {
					return []PRDetailSource{{Repos: []string{"acme/granted"}, Options: github.Options{
						TokenSource: func() (string, error) { return "connection_token", nil },
					}}}, nil
				})
				s.SetDetailSyncer(syncer)

				rec := httptest.NewRecorder()
				action.handler(s)(rec, httptest.NewRequestWithContext(ctx, "POST", "/api/prs/action", strings.NewReader(fmt.Sprintf(action.body, repo))))

				if rec.Code != wantSts {
					t.Fatalf("status = %d, want %d; body = %q", rec.Code, wantSts, rec.Body.String())
				}
				if reached := len(authorizations) > 0; reached != (wantSts == http.StatusOK) {
					t.Errorf("reached GitHub = %v with status %d", reached, rec.Code)
				}
				for _, got := range authorizations {
					if got != "Bearer connection_token" {
						t.Errorf("Authorization = %q, want the connection's token", got)
					}
				}
			})
		}
	}
}

// TestAfterPRActionTriggersRefresh verifies a completed action requests an
// immediate poll refresh so the merged/approved state shows up promptly.
func TestAfterPRActionTriggersRefresh(t *testing.T) {
	s := &Server{refreshCh: make(chan struct{}, 1), detailCache: NewDetailCache()}
	s.afterPRAction(t.Context(), "owner/name", 42)
	select {
	case <-s.refreshCh:
	default:
		t.Error("afterPRAction did not request a refresh")
	}
}

// TestPRUpdateBranchConflictSaysWhyAIRebaseCannotRun verifies a rebase GitHub
// refuses over conflicts answers 409 with the conflict flagged, and — with no
// project holding a local checkout of the repo — the reason the AI rebase is
// unavailable instead of its variables.
func TestPRUpdateBranchConflictSaysWhyAIRebaseCannotRun(t *testing.T) {
	gh := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		request, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(request), "updatePullRequestBranch") {
			_, _ = w.Write([]byte(`{"data":{"repository":{"pullRequest":{"id":"PR_node_7","number":7,"state":"OPEN"}}}}`))
			return
		}
		_, _ = w.Write([]byte(`{"errors":[{"message":"Cannot update PR branch due to conflicts"}]}`))
	}))
	t.Cleanup(gh.Close)
	t.Setenv("GITHUB_API_URL", gh.URL)
	useProjectsFileT(t, filepath.Join(t.TempDir(), "projects.json"))

	s := &Server{refreshCh: make(chan struct{}, 1), ghOpts: github.Options{Token: "tok"}}
	req := httptest.NewRequest("POST", "/api/prs/update-branch", bytes.NewBufferString(`{"repo":"acme/widget","number":7,"headSha":"abc"}`))
	rec := httptest.NewRecorder()
	s.handlePRUpdateBranch(rec, req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409; body = %q", rec.Code, rec.Body.String())
	}
	var body prUpdateConflict
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	want := prUpdateConflict{
		Error:         "update branch (rebase): the branch does not rebase cleanly onto its base: GraphQL errors: Cannot update PR branch due to conflicts",
		Conflict:      true,
		RebaseBlocked: "no project has a local checkout of acme/widget; add one to rebase it with AI",
	}
	if body != want {
		t.Errorf("body = %+v, want %+v", body, want)
	}
	select {
	case <-s.refreshCh:
		t.Error("a refused update must not request a refresh")
	default:
	}
}
