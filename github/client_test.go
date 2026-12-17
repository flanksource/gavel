package github

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/flanksource/gavel/pr/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const prFixture = `{
  "number": 42,
  "title": "feat: add new widget",
  "author": {"login": "moshloop", "name": "Moshe"},
  "headRefName": "feat/widget",
  "baseRefName": "main",
  "state": "OPEN",
  "isDraft": false,
  "reviewDecision": "APPROVED",
  "mergeable": "MERGEABLE",
  "url": "https://github.com/org/repo/pull/42",
  "statusCheckRollup": [
    {
      "name": "build",
      "status": "COMPLETED",
      "conclusion": "SUCCESS",
      "workflowName": "CI",
      "detailsUrl": "https://github.com/org/repo/actions/runs/12345/job/67890"
    },
    {
      "name": "lint",
      "status": "IN_PROGRESS",
      "conclusion": "",
      "workflowName": "CI",
      "detailsUrl": "https://github.com/org/repo/actions/runs/12345/job/67891"
    },
    {
      "name": "test",
      "status": "COMPLETED",
      "conclusion": "FAILURE",
      "workflowName": "Test",
      "detailsUrl": "https://github.com/org/repo/actions/runs/12346/job/67892"
    }
  ]
}`

const runFixture = `{
  "databaseId": 12345,
  "name": "CI",
  "status": "completed",
  "conclusion": "failure",
  "url": "https://github.com/org/repo/actions/runs/12345",
  "jobs": [
    {
      "name": "build",
      "status": "completed",
      "conclusion": "success",
      "startedAt": "2024-01-15T10:00:00Z",
      "completedAt": "2024-01-15T10:01:23Z",
      "steps": [
        {"name": "Set up job", "status": "completed", "conclusion": "success", "number": 1},
        {"name": "Checkout", "status": "completed", "conclusion": "success", "number": 2},
        {"name": "Build", "status": "completed", "conclusion": "success", "number": 3}
      ]
    },
    {
      "name": "test",
      "status": "completed",
      "conclusion": "failure",
      "startedAt": "2024-01-15T10:00:00Z",
      "completedAt": "2024-01-15T10:02:45Z",
      "steps": [
        {"name": "Set up job", "status": "completed", "conclusion": "success", "number": 1},
        {"name": "Run tests", "status": "completed", "conclusion": "failure", "number": 2}
      ]
    }
  ]
}`

func TestParsePRJSON(t *testing.T) {
	pr, err := ParsePRJSON([]byte(prFixture))
	require.NoError(t, err)

	assert.Equal(t, 42, pr.Number)
	assert.Equal(t, "feat: add new widget", pr.Title)
	assert.Equal(t, "moshloop", pr.Author.Login)
	assert.Equal(t, "feat/widget", pr.HeadRefName)
	assert.Equal(t, "main", pr.BaseRefName)
	assert.Equal(t, "OPEN", pr.State)
	assert.False(t, pr.IsDraft)
	assert.Equal(t, "APPROVED", pr.ReviewDecision)
	assert.Equal(t, "MERGEABLE", pr.Mergeable)
	assert.Len(t, pr.StatusCheckRollup, 3)
	assert.Equal(t, "build", pr.StatusCheckRollup[0].Name)
	assert.Equal(t, "COMPLETED", pr.StatusCheckRollup[0].Status)
	assert.Equal(t, "SUCCESS", pr.StatusCheckRollup[0].Conclusion)
}

func TestParseRunJSON(t *testing.T) {
	run, err := ParseRunJSON([]byte(runFixture))
	require.NoError(t, err)

	assert.Equal(t, int64(12345), run.DatabaseID)
	assert.Equal(t, "CI", run.Name)
	assert.Len(t, run.Jobs, 2)
	assert.Equal(t, "build", run.Jobs[0].Name)
	assert.Len(t, run.Jobs[0].Steps, 3)
	assert.Equal(t, "test", run.Jobs[1].Name)
	assert.Equal(t, "failure", run.Jobs[1].Conclusion)
	assert.Len(t, run.Jobs[1].Steps, 2)
}

