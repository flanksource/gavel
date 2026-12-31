package github

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/flanksource/clicky/cache/limit"
	"github.com/flanksource/gavel/github/activity"
	"github.com/flanksource/gavel/github/resource"
	"github.com/flanksource/gavel/tenant"
)

func (o Options) readScope(token string) string {
	org := tenant.Current(o.context()).OrgID
	if o.Cache != nil {
		org = o.Cache.OrgID()
	}
	// Hosted callers resolve the installation's current repository grants before
	// every read. Rotating its short-lived token does not change that principal.
	if id := o.InstallationID(); id > 0 {
		principal := fmt.Sprintf("%s\x00\x00installation:%d", githubAPIBase(), id)
		return fmt.Sprintf("%s:%x:", org, sha256.Sum256([]byte(principal)))
	}
	// Use the GitHub bearer token as the MAC key for a stable, opaque cache namespace.
	mac := hmac.New(sha256.New, []byte(token))
	fmt.Fprintf(mac, "gavel:github:reads:%s:%s", org, githubAPIBase())
	return fmt.Sprintf("%s:%x:", org, mac.Sum(nil))
}

var readClient = http.Client{
	Transport: limited,
	Timeout:   2 * time.Minute,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return errors.New("too many GitHub redirects")
		}
		origin := via[0].URL
		if origin.Scheme != req.URL.Scheme || origin.Host != req.URL.Host {
			req.Header.Del("Authorization")
		}
		return nil
	},
}

type restStatusError struct {
	status      int
	path        string
	message     string
	retryAt     time.Time
	rateLimited bool
}

func (e *restStatusError) Error() string {
	if e.rateLimited {
		// GitHub's message names each request, so it would make every refusal
		// look like a new problem.
		return fmt.Sprintf("GET %s: status %d: GitHub rate limit reached", e.path, e.status)
	}
	return fmt.Sprintf("GET %s: status %d: %s", e.path, e.status, e.message)
}

func transientRESTError(err error) string {
	if errors.Is(err, context.Canceled) {
		return ""
	}
	if blocked, ok := errors.AsType[*limit.ErrBlocked](err); ok {
		return blocked.Error()
	}
	if e, ok := errors.AsType[*restStatusError](err); ok {
		if e.rateLimited {
			return fmt.Sprintf("GitHub rate limited this request (status %d)", e.status)
		}
		if e.status >= 500 {
			return fmt.Sprintf("GitHub returned status %d", e.status)
		}
	}
	if _, ok := errors.AsType[net.Error](err); ok || errors.Is(err, io.ErrUnexpectedEOF) {
		return err.Error()
	}
	return ""
}

func restGet(ctx resource.LoadContext, token, path, accept string) ([]byte, error) {
	var body bytes.Buffer
	if err := streamREST(ctx, token, path, accept, &body); err != nil {
		return nil, err
	}
	return body.Bytes(), nil
}

func streamREST(ctx resource.LoadContext, token, path, accept string, dst io.Writer) error {
	_, err := readREST(ctx, restRequest{token: token, path: path, accept: accept}, func(src io.Reader) (int64, error) {
		return io.Copy(dst, src)
	})
	return err
}

type restRequest struct {
	token, path, accept string
	// etag asks for the body only if it changed; see errNotModified.
	etag string
}

var errNotModified = errors.New("not modified")

// validated is a response body and the validator GitHub gave it.
type validated struct {
	ETag string          `json:"etag"`
	Body json.RawMessage `json:"body"`
}

// restRevalidate reads path, sending the validator of the body last read under
// req. GitHub does not count an unchanged answer against the rate limit.
func restRevalidate(ctx resource.LoadContext, req resource.Request, token, path string) ([]byte, error) {
	held, _, err := resource.Peek[validated](ctx, req)
	if err != nil {
		return nil, err
	}
	var body bytes.Buffer
	etag, err := readREST(ctx, restRequest{token: token, path: path, etag: held.ETag}, func(src io.Reader) (int64, error) {
		return io.Copy(&body, src)
	})
	if errors.Is(err, errNotModified) {
		return held.Body, nil
	}
	if err != nil {
		return nil, err
	}
	if etag == "" || !json.Valid(body.Bytes()) {
		return body.Bytes(), nil
	}
	return body.Bytes(), resource.Put(ctx, req, validated{ETag: etag, Body: body.Bytes()})
}

// readREST returns the response's ETag.
func readREST(ctx resource.LoadContext, read restRequest, consume func(io.Reader) (int64, error)) (etag string, err error) {
	start := time.Now()
	path, accept := read.path, read.accept
	entry := activity.Entry{Method: http.MethodGet, URL: path, Kind: activity.KindREST}
	defer func() {
		entry.Duration = time.Since(start)
		if err != nil && !errors.Is(err, errNotModified) {
			if entry.StatusCode >= 400 {
				entry.Error = http.StatusText(entry.StatusCode)
			}
			if entry.Error == "" {
				entry.Error = "GitHub read failed"
			}
		}
		activity.Shared().Record(entry)
	}()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, githubAPIBase()+path, nil)
	if err != nil {
		return "", err
	}
	if accept == "" {
		accept = "application/vnd.github+json"
	}
	req.Header.Set("Authorization", "Bearer "+read.token)
	req.Header.Set("Accept", accept)
	if read.etag != "" {
		req.Header.Set("If-None-Match", read.etag)
	}
	resp, err := readClient.Do(req)
	if err != nil {
		// Redirect locations can include signed download credentials.
		if e, ok := errors.AsType[*url.Error](err); ok {
			e.URL = path
		}
		return "", fmt.Errorf("GET %s: %w", path, err)
	}
	defer resp.Body.Close()
	entry.StatusCode = resp.StatusCode
	if resp.StatusCode == http.StatusNotModified && read.etag != "" {
		entry.FromCache = true
		return read.etag, errNotModified
	}
	if resp.StatusCode != http.StatusOK {
		message, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if err != nil {
			return "", fmt.Errorf("read error response %s: %w", path, err)
		}
		rateLimited := resp.StatusCode == http.StatusTooManyRequests ||
			(resp.StatusCode == http.StatusForbidden && (resp.Header.Get("X-RateLimit-Remaining") == "0" ||
				resp.Header.Get("Retry-After") != "" || strings.Contains(strings.ToLower(string(message)), "secondary rate limit")))
		return "", &restStatusError{status: resp.StatusCode, path: path, message: string(message), rateLimited: rateLimited, retryAt: retryDeadline(ctx, resp, rateLimited)}
	}
	size, err := consume(resp.Body)
	entry.SizeBytes = int(size)
	return resp.Header.Get("ETag"), err
}
