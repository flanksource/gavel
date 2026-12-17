package github

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/flanksource/gavel/github/activity"
	"github.com/flanksource/gavel/tenant"
)

func (o Options) readScope(token string) string {
	org := tenant.FromContext(o.context()).OrgID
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
	Timeout: 2 * time.Minute,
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
	rateLimited bool
}

func (e *restStatusError) Error() string {
	return fmt.Sprintf("GET %s: status %d: %s", e.path, e.status, e.message)
}

func transientRESTError(err error) string {
	if errors.Is(err, context.Canceled) {
		return ""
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

func restGet(ctx context.Context, token, path, accept string) ([]byte, error) {
	var body bytes.Buffer
	if err := streamREST(ctx, token, path, accept, &body); err != nil {
		return nil, err
	}
	return body.Bytes(), nil
}

func streamREST(ctx context.Context, token, path, accept string, dst io.Writer) error {
	return readREST(ctx, token, path, accept, func(src io.Reader) (int64, error) {
		return io.Copy(dst, src)
	})
}

func readREST(ctx context.Context, token, path, accept string, consume func(io.Reader) (int64, error)) (err error) {
	start := time.Now()
	entry := activity.Entry{Method: http.MethodGet, URL: path, Kind: activity.KindREST}
	defer func() {
		entry.Duration = time.Since(start)
		if err != nil {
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
		return err
	}
	if accept == "" {
		accept = "application/vnd.github+json"
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", accept)
	resp, err := readClient.Do(req)
	if err != nil {
		// Redirect locations can include signed download credentials.
		if e, ok := errors.AsType[*url.Error](err); ok {
			e.URL = path
		}
		return fmt.Errorf("GET %s: %w", path, err)
	}
	defer resp.Body.Close()
	entry.StatusCode = resp.StatusCode
	if resp.StatusCode != http.StatusOK {
		message, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
		if err != nil {
			return fmt.Errorf("read error response %s: %w", path, err)
		}
		rateLimited := resp.StatusCode == http.StatusTooManyRequests ||
			(resp.StatusCode == http.StatusForbidden && (resp.Header.Get("X-RateLimit-Remaining") == "0" ||
				resp.Header.Get("Retry-After") != "" || strings.Contains(strings.ToLower(string(message)), "secondary rate limit")))
		return &restStatusError{status: resp.StatusCode, path: path, message: string(message), rateLimited: rateLimited}
	}
	size, err := consume(resp.Body)
	entry.SizeBytes = int(size)
	return err
}