func TestExtractRunID(t *testing.T) {
	tests := []struct {
		url    string
		expect int64
		hasErr bool
	}{
		{"https://github.com/org/repo/actions/runs/12345/job/67890", 12345, false},
		{"https://github.com/org/repo/actions/runs/999", 999, false},
		{"https://example.com/no-run-id", 0, true},
		{"", 0, true},
	}
	for _, tc := range tests {
		id, err := ExtractRunID(tc.url)
		if tc.hasErr {
			assert.Error(t, err, "url=%s", tc.url)
		} else {
			require.NoError(t, err, "url=%s", tc.url)
			assert.Equal(t, tc.expect, id)
		}
	}
}

func TestExtractJobID(t *testing.T) {
	tests := []struct {
		url    string
		expect int64
		hasErr bool
	}{
		{"https://github.com/org/repo/actions/runs/12345/job/67890", 67890, false},
		{"https://github.com/org/repo/actions/runs/12345/attempts/2/job/67890", 67890, false},
		{"https://github.com/org/repo/actions/runs/999", 0, true},
		{"", 0, true},
	}
	for _, tc := range tests {
		id, err := ExtractJobID(tc.url)
		if tc.hasErr {
			assert.Error(t, err, "url=%s", tc.url)
		} else {
			require.NoError(t, err, "url=%s", tc.url)
			assert.Equal(t, tc.expect, id)
		}
	}
}

func TestParseRunURL(t *testing.T) {
	tests := []struct {
		url    string
		repo   string
		runID  int64
		jobID  int64
		hasErr bool
	}{
		{"https://github.com/acme/widgets/actions/runs/37193816760/job/111412775174", "acme/widgets", 37193816760, 111412775174, false},
		{"https://github.com/acme/widgets/actions/runs/37193816760", "acme/widgets", 37193816760, 0, false},
		{"https://github.com/acme/widgets/actions/runs/37193816760/", "acme/widgets", 37193816760, 0, false},
		{"https://github.com/acme/widgets/actions/runs/101/attempts/2/job/7", "acme/widgets", 101, 7, false},
		{"https://github.com/acme/widgets/actions/runs/101/job/7?pr=12", "acme/widgets", 101, 7, false},
		{"https://github.com/acme/widgets/actions/runs/101/job/7#step:4:12", "acme/widgets", 101, 7, false},
		{"github.com/acme/widgets/actions/runs/101/job/7", "acme/widgets", 101, 7, false},
		{"https://github.com/acme/widgets/pull/1", "", 0, 0, true},
		{"https://github.com/acme/widgets/actions/runs/101/artifacts/9", "", 0, 0, true},
		{"https://example.com/acme/widgets/actions/runs/101", "", 0, 0, true},
	}
	for _, tc := range tests {
		repo, runID, jobID, err := ParseRunURL(tc.url)
		if tc.hasErr {
			assert.Error(t, err, "url=%s", tc.url)
			continue
		}
		require.NoError(t, err, "url=%s", tc.url)
		assert.Equal(t, []any{tc.repo, tc.runID, tc.jobID}, []any{repo, runID, jobID}, "url=%s", tc.url)
	}
}

func TestAllComplete(t *testing.T) {
	tests := []struct {
		name   string
		checks model.StatusChecks
		expect bool
	}{
		{"all completed", model.StatusChecks{
			{Status: "COMPLETED", Conclusion: "SUCCESS"},
			{Status: "COMPLETED", Conclusion: "FAILURE"},
		}, true},
		{"one in progress", model.StatusChecks{
			{Status: "COMPLETED", Conclusion: "SUCCESS"},
			{Status: "IN_PROGRESS"},
		}, false},
		{"empty", model.StatusChecks{}, false},
	}
	for _, tc := range tests {
		assert.Equal(t, tc.expect, tc.checks.AllComplete(), tc.name)
	}
}

func TestHasFailure(t *testing.T) {
	tests := []struct {
		name   string
		checks model.StatusChecks
		expect bool
	}{
		{"has failure", model.StatusChecks{
			{Conclusion: "SUCCESS"},
			{Conclusion: "FAILURE"},
		}, true},
		{"has timed out", model.StatusChecks{
			{Conclusion: "TIMED_OUT"},
		}, true},
		{"all success", model.StatusChecks{
			{Conclusion: "SUCCESS"},
			{Conclusion: "NEUTRAL"},
		}, false},
		{"empty", model.StatusChecks{}, false},
	}
	for _, tc := range tests {
		assert.Equal(t, tc.expect, tc.checks.HasFailure(), tc.name)
	}
}

