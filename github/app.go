// Authenticates as a GitHub App: mints App JWTs, caches installation access tokens,
// and reads an installation's account and repositories.
package github

import (
	"bytes"
	"context"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// installationTokenMargin is how long before expiry a cached installation token is replaced.
const installationTokenMargin = 5 * time.Minute

// App mints GitHub App JWTs and caches installation access tokens. It is safe for concurrent use.
type App struct {
	ID   int64
	Slug string
	Key  *rsa.PrivateKey
	HTTP *http.Client
	now  func() time.Time

	mu     sync.Mutex
	tokens map[tokenScope]cachedToken
}

// tokenScope is what a cached installation token is for: an installation, with all the App's
// permissions or only readOnlyPermissions.
type tokenScope struct {
	installation int64
	readOnly     bool
}

// readOnlyPermissions are a read-only token's: it reads the contents of the installation's
// repositories, which is what cloning or fetching one takes, and nothing else.
var readOnlyPermissions = map[string]string{"contents": "read"}

type cachedToken struct {
	token   string
	expires time.Time
}

// Installation is a GitHub App installation and the account it is installed on.
type Installation struct {
	ID      int64               `json:"id"`
	Account InstallationAccount `json:"account"`
}

// InstallationAccount is the user or organization an installation belongs to.
type InstallationAccount struct {
	Login     string `json:"login"`
	ID        int64  `json:"id"`
	Type      string `json:"type"`
	AvatarURL string `json:"avatar_url,omitempty"`
}

// InstallationRepo is a repository an installation can access.
type InstallationRepo struct {
	ID            int64  `json:"id"`
	FullName      string `json:"full_name"`
	Private       bool   `json:"private"`
	DefaultBranch string `json:"default_branch"`
}

// LoadApp reads the App's PEM private key (PKCS#1 or PKCS#8) from keyPath.
func LoadApp(id int64, slug, keyPath string) (*App, error) {
	if id <= 0 {
		return nil, fmt.Errorf("the GitHub App ID must be a positive number, got %d", id)
	}
	data, err := os.ReadFile(keyPath)
	if err != nil {
		return nil, fmt.Errorf("read the GitHub App private key: %w", err)
	}
	key, err := jwt.ParseRSAPrivateKeyFromPEM(data)
	if err != nil {
		return nil, fmt.Errorf("parse the GitHub App private key %s: %w", keyPath, err)
	}
	return &App{ID: id, Slug: slug, Key: key, HTTP: &http.Client{Timeout: 20 * time.Second}, now: time.Now, tokens: map[tokenScope]cachedToken{}}, nil
}

// InstallationToken returns an access token for installationID, minting a new one when
// the cached token is within installationTokenMargin of expiring. The lock guards only the
// cache, not the call to GitHub, so one slow mint holds up no other installation; two callers
// missing the cache at once may both mint, and GitHub allows that.
func (a *App) InstallationToken(ctx context.Context, installationID int64) (string, error) {
	token, err := a.installationToken(ctx, tokenScope{installation: installationID})
	if err != nil {
		return "", fmt.Errorf("mint a token for GitHub App installation %d: %w", installationID, err)
	}
	return token, nil
}

// ReadOnlyInstallationToken returns an access token for installationID that only reads its
// repositories' contents, cached as InstallationToken caches the installation's own.
func (a *App) ReadOnlyInstallationToken(ctx context.Context, installationID int64) (string, error) {
	token, err := a.installationToken(ctx, tokenScope{installation: installationID, readOnly: true})
	if err != nil {
		return "", fmt.Errorf("mint a read-only token for GitHub App installation %d: %w", installationID, err)
	}
	return token, nil
}

// installationToken is scope's cached token, or a new one once it is within
// installationTokenMargin of expiring.
func (a *App) installationToken(ctx context.Context, scope tokenScope) (string, error) {
	a.mu.Lock()
	cached, ok := a.tokens[scope]
	a.mu.Unlock()
	if ok && a.now().Before(cached.expires.Add(-installationTokenMargin)) {
		return cached.token, nil
	}
	appJWT, err := a.jwt()
	if err != nil {
		return "", err
	}
	var asked any
	if scope.readOnly {
		asked = map[string]any{"permissions": readOnlyPermissions}
	}
	var minted struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	path := fmt.Sprintf("/app/installations/%d/access_tokens", scope.installation)
	if err := a.send(ctx, http.MethodPost, path, appJWT, asked, &minted); err != nil {
		return "", err
	}
	if minted.Token == "" {
		return "", errors.New("GitHub returned no token")
	}
	a.mu.Lock()
	a.tokens[scope] = cachedToken{token: minted.Token, expires: minted.ExpiresAt}
	a.mu.Unlock()
	return minted.Token, nil
}

// Installation reads installationID's account.
func (a *App) Installation(ctx context.Context, installationID int64) (Installation, error) {
	appJWT, err := a.jwt()
	if err != nil {
		return Installation{}, err
	}
	var installation Installation
	if err := a.call(ctx, http.MethodGet, fmt.Sprintf("/app/installations/%d", installationID), appJWT, &installation); err != nil {
		return Installation{}, fmt.Errorf("read GitHub App installation %d: %w", installationID, err)
	}
	return installation, nil
}

// InstallationRepos lists every repository installationID can access, page by page.
func (a *App) InstallationRepos(ctx context.Context, installationID int64) ([]InstallationRepo, error) {
	token, err := a.InstallationToken(ctx, installationID)
	if err != nil {
		return nil, err
	}
	var repos []InstallationRepo
	for page := 1; ; page++ {
		var body struct {
			TotalCount   int                `json:"total_count"`
			Repositories []InstallationRepo `json:"repositories"`
		}
		path := "/installation/repositories?per_page=100&page=" + strconv.Itoa(page)
		if err := a.call(ctx, http.MethodGet, path, token, &body); err != nil {
			return nil, fmt.Errorf("list the repositories of GitHub App installation %d: %w", installationID, err)
		}
		repos = append(repos, body.Repositories...)
		if len(body.Repositories) == 0 || len(repos) >= body.TotalCount {
			return repos, nil
		}
	}
}

// AppInstallation is one of the App's installations, with when it was made and suspended.
type AppInstallation struct {
	Installation
	CreatedAt   time.Time  `json:"created_at"`
	SuspendedAt *time.Time `json:"suspended_at"`
}

// Installations lists every installation of the App, page by page.
func (a *App) Installations(ctx context.Context) ([]AppInstallation, error) {
	appJWT, err := a.jwt()
	if err != nil {
		return nil, err
	}
	var installations []AppInstallation
	for page := 1; ; page++ {
		var body []AppInstallation
		if err := a.call(ctx, http.MethodGet, "/app/installations?per_page=100&page="+strconv.Itoa(page), appJWT, &body); err != nil {
			return nil, fmt.Errorf("list the GitHub App's installations: %w", err)
		}
		installations = append(installations, body...)
		if len(body) < 100 {
			return installations, nil
		}
	}
}

// InstallationRateLimit reads installationID's core REST API rate limit. Reading it does
// not count against the limit.
func (a *App) InstallationRateLimit(ctx context.Context, installationID int64) (RateLimit, error) {
	token, err := a.InstallationToken(ctx, installationID)
	if err != nil {
		return RateLimit{}, err
	}
	var body struct {
		Resources struct {
			Core RateLimit `json:"core"`
		} `json:"resources"`
	}
	if err := a.call(ctx, http.MethodGet, "/rate_limit", token, &body); err != nil {
		return RateLimit{}, fmt.Errorf("read the rate limit of GitHub App installation %d: %w", installationID, err)
	}
	limit := body.Resources.Core
	limit.Resource = "core"
	return limit, nil
}

// UserInstallations lists this App's installations that userToken (a GitHub App user
// token, e.g. from Clerk) can access, page by page.
func (a *App) UserInstallations(ctx context.Context, userToken string) ([]Installation, error) {
	var installations []Installation
	seen := 0
	for page := 1; ; page++ {
		var body struct {
			TotalCount    int `json:"total_count"`
			Installations []struct {
				Installation
				AppID int64 `json:"app_id"`
			} `json:"installations"`
		}
		if err := a.call(ctx, http.MethodGet, "/user/installations?per_page=100&page="+strconv.Itoa(page), userToken, &body); err != nil {
			return nil, fmt.Errorf("list the user's GitHub App installations: %w", err)
		}
		for _, installation := range body.Installations {
			if installation.AppID == a.ID {
				installations = append(installations, installation.Installation)
			}
		}
		seen += len(body.Installations)
		if len(body.Installations) == 0 || seen >= body.TotalCount {
			return installations, nil
		}
	}
}

// jwt mints an App JWT: issued a minute in the past for clock skew, valid nine minutes.
func (a *App) jwt() (string, error) {
	now := a.now()
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.RegisteredClaims{
		Issuer:    strconv.FormatInt(a.ID, 10),
		IssuedAt:  jwt.NewNumericDate(now.Add(-time.Minute)),
		ExpiresAt: jwt.NewNumericDate(now.Add(9 * time.Minute)),
	})
	signed, err := token.SignedString(a.Key)
	if err != nil {
		return "", fmt.Errorf("sign the GitHub App JWT: %w", err)
	}
	return signed, nil
}

