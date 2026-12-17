// Serves /api/credentials/fetch to the credential provider in substrate's cluster, which asks
// for an organization's model key, or a GitHub token, on behalf of substrate's egress gateway and
// a run's environment.
package ui

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/sandbox"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CredentialsAPI answers the credential provider. It is mounted outside the Clerk middleware.
type CredentialsAPI struct {
	DB   *gorm.DB
	Keys modelkeys.Store
	// Atespace is where substrate creates run environments.
	Atespace string
	// RunLifetime is how long after it was created a run may still use its keys.
	RunLifetime time.Duration
	// Token is the credential provider's bearer token.
	Token string
	// Budgets, when set, refuse an organization's keys once its token or model cost budget is
	// used up, so a run's model calls stop at the gateway too.
	Budgets *budget.Store
	// GitHubToken mints a token of a GitHub App installation that only reads its repositories,
	// which a run of a repository linked through it fetches private dependencies with; without
	// it, runs get no GitHub token.
	GitHubToken func(ctx context.Context, installationID int64) (string, error)
}

// Handler routes the credential fetch.
func (a *CredentialsAPI) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/credentials/fetch", a.handleFetch)
	return mux
}

// handleFetch returns the key of the run's organization for provider, only while the run is
// active and recent, and only to the run's own environment.
func (a *CredentialsAPI) handleFetch(w http.ResponseWriter, r *http.Request) {
	raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || raw == "" {
		writeCIError(w, http.StatusUnauthorized, "send the credential provider's token as Authorization: Bearer")
		return
	}
	if subtle.ConstantTimeCompare([]byte(raw), []byte(a.Token)) != 1 {
		writeCIError(w, http.StatusUnauthorized, "this is not the credential provider's token")
		return
	}
	var body struct {
		Run      uuid.UUID `json:"run"`
		Provider string    `json:"provider"`
		Actor    string    `json:"actor"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&body); err != nil {
		writeCIError(w, http.StatusBadRequest, fmt.Sprintf("invalid JSON: %v", err))
		return
	}
	refuse := func(status int, message string) {
		logger.Infof("credential fetch for run %s's %s key refused: %s", body.Run, body.Provider, message)
		writeCIError(w, status, message)
	}
	run, err := sandbox.LoadRun(r.Context(), a.DB, body.Run)
	if errors.Is(err, sandbox.ErrRunNotFound) {
		refuse(http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		logger.Warnf("credential fetch: load sandbox run %s: %v", body.Run, err)
		writeCIError(w, http.StatusInternalServerError, "could not read the run")
		return
	}
	switch {
	case run.Status != "queued" && run.Status != "provisioning" && run.Status != "running":
		refuse(http.StatusForbidden, fmt.Sprintf("run %s is %s, not active", run.ID, run.Status))
		return
	case time.Since(run.CreatedAt) > a.RunLifetime:
		refuse(http.StatusForbidden, fmt.Sprintf("run %s started over %s ago, longer than a run lasts", run.ID, a.RunLifetime))
		return
	case body.Actor != sandbox.SubstrateActor(a.Atespace, run.ID):
		refuse(http.StatusForbidden, fmt.Sprintf("actor %q isn't run %s's environment", body.Actor, run.ID))
		return
	}
	// The organization's model budgets don't count the calls on its user's own key.
	own, err := a.Keys.RunKeyIsOwn(r.Context(), run.ID, body.Provider)
	if err != nil {
		logger.Errorf("credential fetch for run %s: %v", run.ID, err)
		writeCIError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if a.Budgets != nil && !own {
		statuses, err := a.Budgets.Status(r.Context(), run.Org, a.RunLifetime)
		if err != nil {
			logger.Errorf("credential fetch for run %s: %v", run.ID, err)
			writeCIError(w, http.StatusInternalServerError, "could not read the organization's budgets")
			return
		}
		if usedUp := sandbox.UsedUpModelBudgets(statuses); len(usedUp) > 0 {
			refuse(http.StatusForbidden, "budget used up: "+strings.Join(usedUp, "; "))
			return
		}
	}
	if body.Provider == sandbox.GitHubCredentialProvider {
		a.fetchGitHubToken(w, r, run, refuse)
		return
	}
	// An organization's token whose budget is used up is refused, as its runs are stopped.
	key, orgKey, err := a.Keys.RunOrgKey(r.Context(), run.Org, run.ID, body.Provider)
	if err != nil {
		logger.Errorf("credential fetch for run %s: %v", run.ID, err)
		writeCIError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if orgKey {
		if err := sandbox.UsedUpTokens(r.Context(), a.Keys, []modelkeys.Summary{key}); errors.Is(err, sandbox.ErrBudgetUsedUp) {
			refuse(http.StatusForbidden, err.Error())
			return
		} else if err != nil {
			logger.Errorf("credential fetch for run %s: %v", run.ID, err)
			writeCIError(w, http.StatusInternalServerError, "could not read the budget of the run's LLM token")
			return
		}
	}
	value, err := a.Keys.RunValue(r.Context(), run.Org, run.ID, body.Provider)
	if errors.Is(err, modelkeys.ErrNotFound) {
		refuse(http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		logger.Errorf("credential fetch for run %s: %v", run.ID, err)
		writeCIError(w, http.StatusInternalServerError, err.Error())
		return
	}
	logger.Infof("credential fetch for run %s: organization %s's %s key", run.ID, run.Org, body.Provider)
	writeJSON(w, map[string]string{"value": value})
}

// fetchGitHubToken answers with a read-only token of the GitHub App installation run's
// repository is linked through, as git's Basic credential.
func (a *CredentialsAPI) fetchGitHubToken(w http.ResponseWriter, r *http.Request, run sandbox.RunRecord, refuse func(int, string)) {
	if a.GitHubToken == nil {
		refuse(http.StatusNotFound, "this gavel has no GitHub App, so its runs get no GitHub token")
		return
	}
	if run.Spec.RepoID == uuid.Nil {
		refuse(http.StatusNotFound, fmt.Sprintf("run %s runs no repository, so it gets no GitHub token", run.ID))
		return
	}
	repo, err := sandbox.LoadRepo(r.Context(), a.DB, run.Org, run.Spec.RepoID)
	if errors.Is(err, sandbox.ErrRepoNotFound) {
		refuse(http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		logger.Errorf("credential fetch for run %s: %v", run.ID, err)
		writeCIError(w, http.StatusInternalServerError, "could not read the run's repository")
		return
	}
	if repo.Source != "github" || repo.InstallationID == 0 {
		refuse(http.StatusNotFound, fmt.Sprintf("repository %s was pushed to gavel, not linked from GitHub, so its runs get no GitHub token", repo.Name))
		return
	}
	token, err := a.GitHubToken(r.Context(), repo.InstallationID)
	if err != nil {
		logger.Errorf("credential fetch for run %s: %v", run.ID, err)
		writeCIError(w, http.StatusBadGateway, err.Error())
		return
	}
	logger.Infof("credential fetch for run %s: a read-only token of %s's GitHub App installation %d", run.ID, repo.Name, repo.InstallationID)
	writeJSON(w, map[string]string{"value": sandbox.GitHubCredentialValue(token)})
}