func TestStatusIcon(t *testing.T) {
	tests := []struct {
		status, conclusion string
		expectContains     string
	}{
		{"COMPLETED", "SUCCESS", "✓"},
		{"COMPLETED", "FAILURE", "✗"},
		{"COMPLETED", "CANCELLED", "■"},
		{"COMPLETED", "SKIPPED", "→"},
		{"IN_PROGRESS", "", "●"},
		{"QUEUED", "", "○"},
		{"PENDING", "", "○"},
	}
	for _, tc := range tests {
		icon := model.StatusIcon(tc.status, tc.conclusion)
		assert.Contains(t, icon.String(), tc.expectContains,
			"status=%s conclusion=%s", tc.status, tc.conclusion)
	}
}

func TestParseGitHubRepo(t *testing.T) {
	tests := []struct {
		url    string
		expect string
		hasErr bool
	}{
		{"https://github.com/flanksource/mission-control.git", "flanksource/mission-control", false},
		{"https://github.com/flanksource/mission-control", "flanksource/mission-control", false},
		{"git@github.com:flanksource/mission-control.git", "flanksource/mission-control", false},
		{"git@github.com:flanksource/mission-control", "flanksource/mission-control", false},
		{"ssh://git@github.com/flanksource/mission-control.git", "flanksource/mission-control", false},
		{"ssh://git@github.com/flanksource/mission-control", "flanksource/mission-control", false},
		{"https://gitlab.com/some/repo", "", true},
		{"not-a-url", "", true},
	}
	for _, tc := range tests {
		result, err := parseGitHubRepo(tc.url)
		if tc.hasErr {
			assert.Error(t, err, "url=%s", tc.url)
		} else {
			require.NoError(t, err, "url=%s", tc.url)
			assert.Equal(t, tc.expect, result, "url=%s", tc.url)
		}
	}
}

func TestParsePRURL(t *testing.T) {
	tests := []struct {
		url      string
		repo     string
		prNumber int
		hasErr   bool
	}{
		{"https://github.com/flanksource/gavel/pull/15", "flanksource/gavel", 15, false},
		{"github.com/flanksource/duty/pull/1865", "flanksource/duty", 1865, false},
		{"http://github.com/org/repo/pull/42", "org/repo", 42, false},
		{"https://github.com/flanksource/gavel", "", 0, true},
		{"not-a-url", "", 0, true},
	}
	for _, tc := range tests {
		repo, pr, err := ParsePRURL(tc.url)
		if tc.hasErr {
			assert.Error(t, err, "url=%s", tc.url)
		} else {
			require.NoError(t, err, "url=%s", tc.url)
			assert.Equal(t, tc.repo, repo)
			assert.Equal(t, tc.prNumber, pr)
		}
	}
}

func TestParseRepoURL(t *testing.T) {
	tests := []struct {
		url    string
		expect string
		hasErr bool
	}{
		{"https://github.com/flanksource/gavel", "flanksource/gavel", false},
		{"github.com/flanksource/duty", "flanksource/duty", false},
		{"https://github.com/org/repo.git", "org/repo", false},
		{"https://github.com/flanksource/gavel/pull/15", "flanksource/gavel", false},
		{"not-a-url", "", true},
	}
	for _, tc := range tests {
		result, err := ParseRepoURL(tc.url)
		if tc.hasErr {
			assert.Error(t, err, "url=%s", tc.url)
		} else {
			require.NoError(t, err, "url=%s", tc.url)
			assert.Equal(t, tc.expect, result, "url=%s", tc.url)
		}
	}
}

func TestTokenResolution(t *testing.T) {
	tests := []struct {
		name      string
		token     string
		envGH     string
		envGitHub string
		expect    string
		hasErr    bool
	}{
		{"field takes priority", "field-token", "env-gh", "env-github", "field-token", false},
		{"GITHUB_TOKEN fallback", "", "", "env-github", "env-github", false},
		{"GH_TOKEN fallback", "", "env-gh", "", "env-gh", false},
		{"GITHUB_TOKEN before GH_TOKEN", "", "env-gh", "env-github", "env-github", false},
		{"no token", "", "", "", "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GITHUB_TOKEN", tc.envGitHub)
			t.Setenv("GH_TOKEN", tc.envGH)
			t.Setenv("HOME", t.TempDir()) // isolate ~/.config/gavel/auth.json
			opts := Options{Token: tc.token}
			result, err := opts.token()
			if tc.hasErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tc.expect, result)
			}
		})
	}
}