// call sends an authenticated request to the GitHub API and decodes a 2xx response.
func (a *App) call(ctx context.Context, method, path, bearer string, output any) error {
	return a.send(ctx, method, path, bearer, nil, output)
}

// send is call with input, when not nil, as the request's JSON body.
func (a *App) send(ctx context.Context, method, path, bearer string, input, output any) error {
	return callAPI(ctx, a.HTTP, method, path, bearer, input, output)
}

// callAPI sends an authenticated request to the GitHub API with client, with input, when not nil,
// as its JSON body, and decodes a 2xx response. Errors carry GitHub's message, never the credential.
func callAPI(ctx context.Context, client *http.Client, method, path, bearer string, input, output any) error {
	var request io.Reader
	if input != nil {
		encoded, err := json.Marshal(input)
		if err != nil {
			return fmt.Errorf("encode the request to GitHub: %w", err)
		}
		request = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, githubAPIBase()+path, request)
	if err != nil {
		return err
	}
	if input != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Authorization", "Bearer "+bearer)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("cannot reach GitHub: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return fmt.Errorf("read GitHub's response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		var failure struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(body, &failure) == nil && failure.Message != "" {
			return fmt.Errorf("HTTP %d: %s", resp.StatusCode, failure.Message)
		}
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if err := json.Unmarshal(body, output); err != nil {
		return errors.New("GitHub returned an invalid response")
	}
	return nil
}
