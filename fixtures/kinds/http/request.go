package http

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/flanksource/commons-db/curl"
	"github.com/flanksource/commons/logger"
	"golang.org/x/oauth2"

	"github.com/flanksource/gavel/fixtures"
)

// request is a step's request, ready to be sent any number of times.
type request struct {
	client  *curl.Client
	request curl.HTTPRequest
	// tokens are the access tokens of a connection's OAuth client, nil without.
	tokens oauth2.TokenSource
	step   *fixtures.StepContext
}

func (r *request) String() string { return r.request.Method + " " + r.request.URL }

func prepare(ctx context.Context, step *fixtures.StepContext, cfg config) (*request, error) {
	client, err := curl.NewClient(curl.Options{AllowLocalFiles: true})
	if err != nil {
		return nil, err
	}
	body, isJSON, err := requestBody(cfg.Body)
	if err != nil {
		return nil, err
	}
	r := &request{client: client, step: step, request: curl.HTTPRequest{
		URL: cfg.URL, Method: method(cfg.Method, body), Headers: map[string]string{}, Body: body, Username: cfg.Username, Password: cfg.Password,
		Auth: cfg.Curl.Auth, Connection: cfg.Curl.Connection, DNS: cfg.Curl.DNS, HTTP: valueOr(cfg.Curl.HTTP), Proxy: valueOr(cfg.Curl.Proxy),
		TLS: valueOr(cfg.Curl.TLS), Transfer: valueOr(cfg.Curl.Transfer),
	}}
	for name, value := range cfg.Headers {
		r.request.Headers[http.CanonicalHeaderKey(name)] = value
	}
	if isJSON && r.request.Headers["Content-Type"] == "" {
		r.request.Headers["Content-Type"] = "application/json"
	}
	step.Scope.AddSecrets(cfg.credentials()...)
	sendsHeaders := false
	if cfg.Connection != nil && cfg.Connection != "" {
		if sendsHeaders, err = r.connect(ctx, cfg.Connection); err != nil {
			return nil, err
		}
	}
	if err := r.followRedirects(cfg.FollowRedirects, sendsHeaders); err != nil {
		return nil, err
	}
	if r.request.Password != "" {
		// A server that echoes the request shows its login as curl encoded it.
		step.Scope.AddSecrets(base64.StdEncoding.EncodeToString([]byte(r.request.Username + ":" + r.request.Password)))
	}
	r.traced()
	return r, nil
}

func valueOr[T any](options *T) *T {
	if options == nil {
		return new(T)
	}
	return options
}

func method(declared, body string) string {
	switch {
	case declared != "":
		return strings.ToUpper(declared)
	case body != "":
		return http.MethodPost
	}
	return http.MethodGet
}

// requestBody is the body to send: a string as it is, anything else as JSON.
func requestBody(raw json.RawMessage) (body string, isJSON bool, err error) {
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return "", false, nil
	}
	if raw[0] != '"' {
		return string(raw), true, nil
	}
	err = json.Unmarshal(raw, &body)
	return body, false, err
}

// credentials are what the step's own config lets its server in with: a value
// written there, or a template that read it from an earlier step.
func (c config) credentials() []string {
	secrets := []string{c.Password}
	for name, value := range c.Headers {
		if strings.EqualFold(name, "Cookie") || strings.HasSuffix(strings.ToLower(name), "authorization") || logger.IsSensitiveLogKey(name) {
			secrets = append(secrets, value)
			if _, credential, ok := strings.Cut(value, " "); ok {
				secrets = append(secrets, credential)
			}
		}
	}
	raw, err := json.Marshal(c.Curl)
	var groups map[string]map[string]any
	if err != nil || json.Unmarshal(raw, &groups) != nil {
		return secrets
	}
	for _, option := range curl.Catalog() {
		if value, ok := groups[option.Group][option.Field].(string); ok && option.Secret {
			secrets = append(secrets, value)
			if _, password, ok := strings.Cut(value, ":"); ok {
				secrets = append(secrets, password)
			}
		}
	}
	return secrets
}