func TestARepositorysOwnTokenComesBeforeTheOrganizations(t *testing.T) {
	var asked []string
	opts := Options{
		TokenSource: func() (string, error) { return "org-token", nil },
		RepoTokenSource: func(repo string) (string, error) {
			asked = append(asked, repo)
			if repo == "acme/api" {
				return "repo-token", nil
			}
			return "", nil
		},
	}

	opts.Repo = "acme/api"
	token, err := opts.token()
	require.NoError(t, err)
	assert.Equal(t, "repo-token", token)
	opts.Repo = "acme/web"
	token, err = opts.token()
	require.NoError(t, err)
	assert.Equal(t, "org-token", token, "a repository with no token of its own uses the organization's")
	opts.Repo = ""
	token, err = opts.token()
	require.NoError(t, err)
	assert.Equal(t, "org-token", token, "a call naming no repository")
	assert.Equal(t, []string{"acme/api", "acme/web"}, asked)

	opts.Repo = "acme/api"
	opts.RepoTokenSource = func(string) (string, error) { return "", errors.New("the connection catalog is unavailable") }
	_, err = opts.token()
	require.EqualError(t, err, "token for acme/api: the connection catalog is unavailable")
}

func TestMapGraphQLPRToPRInfo(t *testing.T) {
	conclusion := "SUCCESS"
	gqlPR := graphQLPR{
		Number:         42,
		Title:          "feat: widgets",
		Author:         graphQLAuthor{Login: "moshloop"},
		HeadRefName:    "feat/widgets",
		BaseRefName:    "main",
		State:          "OPEN",
		IsDraft:        false,
		ReviewDecision: "APPROVED",
		Mergeable:      "MERGEABLE",
		URL:            "https://github.com/org/repo/pull/42",
		Commits: graphQLCommits{
			Nodes: []graphQLCommitNode{{
				Commit: graphQLCommit{
					StatusCheckRollup: &graphQLStatusCheckRollup{
						Contexts: graphQLContexts{
							Nodes: []graphQLCheckNode{
								{
									Typename:   "CheckRun",
									Name:       "build",
									Status:     "COMPLETED",
									Conclusion: &conclusion,
									DetailsURL: "https://github.com/org/repo/actions/runs/123/job/456",
									CheckSuite: &graphQLCheckSuite{
										WorkflowRun: &graphQLWorkflowRun{
											Workflow: graphQLWorkflow{Name: "CI"},
										},
									},
								},
								{
									Typename:  "StatusContext",
									Context:   "ci/external",
									State:     "success",
									TargetURL: "https://external.ci/build/789",
								},
							},
						},
					},
				},
			}},
		},
	}

	pr := gqlPR.toPRInfo()

	assert.Equal(t, 42, pr.Number)
	assert.Equal(t, "feat: widgets", pr.Title)
	assert.Equal(t, "moshloop", pr.Author.Login)
	assert.Equal(t, "feat/widgets", pr.HeadRefName)
	assert.Equal(t, "main", pr.BaseRefName)
	assert.Equal(t, "OPEN", pr.State)
	assert.Equal(t, "APPROVED", pr.ReviewDecision)
	assert.Equal(t, "MERGEABLE", pr.Mergeable)
	require.Len(t, pr.StatusCheckRollup, 2)

	check := pr.StatusCheckRollup[0]
	assert.Equal(t, "build", check.Name)
	assert.Equal(t, "COMPLETED", check.Status)
	assert.Equal(t, "SUCCESS", check.Conclusion)
	assert.Equal(t, "CI", check.WorkflowName)

	status := pr.StatusCheckRollup[1]
	assert.Equal(t, "ci/external", status.Name)
	assert.Equal(t, "COMPLETED", status.Status)
	assert.Equal(t, "SUCCESS", status.Conclusion)
	assert.Equal(t, "https://external.ci/build/789", status.DetailsURL)
}

func TestMapCheckRunToStatusCheck(t *testing.T) {
	conclusion := "FAILURE"
	node := graphQLCheckNode{
		Typename:   "CheckRun",
		Name:       "test",
		Status:     "completed",
		Conclusion: &conclusion,
		DetailsURL: "https://github.com/org/repo/actions/runs/100/job/200",
		CheckSuite: &graphQLCheckSuite{
			WorkflowRun: &graphQLWorkflowRun{
				Workflow: graphQLWorkflow{Name: "Tests"},
			},
		},
	}

	sc := node.checkRunToStatusCheck()
	assert.Equal(t, "test", sc.Name)
	assert.Equal(t, "COMPLETED", sc.Status)
	assert.Equal(t, "FAILURE", sc.Conclusion)
	assert.Equal(t, "Tests", sc.WorkflowName)
}

