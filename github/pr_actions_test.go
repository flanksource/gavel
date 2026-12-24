package github

import (
	"encoding/json"
	"errors"
	"io"
	nethttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMergePullRequest_SendsMutation(t *testing.T) {
	var gotVars map[string]any
	var gotQuery string
	srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		require.Equal(t, "/graphql", r.URL.Path)
		body, _ := io.ReadAll(r.Body)
		var payload struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		require.NoError(t, json.Unmarshal(body, &payload))
		gotVars = payload.Variables
		gotQuery = payload.Query
		_, _ = w.Write([]byte(`{"data":{"mergePullRequest":{"pullRequest":{"number":7,"state":"MERGED"}}}}`))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("GITHUB_API_URL", srv.URL)

	err := MergePullRequest(Options{Token: "tok"}, MergeOptions{NodeID: "PR_node_1", Method: "squash"})
	require.NoError(t, err)
	assert.Contains(t, gotQuery, "mergePullRequest")
	assert.Equal(t, "PR_node_1", gotVars["prId"])
	assert.Equal(t, "SQUASH", gotVars["method"])
}

func TestMergePullRequest_SurfacesGraphQLError(t *testing.T) {
	srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		_, _ = w.Write([]byte(`{"errors":[{"message":"Pull request is not mergeable"}]}`))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("GITHUB_API_URL", srv.URL)

	err := MergePullRequest(Options{Token: "tok"}, MergeOptions{NodeID: "PR_node_1", Method: "rebase"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Pull request is not mergeable")
}

func TestMergePullRequest_SendsCommitMessage(t *testing.T) {
	var gotVars map[string]any
	srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		var payload struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
		assert.Contains(t, payload.Query, "commitHeadline: $headline")
		gotVars = payload.Variables
		_, _ = w.Write([]byte(`{"data":{"mergePullRequest":{"pullRequest":{"number":7,"state":"MERGED"}}}}`))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("GITHUB_API_URL", srv.URL)

	headline, body := "feat: widgets (#7)", "* add widget\n* test widget"
	err := MergePullRequest(Options{Token: "tok"}, MergeOptions{NodeID: "PR_node_1", Method: "squash", CommitHeadline: headline, CommitBody: body})
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"prId": "PR_node_1", "method": "SQUASH", "headline": headline, "body": body}, gotVars)
}

func TestMergePullRequest_RebaseRefusalIsTyped(t *testing.T) {
	cases := []struct {
		name, method, message string
		rebaseRefused         bool
	}{
		{name: "rebase refused", method: "rebase", message: "This branch can't be rebased", rebaseRefused: true},
		{name: "other rebase refusal", method: "rebase", message: "Pull request is not mergeable"},
		{name: "squash refusal", method: "squash", message: "This branch can't be rebased"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
				_, _ = w.Write([]byte(`{"errors":[{"message":"` + tc.message + `"}]}`))
			}))
			t.Cleanup(srv.Close)
			t.Setenv("GITHUB_API_URL", srv.URL)

			err := MergePullRequest(Options{Token: "tok"}, MergeOptions{NodeID: "PR_node_1", Method: tc.method})
			require.Error(t, err)
			var rejected *GraphQLError
			assert.True(t, errors.As(err, &rejected), "GitHub's refusal should be a *GraphQLError")
			assert.Equal(t, tc.rebaseRefused, errors.Is(err, ErrRebaseNotAllowed))
		})
	}
}

func TestMergePullRequest_EmptyNodeIDFailsBeforeRequest(t *testing.T) {
	srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		t.Errorf("HTTP call should not happen for an empty node ID")
	}))
	t.Cleanup(srv.Close)
	t.Setenv("GITHUB_API_URL", srv.URL)

	err := MergePullRequest(Options{Token: "tok"}, MergeOptions{NodeID: "  ", Method: "rebase"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "node ID is required")
}

