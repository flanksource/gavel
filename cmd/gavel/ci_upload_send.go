// Sends results to a hosted gavel: compressed, and tried again while the server restarts.
package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	// ciUploadAttemptTimeout bounds one attempt. GitHub's runners reach a server on another
	// continent at about 0.5 MB/s.
	ciUploadAttemptTimeout = 2 * time.Minute
	// ciUploadTimeout bounds the whole upload.
	ciUploadTimeout = 10 * time.Minute
)

// ciUploadWaits are the waits between attempts, together longer than a hosted gavel takes to
// restart for a release.
var ciUploadWaits = []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second, 15 * time.Second, 30 * time.Second, 30 * time.Second, 30 * time.Second}

// ciUpload is one results snapshot to send to a hosted gavel from a CI job.
type ciUpload struct {
	Server string
	// RunID is the run to replace; without it the server adds a new one.
	RunID  string
	Data   []byte
	Getenv func(string) string
	Client *http.Client
	Waits  []time.Duration
	// Log is told of each failed attempt that is tried again.
	Log io.Writer
}

// Send uploads the snapshot and returns the stored run's ID, trying again after each of u.Waits
// while the failure is temporary. Each attempt gets its own credential, as GitHub's lasts minutes.
// An attempt that timed out may still have been stored, so without a RunID a retry can add a
// second run.
func (u ciUpload) Send(ctx context.Context) (string, error) {
	server := strings.TrimRight(u.Server, "/")
	for attempt := 0; ; attempt++ {
		credential, err := requestCICredential(ctx, u.Client, u.Getenv, server)
		if err != nil {
			return "", err
		}
		runID, err := sendCIResults(ctx, u.Client, server, credential, u.RunID, u.Data)
		var temporary temporaryUploadError
		if err == nil || !errors.As(err, &temporary) {
			return runID, err
		}
		if ctx.Err() != nil {
			return "", fmt.Errorf("%w: %w", ctx.Err(), err)
		}
		if attempt == len(u.Waits) {
			return "", fmt.Errorf("gave up after %d attempts: %w", attempt+1, err)
		}
		fmt.Fprintf(u.Log, "%v; trying again in %s\n", err, u.Waits[attempt])
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("%w: %w", ctx.Err(), err)
		case <-time.After(u.Waits[attempt]):
		}
	}
}

// temporaryUploadError is a failure to reach the server, or a proxy's answer that it is down.
type temporaryUploadError struct{ error }

func (e temporaryUploadError) Unwrap() error { return e.error }

// sendCIResults posts data, a results snapshot, to server with credential and returns the stored
// run's ID. With runID it replaces that run instead. The body is gzip, unless the server is a
// release too old to read it: that one refuses it without the Accept-Encoding that newer servers
// answer with, and gets the snapshot uncompressed.
func sendCIResults(ctx context.Context, client *http.Client, server string, credential ciCredential, runID string, data []byte) (string, error) {
	var packed bytes.Buffer
	writer := gzip.NewWriter(&packed)
	if _, err := writer.Write(data); err != nil {
		return "", fmt.Errorf("compress the results: %w", err)
	}
	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("compress the results: %w", err)
	}
	request := ciResultsRequest{server: server, credential: credential, runID: runID, encoding: "gzip", body: packed.Bytes()}
	status, header, body, err := request.do(ctx, client)
	if err == nil && status == http.StatusBadRequest && header.Get("Accept-Encoding") == "" {
		request.encoding, request.body = "", data
		status, _, body, err = request.do(ctx, client)
	}
	if err != nil {
		return "", err
	}
	return ciResultsReply(status, body)
}

// ciResultsRequest is one HTTP request that stores a snapshot.
type ciResultsRequest struct {
	server     string
	credential ciCredential
	runID      string
	encoding   string
	body       []byte
}

func (r ciResultsRequest) do(ctx context.Context, client *http.Client) (int, http.Header, []byte, error) {
	method, target := http.MethodPost, strings.TrimRight(r.server, "/")+"/api/ci/results"
	if r.runID != "" {
		method, target = http.MethodPut, target+"/"+url.PathEscape(r.runID)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(r.body))
	if err != nil {
		return 0, nil, nil, fmt.Errorf("upload the results: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+r.credential.token)
	for key, value := range r.credential.headers {
		req.Header.Set(key, value)
	}
	req.Header.Set("Content-Type", "application/json")
	if r.encoding != "" {
		req.Header.Set("Content-Encoding", r.encoding)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, nil, temporaryUploadError{fmt.Errorf("upload the results: %w", err)}
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil && resp.StatusCode < http.StatusBadRequest {
		return 0, nil, nil, temporaryUploadError{fmt.Errorf("upload the results: read the server's reply: %w", err)}
	}
	return resp.StatusCode, resp.Header, body, nil
}

// ciResultsReply is the stored run's ID in the server's reply, or the failure it describes.
func ciResultsReply(status int, body []byte) (string, error) {
	switch status {
	case http.StatusOK, http.StatusCreated:
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return "", temporaryUploadError{fmt.Errorf("upload the results: HTTP %d", status)}
	default:
		var failure struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(body, &failure) == nil && failure.Error != "" {
			return "", fmt.Errorf("upload the results: HTTP %d: %s", status, failure.Error)
		}
		return "", fmt.Errorf("upload the results: HTTP %d", status)
	}
	var stored struct {
		RunID string `json:"runId"`
	}
	if err := json.Unmarshal(body, &stored); err != nil {
		return "", fmt.Errorf("upload the results: the server's reply isn't JSON: %w", err)
	}
	return stored.RunID, nil
}