func TestMapStatusContextToStatusCheck(t *testing.T) {
	tests := []struct {
		state            string
		expectStatus     string
		expectConclusion string
	}{
		{"SUCCESS", "COMPLETED", "SUCCESS"},
		{"FAILURE", "COMPLETED", "FAILURE"},
		{"ERROR", "COMPLETED", "FAILURE"},
		{"PENDING", "PENDING", ""},
		{"EXPECTED", "QUEUED", ""},
	}
	for _, tc := range tests {
		node := graphQLCheckNode{
			Typename:  "StatusContext",
			Context:   "ci/test",
			State:     tc.state,
			TargetURL: "https://example.com",
		}
		sc := node.statusContextToStatusCheck()
		assert.Equal(t, tc.expectStatus, sc.Status, "state=%s", tc.state)
		assert.Equal(t, tc.expectConclusion, sc.Conclusion, "state=%s", tc.state)
		assert.Equal(t, "ci/test", sc.Name)
	}
}

func TestMapRestJobToJob(t *testing.T) {
	started := time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC)
	completed := time.Date(2024, 1, 15, 10, 2, 45, 0, time.UTC)
	rj := restJob{
		ID:          67890,
		Name:        "test",
		Status:      "completed",
		Conclusion:  "failure",
		StartedAt:   started,
		CompletedAt: completed,
		HTMLURL:     "https://github.com/org/repo/actions/runs/12345/jobs/67890",
		Steps: []restStep{
			{Name: "Set up job", Status: "completed", Conclusion: "success", Number: 1},
			{Name: "Run tests", Status: "completed", Conclusion: "failure", Number: 2},
		},
	}

	job := rj.toJob()
	assert.Equal(t, int64(67890), job.DatabaseID)
	assert.Equal(t, "test", job.Name)
	assert.Equal(t, "completed", job.Status)
	assert.Equal(t, "failure", job.Conclusion)
	assert.Equal(t, started, job.StartedAt)
	assert.Equal(t, completed, job.CompletedAt)
	require.Len(t, job.Steps, 2)
	assert.Equal(t, "Run tests", job.Steps[1].Name)
	assert.Equal(t, "failure", job.Steps[1].Conclusion)
	assert.Equal(t, 2, job.Steps[1].Number)
}

func TestStripANSI(t *testing.T) {
	tests := []struct {
		input, expected string
	}{
		{"\x1b[31mERROR\x1b[0m: something failed", "ERROR: something failed"},
		{"\x1b[1;33mWARN\x1b[0m line", "WARN line"},
		{"no ansi here", "no ansi here"},
		{"\x1b[32m\x1b[1mbold green\x1b[0m", "bold green"},
		{"", ""},
	}
	for _, tc := range tests {
		assert.Equal(t, tc.expected, stripANSI(tc.input), "input=%q", tc.input)
	}
}

func parsedActionsLog(t *testing.T, raw string, steps []model.Step, tailLines int) actionsLog {
	t.Helper()
	log, size, err := parseActionsLog(t.Context(), strings.NewReader(raw), steps, tailLines)
	require.NoError(t, err)
	require.Equal(t, int64(len(raw)), size)
	return log
}

func stepLogOutput(t *testing.T, raw string, names ...string) map[string]string {
	t.Helper()
	var job model.Job
	for _, name := range names {
		job.Steps = append(job.Steps, model.Step{Name: name, Conclusion: "failure"})
	}
	parsedActionsLog(t, raw, job.Steps, 0).attach(&job)
	output := make(map[string]string)
	for _, step := range job.Steps {
		if step.Logs != "" {
			output[step.Name] = step.Logs
		}
	}
	return output
}

