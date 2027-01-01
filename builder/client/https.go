package client

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	dialTimeout = 15 * time.Second
	// answerTimeout bounds the wait for an answer to begin. A canceled job or released workspace first has to end.
	answerTimeout = 2 * time.Minute
	maxRefusal    = 64 << 10
)

var (
	errNoAnswer = fmt.Errorf("%w: it did not answer within %s", ErrUnreachable, answerTimeout)
	errSilent   = fmt.Errorf("%w: it fell silent in the middle of an answer", ErrUnreachable)
)

// api is the HTTPS transport.
type api struct {
	base      *url.URL
	host      hostKeys
	ssh       SSHOptions
	transport *http.Transport
	tokens    tokens
	// life ends with Close.
	life context.Context
	end  context.CancelFunc
}

var _ Client = (*api)(nil)

// DialAPI logs in to a builder's HTTPS API. Many calls and jobs can share the client, whose jobs go on without it.
// Close it once every call has returned.
func DialAPI(ctx context.Context, options APIOptions) (Client, error) {
	base, err := options.base()
	if err != nil {
		return nil, err
	}
	listener, err := options.SSH.listener()
	if err != nil {
		return nil, err
	}
	host, err := loadHostKeys(options.SSH, listener.address())
	if err != nil {
		return nil, err
	}
	a := &api{base: base, host: host, ssh: options.SSH}
	a.life, a.end = context.WithCancel(context.Background())
	a.tokens.api = a
	a.transport = newTransport(options, host, base.Hostname())
	if _, err := a.tokens.get(ctx, ""); err != nil {
		return nil, errors.Join(err, a.Close())
	}
	return a, nil
}

func newTransport(options APIOptions, host hostKeys, hostname string) *http.Transport {
	silence := options.SSH.maxSilence()
	sshHost, _, err := net.SplitHostPort(host.address)
	direct := err == nil && len(host.keys) > 0 && strings.EqualFold(sshHost, hostname) && options.Roots == nil
	config := &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: options.Roots, InsecureSkipVerify: direct}
	if direct {
		// The builder generates a certificate without DNS names from its SSH host key.
		config.VerifyConnection = func(state tls.ConnectionState) error {
			return host.verifyTLS(state, hostname)
		}
	}
	return &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		DialContext:         (&net.Dialer{Timeout: dialTimeout, KeepAlive: dialTimeout}).DialContext,
		TLSHandshakeTimeout: dialTimeout,
		ForceAttemptHTTP2:   true,
		HTTP2:               &http.HTTP2Config{SendPingTimeout: silence, PingTimeout: silence},
		IdleConnTimeout:     90 * time.Second,
		// A proxy that compresses a stream also holds it back.
		DisableCompression: true,
		TLSClientConfig:    config,
	}
}

func (a *api) Close() error {
	a.end()
	a.transport.CloseIdleConnections()
	return nil
}

// exchange sends a request as it is. Its error says whether the builder is out of reach, another one, or neither.
func (a *api) exchange(r *http.Request) (*http.Response, error) {
	response, err := a.transport.RoundTrip(r)
	if err != nil {
		return nil, lost(r.Context(), err)
	}
	return response, nil
}

// lost classifies what ended an exchange.
func lost(ctx context.Context, err error) error {
	var certificateError *tls.CertificateVerificationError
	switch cause := context.Cause(ctx); {
	case errors.Is(cause, ErrUnreachable):
		return cause
	case ctx.Err() != nil:
		return ctx.Err()
	case errors.Is(err, ErrHostKey):
		return err
	case errors.As(err, &certificateError):
		return fmt.Errorf("%w: %w", ErrHostKey, err)
	}
	return fmt.Errorf("%w: %w", ErrUnreachable, err)
}

// RoundTrip sends a request with a token, and once more with a new one if the API no longer knows it.
func (a *api) RoundTrip(r *http.Request) (*http.Response, error) {
	token, err := a.tokens.get(r.Context(), "")
	if err != nil {
		return nil, errors.Join(err, closeBody(r))
	}
	response, err := a.exchange(authorized(r, token))
	if err != nil || !expired(response) || r.Body != nil && r.Body != http.NoBody && r.GetBody == nil {
		return response, err
	}
	if err := response.Body.Close(); err != nil {
		return nil, lost(r.Context(), err)
	}
	if token, err = a.tokens.get(r.Context(), token); err != nil {
		return nil, err
	}
	again := authorized(r, token)
	if r.GetBody != nil {
		if again.Body, err = r.GetBody(); err != nil {
			return nil, err
		}
	}
	return a.exchange(again)
}

func closeBody(r *http.Request) error {
	if r.Body == nil {
		return nil
	}
	return r.Body.Close()
}

func authorized(r *http.Request, token string) *http.Request {
	out := *r
	out.Header = maps.Clone(r.Header)
	if out.Header == nil {
		out.Header = http.Header{}
	}
	out.Header.Set("Authorization", "Bearer "+token)
	return &out
}

