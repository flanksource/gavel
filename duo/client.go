// Package duo asks a person to approve a request with a Duo Push, through Duo's Auth API v2
// (https://duo.com/docs/authapi).
package duo

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// responseLimit bounds a response body; Duo's are a few hundred bytes.
const responseLimit = 1 << 20

var hostPattern = regexp.MustCompile(`^[a-z0-9-]+(\.[a-z0-9-]+)+$`)

// Client calls the Auth API of one Duo application.
type Client struct {
	Host           string // the application's API hostname, such as api-1234abcd.duosecurity.com
	IntegrationKey string
	SecretKey      string

	// HTTP sends the requests; nil uses http.DefaultClient. Each call is bounded by its context.
	HTTP *http.Client
}

// Validate reports a client that cannot sign a request, or whose host is not a bare hostname.
func (c Client) Validate() error {
	if err := ValidateHost(c.Host); err != nil {
		return err
	}
	if c.IntegrationKey == "" {
		return fmt.Errorf("the Duo integration key is empty")
	}
	if c.SecretKey == "" {
		return fmt.Errorf("the Duo secret key is empty")
	}
	return nil
}

// ValidateHost reports a host that is not a bare hostname.
func ValidateHost(host string) error {
	if !hostPattern.MatchString(strings.ToLower(host)) {
		return fmt.Errorf("duo host %q must be the application's API hostname alone, such as api-1234abcd.duosecurity.com", host)
	}
	return nil
}

// Error is a request Duo refused.
type Error struct {
	Status  int
	Code    int
	Message string
	Detail  string
}

func (e *Error) Error() string {
	message := e.Message
	if e.Detail != "" {
		message += " (" + e.Detail + ")"
	}
	return fmt.Sprintf("duo answered HTTP %d, code %d: %s", e.Status, e.Code, message)
}

// call sends one signed request and decodes the response field of its answer into out.
func (c Client) call(ctx context.Context, method, path string, query url.Values, body map[string]string, out any) error {
	if err := c.Validate(); err != nil {
		return err
	}
	var payload []byte
	if body != nil {
		var err error
		if payload, err = json.Marshal(body); err != nil {
			return fmt.Errorf("encode the Duo request: %w", err)
		}
	}
	target := url.URL{Scheme: "https", Host: c.Host, Path: path, RawQuery: canonicalQuery(query)}
	req, err := http.NewRequestWithContext(ctx, method, target.String(), bytes.NewReader(payload))
	if err != nil {
		return err
	}
	date := time.Now().UTC().Format(time.RFC1123Z)
	req.Header.Set("Date", date)
	req.Header.Set("Authorization", c.authorization(date, method, path, target.RawQuery, payload))
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("call Duo %s: %w", path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, responseLimit))
	if err != nil {
		return fmt.Errorf("read Duo's answer to %s: %w", path, err)
	}
	var envelope struct {
		Stat     string          `json:"stat"`
		Response json.RawMessage `json:"response"`
		Code     int             `json:"code"`
		Message  string          `json:"message"`
		Detail   string          `json:"message_detail"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return fmt.Errorf("duo answered %s with HTTP %d and no JSON", path, resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK || envelope.Stat != "OK" {
		return &Error{Status: resp.StatusCode, Code: envelope.Code, Message: envelope.Message, Detail: envelope.Detail}
	}
	if err := json.Unmarshal(envelope.Response, out); err != nil {
		return fmt.Errorf("decode Duo's answer to %s: %w", path, err)
	}
	return nil
}

// authorization is Duo's version 5 signature: HMAC-SHA512 over the date, method, host, path,
// query, body hash and hash of the X-Duo headers, of which this client sends none.
func (c Client) authorization(date, method, path, query string, body []byte) string {
	canonical := strings.Join([]string{
		date, strings.ToUpper(method), strings.ToLower(c.Host), path, query, sha512Hex(body), sha512Hex(nil),
	}, "\n")
	mac := hmac.New(sha512.New, []byte(c.SecretKey))
	mac.Write([]byte(canonical))
	signature := hex.EncodeToString(mac.Sum(nil))
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(c.IntegrationKey+":"+signature))
}

func sha512Hex(data []byte) string {
	sum := sha512.Sum512(data)
	return hex.EncodeToString(sum[:])
}

// canonicalQuery encodes query sorted by key, with spaces as %20 the way Duo signs them.
func canonicalQuery(query url.Values) string {
	return strings.ReplaceAll(query.Encode(), "+", "%20")
}