func TestStepLogPreservesANSI(t *testing.T) {
	raw := "2024-01-15T10:00:00.0000000Z \x1b[35m##[group]Run tests\x1b[0m\n" +
		"2024-01-15T10:00:01.0000000Z \x1b[35m##[endgroup]\x1b[0m\n" +
		"2024-01-15T10:00:02.0000000Z \x1b[31mFAIL\x1b[0m: TestFoo\n" +
		"2024-01-15T10:00:03.0000000Z \x1b[1m##[error]Process completed with exit code 1\x1b[0m"

	sections := stepLogOutput(t, raw, "Run tests")
	require.Contains(t, sections, "Run tests")
	assert.Equal(t, "\x1b[31mFAIL\x1b[0m: TestFoo\n\x1b[1mProcess completed with exit code 1\x1b[0m", sections["Run tests"])
	assert.NotContains(t, sections["Run tests"], "##[error]")
	assert.NotContains(t, sections["Run tests"], "##[group]")
	assert.NotContains(t, sections["Run tests"], "##[endgroup]")
}

func TestStepLogSections(t *testing.T) {
	raw := `2024-01-15T10:00:00.0000000Z ##[group]Set up job
2024-01-15T10:00:01.0000000Z Preparing environment
2024-01-15T10:00:02.0000000Z ##[endgroup]
2024-01-15T10:00:03.0000000Z ##[group]Run tests
2024-01-15T10:00:04.0000000Z go test ./...
2024-01-15T10:00:05.0000000Z ##[endgroup]
2024-01-15T10:00:06.0000000Z FAIL: TestFoo
2024-01-15T10:00:07.0000000Z exit status 1`

	sections := stepLogOutput(t, raw, "Set up job", "Run tests")
	require.Contains(t, sections, "Set up job")
	require.Contains(t, sections, "Run tests")
	assert.Contains(t, sections["Set up job"], "Preparing environment")
	assert.Contains(t, sections["Run tests"], "FAIL: TestFoo")
	assert.Contains(t, sections["Run tests"], "exit status 1")
}

func TestStepLogIncludesOutputAfterRunnerEcho(t *testing.T) {
	raw := "2024-01-15T10:00:00.0000000Z ##[group]Run vp install\n" +
		"2024-01-15T10:00:01.0000000Z \x1b[36;1mvp install\x1b[0m\n" +
		"2024-01-15T10:00:02.0000000Z shell: /usr/bin/bash -e {0}\n" +
		"2024-01-15T10:00:03.0000000Z ##[endgroup]\n" +
		"2024-01-15T10:00:04.0000000Z Scope: all 5 workspace projects\n" +
		"2024-01-15T10:00:05.0000000Z  ERR_PNPM_OUTDATED_LOCKFILE  Cannot install with \"frozen-lockfile\"\n" +
		"2024-01-15T10:00:06.0000000Z ##[error]Process completed with exit code 1.\n" +
		"2024-01-15T10:00:07.0000000Z ##[group]Post Run actions/checkout@v4\n" +
		"2024-01-15T10:00:08.0000000Z Cleaning up\n" +
		"2024-01-15T10:00:09.0000000Z ##[endgroup]"

	sections := stepLogOutput(t, raw, "Run vp install", "Post Run actions/checkout@v4")
	require.Contains(t, sections, "Run vp install")
	assert.Contains(t, sections["Run vp install"], "ERR_PNPM_OUTDATED_LOCKFILE")
	assert.Contains(t, sections["Run vp install"], "Scope: all 5 workspace projects")
	assert.Contains(t, sections["Run vp install"], "Process completed with exit code 1.")
	assert.NotContains(t, sections["Run vp install"], "Cleaning up",
		"post-checkout content belongs to a different section")
	require.Contains(t, sections, "Post Run actions/checkout@v4")
	assert.Contains(t, sections["Post Run actions/checkout@v4"], "Cleaning up")
}

func TestStepLogExcludesCleanupAfterExit(t *testing.T) {
	raw := "2024-01-15T10:00:00.0000000Z ##[group]Run vp install\n" +
		"2024-01-15T10:00:01.0000000Z vp install\n" +
		"2024-01-15T10:00:02.0000000Z shell: /usr/bin/bash -e {0}\n" +
		"2024-01-15T10:00:03.0000000Z ##[endgroup]\n" +
		"2024-01-15T10:00:04.0000000Z ERR_PNPM_OUTDATED_LOCKFILE\n" +
		"2024-01-15T10:00:05.0000000Z ##[error]Process completed with exit code 1.\n" +
		"2024-01-15T10:00:06.0000000Z Post job cleanup.\n" +
		"2024-01-15T10:00:07.0000000Z [command]/usr/bin/git version\n" +
		"2024-01-15T10:00:08.0000000Z Cleaning up orphan processes"

	sections := stepLogOutput(t, raw, "Run vp install")
	require.Contains(t, sections, "Run vp install")
	assert.Contains(t, sections["Run vp install"], "ERR_PNPM_OUTDATED_LOCKFILE")
	assert.NotContains(t, sections["Run vp install"], "Post job cleanup",
		"post-job cleanup should not leak into step logs")
	assert.NotContains(t, sections["Run vp install"], "orphan processes",
		"post-job cleanup should not leak into step logs")
}