// expired tells the API's own 401 from one of a job's web server.
func expired(response *http.Response) bool {
	// Only JSON is short enough to wait for.
	if response.StatusCode != http.StatusUnauthorized || !strings.HasPrefix(response.Header.Get("Content-Type"), "application/json") {
		return false
	}
	start, err := io.ReadAll(io.LimitReader(response.Body, maxRefusal))
	rest := io.MultiReader(bytes.NewReader(start), response.Body)
	if err != nil {
		rest = io.MultiReader(bytes.NewReader(start), failingReader{err})
	}
	response.Body = struct {
		io.Reader
		io.Closer
	}{rest, response.Body}
	var refused Failure
	return json.Unmarshal(start, &refused) == nil && refused.Code == CodeUnauthorized
}

type failingReader struct{ error }

func (f failingReader) Read([]byte) (int, error) { return 0, f.error }

// request is one call of the API.
type request struct {
	method, path string
	in           any
	header       http.Header
}

func (a *api) newRequest(ctx context.Context, in request) (*http.Request, error) {
	var body io.Reader
	if in.in != nil {
		var data bytes.Buffer
		encoder := json.NewEncoder(&data)
		// Otherwise a job's input would arrive longer than it is, and with other bytes.
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(in.in); err != nil {
			return nil, fmt.Errorf("encode a request for the builder: %w", err)
		}
		body = bytes.NewReader(data.Bytes())
	}
	r, err := http.NewRequestWithContext(ctx, in.method, a.base.String()+in.path, body)
	if err != nil {
		return nil, err
	}
	maps.Copy(r.Header, in.header)
	r.Header.Set("Content-Type", "application/json")
	return r, nil
}

// answer is a response that was not refused. Reading it fails with ErrUnreachable once the builder falls silent.
type answer struct {
	*http.Response
	ctx     context.Context
	stop    context.CancelCauseFunc
	silence time.Duration
}

func (a answer) Read(p []byte) (int, error) {
	// HTTP/2 finds a dead connection by itself. This is for HTTP/1.1, and for a proxy that is still there without the
	// builder.
	timer := time.AfterFunc(3*a.silence, func() { a.stop(errSilent) })
	defer timer.Stop()
	n, err := a.Body.Read(p)
	if err != nil && !errors.Is(err, io.EOF) {
		err = lost(a.ctx, err)
	}
	return n, err
}

// Close ends the exchange, whether or not all of it was read.
func (a answer) Close() {
	a.stop(nil)
	_ = a.Body.Close()
}

// send makes a call through round, which is exchange or RoundTrip.
func (a *api) send(ctx context.Context, in request, round func(*http.Request) (*http.Response, error)) (answer, error) {
	ctx, stop := context.WithCancelCause(ctx)
	r, err := a.newRequest(ctx, in)
	if err != nil {
		stop(nil)
		return answer{}, err
	}
	timer := time.AfterFunc(answerTimeout, func() { stop(errNoAnswer) })
	response, err := round(r)
	timer.Stop()
	if err != nil {
		stop(nil)
		return answer{}, err
	}
	out := answer{Response: response, ctx: ctx, stop: stop, silence: a.ssh.maxSilence()}
	if response.StatusCode/100 != 2 {
		defer out.Close()
		return answer{}, refusal(response.Status, response.StatusCode, out)
	}
	return out, nil
}

// refusal is the error in an answer that has one, or in place of one that a proxy sent.
func refusal(status string, code int, body io.Reader) error {
	data, err := io.ReadAll(io.LimitReader(body, maxRefusal))
	if err != nil {
		return err
	}
	var refused Failure
	if json.Unmarshal(data, &refused) == nil && refused.Code != "" {
		return refused
	}
	switch code {
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return fmt.Errorf("%w: a proxy in front of it answered %s", ErrUnreachable, status)
	}
	return fmt.Errorf("the builder's API answered %s without saying why, check the runner's api setting", status)
}

// call decodes the JSON that a request is answered with.
func (a *api) call(ctx context.Context, in request, out any) error {
	answer, err := a.send(ctx, in, a.RoundTrip)
	if err != nil {
		return err
	}
	defer answer.Close()
	return decode(answer, out)
}

// public makes a call without a token.
func (a *api) public(ctx context.Context, path string, in, out any) (http.Header, error) {
	answer, err := a.send(ctx, request{method: http.MethodPost, path: path, in: in}, a.exchange)
	if err != nil {
		return nil, err
	}
	defer answer.Close()
	return answer.Header, decode(answer, out)
}

func decode(answer answer, out any) error {
	if out == nil {
		return nil
	}
	err := json.NewDecoder(answer).Decode(out)
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return fmt.Errorf("%w: its answer broke off", ErrUnreachable)
	}
	if err != nil && !errors.Is(err, ErrUnreachable) && answer.ctx.Err() == nil {
		return fmt.Errorf("decode the builder's answer: %w", err)
	}
	return err
}
