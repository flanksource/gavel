// Tests /api/usage/series and the platform's /api/platform/orgs/{id}/usage/series: an organization's
// usage over a window named relative to now, or from and to, bucket by bucket.
package ui

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/flanksource/gavel/platform"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUsageSeriesShowsAMemberTheOrganizationsUsageBucketByBucket(t *testing.T) {
	h := newHostedRuns(t, nil)
	require.NoError(t, h.db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, template, cpu_millicores, memory_bytes, started_at, finished_at)
		VALUES (?, ?, 'agent', 'succeeded', 'substrate', 'gavel-org-x', 2000, ?, now() - interval '20 minutes', now() - interval '10 minutes')`, uuid.New(), h.org, int64(4<<30)).Error)

	status, body := hostedGet(t, h.base, "/api/usage/series?window=now-6h", h.grace)
	require.Equal(t, http.StatusOK, status, body)
	var got UsageSeriesResponse
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Equal(t, "now-6h", got.Window)
	assert.Equal(t, platform.Hour, got.Series.Step)
	assert.WithinDuration(t, time.Now().Add(-6*time.Hour), got.Series.From, time.Minute)
	var core float64
	for _, bucket := range got.Series.Buckets {
		core += bucket.CoreSeconds
	}
	assert.InDelta(t, 2*600, core, 5, "ten minutes at 2 cores, wherever the hour's edge splits it")

	status, body = hostedGet(t, h.base, "/api/usage/series", h.grace)
	require.Equal(t, http.StatusOK, status, body)
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Equal(t, "now/M", got.Window, "the window is this month unless asked otherwise, as usage's is")
}

func TestUsageSeriesCoversAWindowFromAndTo(t *testing.T) {
	h := newHostedRuns(t, nil)
	to := time.Now().UTC().Truncate(time.Hour).Add(-24 * time.Hour)
	from := to.AddDate(0, 0, -5)
	query := url.Values{"from": {from.Format(time.RFC3339)}, "to": {to.Format(time.RFC3339)}}

	status, body := hostedGet(t, h.base, "/api/usage/series?"+query.Encode(), h.grace)
	require.Equal(t, http.StatusOK, status, body)
	var got UsageSeriesResponse
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	assert.Empty(t, got.Window)
	assert.Equal(t, platform.Day, got.Series.Step, "five days are drawn in days")
	assert.True(t, from.Equal(got.Series.From), got.Series.From)
	assert.True(t, to.Equal(got.Series.To), got.Series.To)
}

func TestUsageSeriesRefusesAWindowItCantRead(t *testing.T) {
	h := newHostedRuns(t, nil)
	now := time.Now().UTC()
	for _, tc := range []struct{ query, refusal string }{
		{"window=2026-11-01", `budget window \"2026-11-01\" must be relative to now`},
		{"window=now-1d&from=" + url.QueryEscape(now.Add(-time.Hour).Format(time.RFC3339)), "name a window or from and to, not both"},
		{"from=yesterday&to=" + url.QueryEscape(now.Format(time.RFC3339)), `from \"yesterday\" is not an RFC 3339 time`},
		{"from=" + url.QueryEscape(now.Format(time.RFC3339)), "from needs a to"},
		{"from=" + url.QueryEscape(now.Format(time.RFC3339)) + "&to=" + url.QueryEscape(now.Add(-time.Hour).Format(time.RFC3339)), "from must be before to"},
		{"from=" + url.QueryEscape(now.AddDate(-2, 0, 0).Format(time.RFC3339)) + "&to=" + url.QueryEscape(now.Format(time.RFC3339)), "a window spans at most 400 days"},
	} {
		status, body := hostedGet(t, h.base, "/api/usage/series?"+tc.query, h.grace)
		assert.Equal(t, http.StatusBadRequest, status, tc.query)
		assert.Contains(t, body, tc.refusal, tc.query)
	}
}