func TestAttachLogsToSteps(t *testing.T) {
	job := &model.Job{
		Name: "test", Conclusion: "failure",
		Steps: []model.Step{
			{Name: "Set up job", Status: "completed", Conclusion: "success", Number: 1},
			{Name: "Run tests", Status: "completed", Conclusion: "failure", Number: 2},
		},
	}

	raw := "2024-01-15T10:00:00.0000000Z ##[group]Set up job\n" +
		"2024-01-15T10:00:01.0000000Z OK\n" +
		"2024-01-15T10:00:02.0000000Z ##[endgroup]\n" +
		"2024-01-15T10:00:03.0000000Z ##[group]Run tests\n" +
		"2024-01-15T10:00:04.0000000Z go test ./...\n" +
		"2024-01-15T10:00:05.0000000Z ##[endgroup]\n" +
		"2024-01-15T10:00:06.0000000Z \x1b[31mFAIL: oldest\x1b[0m\n" +
		"2024-01-15T10:00:07.0000000Z \x1b[33mFAIL: penultimate\x1b[0m\n" +
		"2024-01-15T10:00:08.0000000Z \x1b[32mFAIL: newest\x1b[0m"

	parsedActionsLog(t, raw, job.Steps, 2).attach(job)
	assert.Empty(t, job.Steps[0].Logs)
	expected := "\x1b[33mFAIL: penultimate\x1b[0m\n\x1b[32mFAIL: newest\x1b[0m"
	assert.Equal(t, expected, job.Steps[1].Logs)
	assert.Equal(t, expected, job.Logs, "job-level logs retain the same bounded tail")
}

// A step stopped by a cancellation or a timeout concludes "cancelled", and the
// lines it printed before the stop are why the job ended.
func TestAttachLogsToStepsKeepsACancelledStep(t *testing.T) {
	job := &model.Job{
		Name: "test", Conclusion: "cancelled",
		Steps: []model.Step{
			{Name: "Set up job", Status: "completed", Conclusion: "success", Number: 1},
			{Name: "Gavel tests", Status: "completed", Conclusion: "cancelled", Number: 2},
		},
	}
	raw := "2024-01-15T10:00:00.0000000Z ##[group]Set up job\n" +
		"2024-01-15T10:00:01.0000000Z OK\n" +
		"2024-01-15T10:00:02.0000000Z ##[endgroup]\n" +
		"2024-01-15T10:00:03.0000000Z ##[group]Gavel tests\n" +
		"2024-01-15T10:00:04.0000000Z vitest ./apps/storybook running\n" +
		"2024-01-15T10:00:05.0000000Z ##[endgroup]"

	parsedActionsLog(t, raw, job.Steps, 100).attach(job)
	assert.Empty(t, job.Steps[0].Logs)
	assert.Equal(t, "vitest ./apps/storybook running", job.Steps[1].Logs)
}

func TestAttachLogsToStepsFallback(t *testing.T) {
	job := &model.Job{
		Name: "test", Conclusion: "failure",
		Steps: []model.Step{
			{Name: "Run tests", Status: "completed", Conclusion: "failure", Number: 1},
		},
	}

	raw := "FAIL: TestBaz\nexit status 1"
	parsedActionsLog(t, raw, job.Steps, 100).attach(job)
	assert.Empty(t, job.Steps[0].Logs, "no group markers means no step match")
	assert.Contains(t, job.Logs, "FAIL: TestBaz", "job-level logs still present")
}