// followRedirects has curl follow redirects unless declared otherwise. curl
// keeps a login from another host, but not a header it does not know for one.
func (r *request) followRedirects(declared *bool, sendsHeaders bool) error {
	if r.request.HTTP.Location != nil {
		if declared != nil {
			return errors.New("followRedirects and curl.http.location set the same option")
		}
		declared = r.request.HTTP.Location
	}
	if sendsHeaders && declared != nil && *declared {
		return errors.New("followRedirects: the connection's headers would be sent to wherever it redirects")
	}
	follow := !sendsHeaders
	if declared != nil {
		follow = *declared
	}
	r.request.HTTP.Location = &follow
	return nil
}

// traced sends the request the way the step's processes would be: a trace of
// the fixture sets its proxy and certificates in their environment, which curl
// does not have, since it starts from gavel's own.
func (r *request) traced() {
	env := r.step.ChildEnv()
	first := func(names ...string) string {
		for _, name := range names {
			if value := env[name]; value != "" && value != os.Getenv(name) {
				return value
			}
		}
		return ""
	}
	scheme, _, _ := strings.Cut(r.request.URL, ":")
	if r.request.Proxy.Proxy == "" {
		r.request.Proxy.Proxy = first(scheme+"_proxy", strings.ToUpper(scheme)+"_PROXY")
		if r.request.Proxy.Proxy != "" && r.request.Proxy.Noproxy == "" {
			r.request.Proxy.Noproxy = first("no_proxy", "NO_PROXY")
		}
	}
	if r.request.TLS.Cacert == "" {
		r.request.TLS.Cacert = first("CURL_CA_BUNDLE", "SSL_CERT_FILE")
	}
}

func (r *request) send(ctx context.Context) (map[string]any, error) {
	sent := r.request
	if r.tokens != nil {
		token, err := r.tokens.Token()
		if err != nil {
			return nil, fmt.Errorf("get an access token for the connection: %w", err)
		}
		r.step.Scope.AddSecrets(token.AccessToken)
		auth := *valueOr(sent.Auth)
		auth.OAUTH2Bearer = token.AccessToken
		sent.Auth = &auth
	}
	response, err := r.client.HTTP(ctx, sent)
	if err != nil {
		return nil, explained(err)
	}
	r.step.Scope.AddSecrets(cookies(response.Headers)...)
	return responseOutputs(r.request.Method, response)
}

// cookies are the sessions a response opened.
func cookies(headers http.Header) []string {
	var values []string
	for _, cookie := range (&http.Response{Header: headers}).Cookies() {
		if len(cookie.Value) >= 8 {
			values = append(values, cookie.Value)
		}
	}
	return values
}

// failures are curl's exit codes for a server that did not answer, which its
// client reports by number alone.
var failures = map[int]string{
	5: "could not resolve the proxy", 6: "could not resolve the host", 7: "could not connect", 28: "timed out",
	35: "the TLS handshake failed", 47: "too many redirects", 52: "the server sent no response", 56: "the connection was cut off",
	58: "the client certificate could not be used", 60: "the server's certificate is not trusted", 77: "the CA certificates could not be read",
}

func explained(err error) error {
	var exit *curl.ExitError
	if errors.As(err, &exit) && failures[exit.Code] != "" {
		return fmt.Errorf("%s: %w", failures[exit.Code], err)
	}
	return err
}

// beneath is the address of target under base: base itself for none, a path
// joined to it, or an absolute URL as it is when it has base's origin.
func beneath(base *url.URL, target string) (string, error) {
	if target == "" {
		return base.String(), nil
	}
	parsed, err := url.Parse(target)
	if err != nil {
		return "", errors.New("url is not a URL or a path")
	}
	if parsed.Host == "" && parsed.Scheme == "" {
		joined := base.JoinPath(parsed.EscapedPath())
		joined.RawQuery = strings.Trim(base.RawQuery+"&"+parsed.RawQuery, "&")
		return joined.String(), nil
	}
	if !strings.EqualFold(parsed.Scheme, base.Scheme) || !strings.EqualFold(origin(parsed), origin(base)) {
		return "", fmt.Errorf("url is at %s, and the connection's credentials are for %s only: give the path, or drop the connection", parsed.Host, base.Host)
	}
	return target, nil
}

// origin is u's host with its port, the scheme's own when it names none.
func origin(u *url.URL) string {
	port := u.Port()
	if port == "" {
		port = map[string]string{"http": "80", "https": "443"}[strings.ToLower(u.Scheme)]
	}
	return u.Hostname() + ":" + port
}