func TestUsageSeriesNeedsAHostedSandbox(t *testing.T) {
	useHostedTenancy(t)
	db, _, org := openOrgDB(t)
	srv := &Server{}
	srv.SetOrg(org, db)
	srv.SetHostedMode(true)

	status, body := hostedGet(t, serveActingAs(t, srv, org), "/api/usage/series", uuid.New())
	assert.Equal(t, http.StatusNotFound, status)
	assert.Contains(t, body, "hosted dashboard with a sandbox")
}

func TestPlatformAdminsSeeAnOrganizationsUsageSeries(t *testing.T) {
	db, _, org := openOrgDB(t)
	require.NoError(t, db.Exec(`INSERT INTO sandbox_runs (id, org_id, kind, status, backend, template, cpu_millicores, memory_bytes, started_at, finished_at)
		VALUES (?, ?, 'agent', 'succeeded', 'substrate', 'gavel-org-x', 1000, ?, now() - interval '20 minutes', now() - interval '10 minutes')`, uuid.New(), org, int64(1<<30)).Error)
	p := &PlatformAPI{Store: platform.Store{DB: db, Issuer: "https://clerk.example"}, RunLifetime: time.Hour}
	base := servePlatform(t, p, uuid.New(), true)

	var got UsageSeriesResponse
	require.Equal(t, http.StatusOK, platformGet(t, base+"/api/platform/orgs/"+org.String()+"/usage/series?window=now-1d", &got))
	var core float64
	for _, bucket := range got.Series.Buckets {
		core += bucket.CoreSeconds
	}
	assert.InDelta(t, 600, core, 5, "another organization's usage, ten minutes at a core")

	var failure map[string]string
	assert.Equal(t, http.StatusBadRequest, platformGet(t, base+"/api/platform/orgs/nope/usage/series", &failure))
	assert.Contains(t, failure["error"], `organization ID "nope" is not a UUID`)

	p = &PlatformAPI{Store: platform.Store{DB: db, Issuer: "https://clerk.example"}}
	assert.Equal(t, http.StatusNotFound, platformGet(t, servePlatform(t, p, uuid.New(), true)+"/api/platform/orgs/"+org.String()+"/usage/series", &failure))
	assert.Contains(t, failure["error"], "serve runs without a sandbox")
}

func TestUsageSeriesCountsOnlyTheModelsAPatternMatches(t *testing.T) {
	h := newHostedRuns(t, nil)
	session := uuid.New()
	require.NoError(t, h.db.Exec(`INSERT INTO captain_sessions (id, source) VALUES (?, 'test')`, session).Error)
	require.NoError(t, h.db.Exec(`INSERT INTO session_owners (session_id, org_id) VALUES (?, ?)`, session, h.org).Error)
	for i, model := range []string{"claude-opus-5", "claude-sonnet-5", "gpt-5"} {
		turn := uuid.New()
		require.NoError(t, h.db.Exec(`INSERT INTO captain_turns (id, session_id, turn_index, status) VALUES (?, ?, ?, 'ended')`, turn, session, i).Error)
		require.NoError(t, h.db.Exec(`INSERT INTO captain_model_calls (id, turn_id, call_index, model, currency, input_tokens, input_cost, created_at)
			VALUES (?, ?, 0, ?, 'USD', 10, 0.5, now() - interval '5 minutes')`, uuid.New(), turn, model).Error)
	}

	status, body := hostedGet(t, h.base, "/api/usage/series?window=now-1h&model="+url.QueryEscape("claude-*"), h.grace)
	require.Equal(t, http.StatusOK, status, body)
	var got UsageSeriesResponse
	require.NoError(t, json.Unmarshal([]byte(body), &got))
	var models []string
	for _, bucket := range got.Series.Buckets {
		for _, model := range bucket.Models {
			models = append(models, model.Model)
		}
	}
	assert.ElementsMatch(t, []string{"claude-opus-5", "claude-sonnet-5"}, models, "as a budget naming the pattern counts them")
}