func TestCleanRawLog(t *testing.T) {
	raw := "2024-01-15T10:00:00.0000000Z \x1b[35m##[group]Run tests\x1b[0m\n" +
		"2024-01-15T10:00:01.0000000Z \x1b[36;1mgo test ./...\x1b[0m\n" +
		"2024-01-15T10:00:02.0000000Z \x1b[35m##[endgroup]\x1b[0m\n" +
		"2024-01-15T10:00:03.0000000Z \x1b[2K\x1b[31mFAIL\x1b[0m: TestFoo\n" +
		"2024-01-15T10:00:04.0000000Z \x1b[1m##[error]Process completed with exit code 1\x1b[0m"

	result := strings.Join(parsedActionsLog(t, raw, nil, 0).lines, "\n")
	assert.Equal(t, "\x1b[31mFAIL\x1b[0m: TestFoo\n\x1b[1mProcess completed with exit code 1\x1b[0m", result)
	assert.NotContains(t, result, "\x1b[2K", "unsupported cursor controls stripped")
}

// A composite action echoes each run step's script, shell and env inside a
// "Run ..." group and wraps its steps in start-action/end-action markers. None
// of that is output, and a long script can fill the whole tail.
func TestCleanRawLogDropsTheActionShellWrapper(t *testing.T) {
	lines := []string{
		"##[group]Run flanksource/gavel@43a9189b",
		"with:",
		"  args: test --framework vitest",
		"##[endgroup]",
		"##[start-action display=Run gavel;id=__flanksource_gavel.run]",
		"##[group]Run set +e",
		"set +e",
		`gavel action-watchdog --timeout "${GAVEL_TIMEOUT_MINUTES}m" -- \`,
		"  $GAVEL_ARGS",
		"shell: /usr/bin/bash --noprofile --norc -e -o pipefail {0}",
		"env:",
		"  GAVEL_TIMEOUT_MINUTES: 20",
		"##[endgroup]",
		"09:18:48.014 INF Test run completed. 2 total failures.",
		"##[error]Process completed with exit code 143.",
		"##[error]The runner has received a shutdown signal.",
		"##[end-action id=__flanksource_gavel.run;outcome=failure;conclusion=failure;duration_ms=419989]",
		"##[start-action display=Upload artifacts;id=__flanksource_gavel.upload]",
		"##[end-action id=__flanksource_gavel.upload;outcome=skipped;conclusion=skipped;duration_ms=0]",
	}
	for i := range lines {
		lines[i] = "2026-10-25T09:18:48.0000000Z " + lines[i]
	}

	assert.Equal(t, strings.Join([]string{
		"09:18:48.014 INF Test run completed. 2 total failures.",
		"Process completed with exit code 143.",
		"The runner has received a shutdown signal.",
	}, "\n"), strings.Join(parsedActionsLog(t, strings.Join(lines, "\n"), nil, 0).lines, "\n"))
}

// A group a step prints itself (::group::) is output, and is kept.
func TestCleanRawLogKeepsAStepsOwnGroups(t *testing.T) {
	raw := "2026-10-25T09:00:00.0000000Z ##[group]Vitest summary\n" +
		"2026-10-25T09:00:01.0000000Z 980 passed\n" +
		"2026-10-25T09:00:02.0000000Z ##[endgroup]"
	assert.Equal(t, []string{"980 passed"}, parsedActionsLog(t, raw, nil, 0).lines)
}

func TestAttachLogsToStepsCleansFallback(t *testing.T) {
	job := &model.Job{
		Name: "test", Conclusion: "failure",
		Steps: []model.Step{
			{Name: "Run tests", Status: "completed", Conclusion: "failure", Number: 1},
		},
	}
	raw := "2024-01-15T10:00:00.0000000Z ##[error]FAIL: TestBaz\n2024-01-15T10:00:01.0000000Z exit status 1"
	parsedActionsLog(t, raw, job.Steps, 100).attach(job)
	assert.NotContains(t, job.Logs, "##[error]", "fallback logs should be cleaned")
	assert.NotContains(t, job.Logs, "2024-01-15T", "fallback logs should strip timestamps")
	assert.Contains(t, job.Logs, "FAIL: TestBaz")
}

func TestTailString(t *testing.T) {
	tests := []struct {
		input    string
		max      int
		expected string
	}{
		{"a\nb\nc\nd\ne", 3, "c\nd\ne"},
		{"a\nb", 5, "a\nb"},
		{"a\nb\nc", 3, "a\nb\nc"},
		{"a\nb\nc", 0, "a\nb\nc"},
		{"a\nb\nc", -1, "a\nb\nc"},
		{"a\nb\nc\nd", 2, "c\nd"},
	}
	for _, tc := range tests {
		assert.Equal(t, tc.expected, tailString(tc.input, tc.max))
	}
}
