// Package http implements the `kind: http` fixture step: one HTTP request, sent
// with the installed curl through commons-db's curl client, whose response is
// the step's outputs.
package http

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/commons-db/curl"

	"github.com/flanksource/gavel/fixtures"
)

func init() { fixtures.RegisterKind(Kind{}) }

// Kind is the `http` fixture step kind.
type Kind struct{}

var _ fixtures.Observer = Kind{}

func (Kind) Name() string            { return "http" }
func (Kind) Icon() string            { return "globe" }
func (Kind) Schema() json.RawMessage { return schema }

// config is an http step's kind-specific config.
type config struct {
	URL             string            `json:"url"`
	Method          string            `json:"method"`
	Headers         map[string]string `json:"headers"`
	Body            json.RawMessage   `json:"body"`
	Username        string            `json:"username"`
	Password        string            `json:"password"`
	Connection      any               `json:"connection"`
	ExpectStatus    statuses          `json:"expectStatus"`
	FollowRedirects *bool             `json:"followRedirects"`
	Curl            options           `json:"curl"`
}

// options are the groups of curl's options a step may set.
type options struct {
	Auth       *curl.AuthOptions       `json:"auth"`
	Connection *curl.ConnectionOptions `json:"connection"`
	DNS        *curl.DNSOptions        `json:"dns"`
	HTTP       *curl.HTTPOptions       `json:"http"`
	Proxy      *curl.ProxyOptions      `json:"proxy"`
	TLS        *curl.TLSOptions        `json:"tls"`
	Transfer   *curl.TransferOptions   `json:"transfer"`
}

// statuses is one status code or a list of them.
type statuses []int

func (s *statuses) UnmarshalJSON(raw []byte) error {
	var one int
	if json.Unmarshal(raw, &one) == nil {
		*s = statuses{one}
		return nil
	}
	return json.Unmarshal(raw, (*[]int)(s))
}

// idempotent are the methods a wait may send again and again.
var idempotent = []string{http.MethodGet, http.MethodHead, http.MethodOptions}

// Execute sends the request. A step that waits is left to Observe: the server it
// waits for may not answer yet, which is no failure.
func (Kind) Execute(ctx context.Context, step *fixtures.StepContext) (fixtures.StepOutcome, error) {
	cfg, err := fixtures.KindConfig[config](step)
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	r, err := prepare(ctx, step, cfg)
	if err != nil {
		return fixtures.StepOutcome{}, fmt.Errorf("http step %s: %w", step.Spec.ID, err)
	}
	step.SetCommand(r.String(), "")
	if step.Spec.Wait != nil {
		if len(cfg.ExpectStatus) > 0 {
			return fixtures.StepOutcome{}, errors.New("expectStatus and wait both judge the response: say it in wait.until, as statusCode == 200")
		}
		if !slices.Contains(idempotent, r.request.Method) {
			return fixtures.StepOutcome{}, fmt.Errorf("a wait would send this %s over and over: wait on a GET, HEAD or OPTIONS step after it", r.request.Method)
		}
		return fixtures.StepOutcome{Result: fixtures.FixtureResult{Status: task.StatusPASS}, Handle: r}, nil
	}
	outputs, err := r.send(ctx)
	if err != nil {
		return fixtures.StepOutcome{Outputs: unanswered(err)}, fmt.Errorf("%s: %w", r, err)
	}
	result := fixtures.FixtureResult{Status: task.StatusPASS, Stdout: outputs["body"].(string)}
	if status := outputs["statusCode"].(int64); !cfg.ExpectStatus.pass(int(status)) {
		result = result.Failf("%s returned %d, want %s%s", r, status, cfg.ExpectStatus, excerpt(result.Stdout))
	}
	return fixtures.StepOutcome{Result: result, Outputs: outputs}, nil
}

// Observe sends the request again. One that got no response is an observation
// with statusCode 0, so that `until` goes on waiting.
func (Kind) Observe(ctx context.Context, _ *fixtures.StepContext, handle any) (map[string]any, error) {
	r, ok := handle.(*request)
	if !ok {
		return nil, fmt.Errorf("http: Observe got a %T handle, want the one Execute returned", handle)
	}
	outputs, err := r.send(ctx)
	if err != nil {
		return unanswered(err), nil
	}
	return outputs, nil
}

// FailureCause is why the last request of a wait got no response.
func (Kind) FailureCause(outputs map[string]any) string {
	cause, _ := outputs["error"].(string)
	return cause
}

func (s statuses) pass(status int) bool {
	if len(s) == 0 {
		return status >= 200 && status < 300
	}
	return slices.Contains(s, status)
}

func (s statuses) String() string {
	if len(s) == 0 {
		return "2xx"
	}
	return strings.Trim(strings.ReplaceAll(fmt.Sprint([]int(s)), " ", " or "), "[]")
}

// unanswered are the outputs of a request without a response.
func unanswered(err error) map[string]any {
	return map[string]any{"statusCode": int64(0), "headers": map[string]any{}, "body": "", "json": nil, "error": err.Error()}
}

// responseOutputs are the response as CEL and templates read it.
func responseOutputs(method string, response *curl.Response) (map[string]any, error) {
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("read the response: %w", err)
	}
	if method == http.MethodHead {
		// curl prints the headers in place of the body a HEAD response cannot have.
		body = nil
	}
	headers := make(map[string]any, len(response.Headers))
	for name, values := range response.Headers {
		headers[strings.ToLower(name)] = strings.Join(values, ", ")
	}
	outputs := map[string]any{
		"statusCode": int64(response.StatusCode), "headers": headers, "body": string(body), "json": nil,
		"url": response.EffectiveURL, "redirects": int64(response.Redirects),
		"timings": map[string]any{
			"dnsMs": milliseconds(response.DNSSeconds), "connectMs": milliseconds(response.ConnectSeconds),
			"tlsMs": milliseconds(response.TLSSeconds), "firstByteMs": milliseconds(response.FirstByteSeconds), "totalMs": milliseconds(response.TotalSeconds),
		},
	}
	if !utf8.Valid(body) {
		outputs["body"], outputs["bodyBase64"] = "", base64.StdEncoding.EncodeToString(body)
	} else if parsed, err := fixtures.PlainJSON(body); err == nil {
		outputs["json"] = parsed
	}
	return outputs, nil
}

func milliseconds(seconds float64) float64 { return float64(int64(seconds*1e6)) / 1e3 }

// maxExcerpt bounds how much of a refused response its error quotes.
const maxExcerpt = 500

func excerpt(body string) string {
	body = strings.TrimSpace(body)
	if body == "" {
		return ""
	}
	if runes := []rune(body); len(runes) > maxExcerpt {
		body = string(runes[:maxExcerpt]) + "…"
	}
	return ": " + body
}
