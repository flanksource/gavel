// `gavel ci upload`: sends a results file from a GitHub Actions, GitLab CI or Azure Pipelines job to
// a hosted gavel, authenticated by the job's own credential for that server.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/flanksource/gavel/snapshots"
	"github.com/spf13/cobra"
)

func init() {
	ciCmd := &cobra.Command{Use: "ci", Short: "Work with a hosted gavel from CI"}
	var server, file, run string
	upload := &cobra.Command{
		Use:   "upload",
		Short: "Upload a gavel results file from GitHub Actions, GitLab CI or Azure Pipelines to a hosted gavel",
		Long: "Upload a gavel results file (gavel test --json-file) from a CI job, authenticated by the job's own " +
			"credential. GitHub Actions: its OIDC token, so the workflow needs permissions: id-token: write, and the " +
			"repository must be linked through the gavel GitHub App. GitLab CI: the ID token the job declares as " +
			"id_tokens: GAVEL_ID_TOKEN: aud: <server>, for a project a gitlab connection syncs. Azure Pipelines: " +
			"the job's access token, mapped as SYSTEM_ACCESSTOKEN: $(System.AccessToken), for a build of a " +
			"repository an azure_devops connection syncs.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if server == "" || file == "" {
				return errors.New("--server and --file are required")
			}
			ctx, cancel := context.WithTimeout(cmd.Context(), 2*time.Minute)
			defer cancel()
			client := &http.Client{Timeout: time.Minute}
			credential, err := requestCICredential(ctx, client, os.Getenv, strings.TrimRight(server, "/"))
			if err != nil {
				return err
			}
			data, err := snapshots.ReadFile(file)
			if err != nil {
				return fmt.Errorf("read the results: %w", err)
			}
			runID, err := sendCIResults(ctx, client, server, credential, run, data)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Uploaded %s as run %s.\n", file, runID)
			if os.Getenv("GITHUB_ACTIONS") == "true" && os.Getenv("GITHUB_OUTPUT") != "" {
				if runID == "" || strings.ContainsAny(runID, "\r\n") {
					return errors.New("invalid hosted run ID")
				}
				return actionOutput("ci_run_id", runID)
			}
			return nil
		},
	}
	upload.Flags().StringVar(&server, "server", "", "The hosted gavel's URL, which is also the GitHub or GitLab token's audience")
	upload.Flags().StringVar(&file, "file", "", "The results JSON to upload")
	upload.Flags().StringVar(&run, "run", "", "Replace this run, the one gavel test streamed to the server while it ran, instead of adding a new run")
	ciCmd.AddCommand(upload, ciCheckCommand(nil))
	rootCmd.AddCommand(ciCmd)
}

// oidcTokenRequestURL is GitHub's token request URL asking for a token with audience.
func oidcTokenRequestURL(requestURL, audience string) (string, error) {
	parsed, err := url.Parse(requestURL)
	if err != nil {
		return "", fmt.Errorf("parse ACTIONS_ID_TOKEN_REQUEST_URL: %w", err)
	}
	query := parsed.Query()
	query.Set("audience", audience)
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

// requestActionsOIDCToken asks GitHub Actions for this job's OIDC token for audience.
func requestActionsOIDCToken(ctx context.Context, client *http.Client, getenv func(string) string, audience string) (string, error) {
	requestURL, requestToken := getenv("ACTIONS_ID_TOKEN_REQUEST_URL"), getenv("ACTIONS_ID_TOKEN_REQUEST_TOKEN")
	if requestURL == "" || requestToken == "" {
		return "", errActionsTokenMissing
	}
	target, err := oidcTokenRequestURL(requestURL, audience)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "bearer "+requestToken)
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request the job's OIDC token: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("request the job's OIDC token: HTTP %d", resp.StatusCode)
	}
	var body struct {
		Value string `json:"value"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || body.Value == "" {
		return "", errors.New("request the job's OIDC token: GitHub returned no token")
	}
	return body.Value, nil
}

// sendCIResults posts data, a results snapshot, to server with credential and returns the stored
// run's ID. With runID it replaces that run instead.
func sendCIResults(ctx context.Context, client *http.Client, server string, credential ciCredential, runID string, data []byte) (string, error) {
	method, target, want := http.MethodPost, strings.TrimRight(server, "/")+"/api/ci/results", http.StatusCreated
	if runID != "" {
		method, target, want = http.MethodPut, target+"/"+url.PathEscape(runID), http.StatusOK
	}
	req, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("upload the results: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+credential.token)
	for key, value := range credential.headers {
		req.Header.Set(key, value)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("upload the results: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != want {
		var failure struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(body, &failure) == nil && failure.Error != "" {
			return "", fmt.Errorf("upload the results: HTTP %d: %s", resp.StatusCode, failure.Error)
		}
		return "", fmt.Errorf("upload the results: HTTP %d", resp.StatusCode)
	}
	var created struct {
		RunID string `json:"runId"`
	}
	if err := json.Unmarshal(body, &created); err != nil {
		return "", fmt.Errorf("upload the results: the server's reply isn't JSON: %w", err)
	}
	return created.RunID, nil
}