func TestMergePullRequest_InvalidMergeType(t *testing.T) {
	err := MergePullRequest(Options{Token: "tok"}, MergeOptions{NodeID: "PR_node_1", Method: "fast-forward"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid merge type")
}

func TestApprovePullRequest_SendsMutation(t *testing.T) {
	var gotVars map[string]any
	var gotQuery string
	srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		require.Equal(t, "/graphql", r.URL.Path)
		body, _ := io.ReadAll(r.Body)
		var payload struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		require.NoError(t, json.Unmarshal(body, &payload))
		gotVars = payload.Variables
		gotQuery = payload.Query
		_, _ = w.Write([]byte(`{"data":{"addPullRequestReview":{"pullRequestReview":{"state":"APPROVED"}}}}`))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("GITHUB_API_URL", srv.URL)

	err := ApprovePullRequest(Options{Token: "tok"}, "PR_node_1", "LGTM")
	require.NoError(t, err)
	assert.Contains(t, gotQuery, "addPullRequestReview")
	assert.Equal(t, "PR_node_1", gotVars["prId"])
	assert.Equal(t, "LGTM", gotVars["body"])
}

func TestApprovePullRequest_SurfacesGraphQLError(t *testing.T) {
	srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		_, _ = w.Write([]byte(`{"errors":[{"message":"Can not approve your own pull request"}]}`))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("GITHUB_API_URL", srv.URL)

	err := ApprovePullRequest(Options{Token: "tok"}, "PR_node_1", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Can not approve your own pull request")
}

func TestApprovePullRequest_EmptyNodeIDFailsBeforeRequest(t *testing.T) {
	srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		t.Errorf("HTTP call should not happen for an empty node ID")
	}))
	t.Cleanup(srv.Close)
	t.Setenv("GITHUB_API_URL", srv.URL)

	err := ApprovePullRequest(Options{Token: "tok"}, "", "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "node ID is required")
}

func TestClosePullRequest_SendsMutation(t *testing.T) {
	var gotVars map[string]any
	var gotQuery string
	srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		require.Equal(t, "/graphql", r.URL.Path)
		body, _ := io.ReadAll(r.Body)
		var payload struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		require.NoError(t, json.Unmarshal(body, &payload))
		gotVars = payload.Variables
		gotQuery = payload.Query
		_, _ = w.Write([]byte(`{"data":{"closePullRequest":{"pullRequest":{"number":7,"state":"CLOSED"}}}}`))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("GITHUB_API_URL", srv.URL)

	err := ClosePullRequest(Options{Token: "tok"}, "PR_node_1")
	require.NoError(t, err)
	assert.Contains(t, gotQuery, "closePullRequest")
	assert.Equal(t, "PR_node_1", gotVars["prId"])
}

func TestClosePullRequest_SurfacesGraphQLError(t *testing.T) {
	srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		_, _ = w.Write([]byte(`{"errors":[{"message":"Pull request is closed"}]}`))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("GITHUB_API_URL", srv.URL)

	err := ClosePullRequest(Options{Token: "tok"}, "PR_node_1")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Pull request is closed")
}

func TestClosePullRequest_EmptyNodeIDFailsBeforeRequest(t *testing.T) {
	srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		t.Errorf("HTTP call should not happen for an empty node ID")
	}))
	t.Cleanup(srv.Close)
	t.Setenv("GITHUB_API_URL", srv.URL)

	err := ClosePullRequest(Options{Token: "tok"}, "  ")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "node ID is required")
}

func TestSetPullRequestDraft(t *testing.T) {
	cases := []struct {
		name, nodeID, response, wantMutation, wantErr string
		draft                                         bool
	}{
		{name: "to draft", nodeID: "PR_node_1", draft: true, response: `{"data":{}}`, wantMutation: "convertPullRequestToDraft"},
		{name: "to ready", nodeID: "PR_node_1", response: `{"data":{}}`, wantMutation: "markPullRequestReadyForReview"},
		{name: "refused", nodeID: "PR_node_1", draft: true, response: `{"errors":[{"message":"Draft pull requests are not supported"}]}`,
			wantMutation: "convertPullRequestToDraft", wantErr: "Draft pull requests are not supported"},
		{name: "no node ID", nodeID: "  ", wantErr: "node ID is required"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var payload struct {
				Query     string         `json:"query"`
				Variables map[string]any `json:"variables"`
			}
			srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&payload))
				_, _ = w.Write([]byte(tc.response))
			}))
			t.Cleanup(srv.Close)
			t.Setenv("GITHUB_API_URL", srv.URL)

			err := SetPullRequestDraft(Options{Token: "tok"}, tc.nodeID, tc.draft)
			if tc.wantErr == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tc.wantErr)
			}
			if tc.wantMutation == "" {
				assert.Empty(t, payload.Query, "no request without a node ID")
				return
			}
			assert.Contains(t, payload.Query, tc.wantMutation)
			assert.Equal(t, map[string]any{"prId": tc.nodeID}, payload.Variables)
		})
	}
}

func TestCommentOnPullRequest_SendsMutation(t *testing.T) {
	var gotVars map[string]any
	var gotQuery string
	srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		require.Equal(t, "/graphql", r.URL.Path)
		body, _ := io.ReadAll(r.Body)
		var payload struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		require.NoError(t, json.Unmarshal(body, &payload))
		gotVars = payload.Variables
		gotQuery = payload.Query
		_, _ = w.Write([]byte(`{"data":{"addComment":{"commentEdge":{"node":{"url":"https://github.com/acme/widgets/pull/7#issuecomment-1"}}}}}`))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("GITHUB_API_URL", srv.URL)

	err := CommentOnPullRequest(Options{Token: "tok"}, "PR_node_1", "superseded by #9")
	require.NoError(t, err)
	assert.Contains(t, gotQuery, "addComment")
	assert.Equal(t, "PR_node_1", gotVars["subjectId"])
	assert.Equal(t, "superseded by #9", gotVars["body"])
}

func TestCommentOnPullRequest_SurfacesGraphQLError(t *testing.T) {
	srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		_, _ = w.Write([]byte(`{"errors":[{"message":"Resource not accessible by integration"}]}`))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("GITHUB_API_URL", srv.URL)

	err := CommentOnPullRequest(Options{Token: "tok"}, "PR_node_1", "note")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Resource not accessible by integration")
}

func TestCommentOnPullRequest_EmptyNodeIDFailsBeforeRequest(t *testing.T) {
	srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		t.Errorf("HTTP call should not happen for an empty node ID")
	}))
	t.Cleanup(srv.Close)
	t.Setenv("GITHUB_API_URL", srv.URL)

	err := CommentOnPullRequest(Options{Token: "tok"}, "  ", "note")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "node ID is required")
}

func TestCommentOnPullRequest_EmptyBodyFailsBeforeRequest(t *testing.T) {
	srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		t.Errorf("HTTP call should not happen for an empty comment body")
	}))
	t.Cleanup(srv.Close)
	t.Setenv("GITHUB_API_URL", srv.URL)

	err := CommentOnPullRequest(Options{Token: "tok"}, "PR_node_1", "   ")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "comment body is required")
}

func TestUpdatePullRequestBranch_RebasesAtTheSeenHead(t *testing.T) {
	var gotVars map[string]any
	var gotQuery string
	srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
		require.Equal(t, "/graphql", r.URL.Path)
		body, _ := io.ReadAll(r.Body)
		var payload struct {
			Query     string         `json:"query"`
			Variables map[string]any `json:"variables"`
		}
		require.NoError(t, json.Unmarshal(body, &payload))
		gotVars = payload.Variables
		gotQuery = payload.Query
		_, _ = w.Write([]byte(`{"data":{"updatePullRequestBranch":{"pullRequest":{"number":7,"headRefOid":"def"}}}}`))
	}))
	t.Cleanup(srv.Close)
	t.Setenv("GITHUB_API_URL", srv.URL)

	err := UpdatePullRequestBranch(Options{Token: "tok"}, UpdateBranchOptions{NodeID: "PR_node_1", HeadSHA: "abc"})
	require.NoError(t, err)
	assert.Contains(t, gotQuery, "updatePullRequestBranch")
	assert.Contains(t, gotQuery, "updateMethod: REBASE")
	assert.Equal(t, map[string]any{"prId": "PR_node_1", "head": "abc"}, gotVars)
}

func TestUpdatePullRequestBranch_ClassifiesRefusals(t *testing.T) {
	for _, tc := range []struct {
		message  string
		conflict bool
	}{
		{message: "Cannot update PR branch due to conflicts", conflict: true},
		{message: "merge conflict between base and head", conflict: true},
		{message: "Expected head oid does not match", conflict: false},
	} {
		t.Run(tc.message, func(t *testing.T) {
			srv := httptest.NewServer(nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
				_ = json.NewEncoder(w).Encode(map[string]any{"errors": []map[string]string{{"message": tc.message}}})
			}))
			t.Cleanup(srv.Close)
			t.Setenv("GITHUB_API_URL", srv.URL)

			err := UpdatePullRequestBranch(Options{Token: "tok"}, UpdateBranchOptions{NodeID: "PR_node_1"})
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.message)
			assert.Equal(t, tc.conflict, errors.Is(err, ErrUpdateBranchConflict))
		})
	}
}

func TestUpdatePullRequestBranch_EmptyNodeIDFailsBeforeRequest(t *testing.T) {
	err := UpdatePullRequestBranch(Options{Token: "tok"}, UpdateBranchOptions{NodeID: " "})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "node ID is required")
}
