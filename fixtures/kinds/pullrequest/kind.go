// Package pullrequest implements the pull_request fixture step.
package pullrequest

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/flanksource/clicky/task"
	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/internal/prmutation"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/pr/readiness"
)

//go:embed schema.json
var schema json.RawMessage

type client interface {
	Status(context.Context, int, model.StatusOptions) (*model.StatusSnapshot, error)
	ResolveThread(context.Context, int, string) error
}
type Kind struct {
	resolve func(provider.Options, string) (client, int, error)
}

func init() { fixtures.RegisterKind(Kind{}) }

func (Kind) Name() string            { return "pull_request" }
func (Kind) Icon() string            { return "git-merge" }
func (Kind) Schema() json.RawMessage { return schema }

type config struct {
	Action    string           `json:"action"`
	URL       string           `json:"url"`
	HeadSHA   string           `json:"headSha"`
	Files     []string         `json:"files"`
	Message   string           `json:"message"`
	Rebase    bool             `json:"rebase"`
	Threads   []string         `json:"threads"`
	Readiness readiness.Policy `json:"readiness"`
}

// WithMutations authorizes publication for this local invocation only.
// This capability cannot be supplied by a fixture or sent to a remote worker.
func WithMutations(ctx context.Context) context.Context {
	return prmutation.Authorize(ctx)
}

func (k Kind) PrepareSteps(steps []fixtures.StepSpec) error {
	for _, s := range steps {
		if s.Kind != k.Name() {
			continue
		}
		var action struct {
			Action string `json:"action"`
		}
		if err := json.Unmarshal(s.Config, &action); err != nil {
			return err
		}
		if err := checkPolicy(s, action.Action); err != nil {
			return err
		}
	}
	return nil
}

func checkPolicy(s fixtures.StepSpec, action string) error {
	if action == "" || action == "status" {
		return nil
	}
	if s.Wait != nil || s.Retry != nil || s.Defaults != nil && s.Defaults.Retry != nil || s.Foreach != "" {
		return fmt.Errorf("pull_request %s cannot use wait, retry or foreach", action)
	}
	return nil
}

func (k Kind) Execute(ctx context.Context, step *fixtures.StepContext) (fixtures.StepOutcome, error) {
	if err := fixtures.ValidateKindConfig(k, step.Spec.Config); err != nil {
		return fixtures.StepOutcome{}, err
	}
	cfg, err := fixtures.KindConfig[config](step)
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	if cfg.Action == "" {
		cfg.Action = "status"
	}
	if cfg.Action != "status" && !prmutation.Allowed(ctx) {
		return fixtures.StepOutcome{}, fmt.Errorf("pull_request %s requires host authorization (--allow-pr-mutations)", cfg.Action)
	}
	if err := checkPolicy(step.Spec, cfg.Action); err != nil {
		return fixtures.StepOutcome{}, err
	}
	if cfg.Action == "commit" {
		result, err := commitFiles(ctx, step.WorkDir, cfg)
		return outcome(result, err)
	}
	req, err := k.request(ctx, step.WorkDir, cfg)
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	if cfg.Action == "status" && step.Spec.Wait != nil {
		return fixtures.StepOutcome{Result: fixtures.FixtureResult{Status: task.StatusPASS}, Handle: req}, nil
	}
	switch cfg.Action {
	case "status":
		return outcome(req.status(ctx))
	case "resolve":
		return outcome(req.resolveThreads(ctx))
	case "push":
		return outcome(req.push(ctx))
	default:
		return fixtures.StepOutcome{}, fmt.Errorf("invalid action %q", cfg.Action)
	}
}

type request struct {
	config
	client client
	number int
	dir    string
}

func (k Kind) request(ctx context.Context, dir string, cfg config) (*request, error) {
	u, err := url.Parse(cfg.URL)
	if err != nil || u.User != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.RawQuery != "" || u.Fragment != "" {
		return nil, fmt.Errorf("expected a canonical PR URL without credentials, query or fragment")
	}
	opts := provider.Options{Context: ctx, WorkDir: dir}
	r := &request{config: cfg, dir: dir}
	if k.resolve != nil {
		r.client, r.number, err = k.resolve(opts, cfg.URL)
	} else {
		r.client, r.number, err = provider.ResolveURL(opts, cfg.URL)
	}
	if err != nil {
		return nil, err
	}
	if r.number <= 0 {
		return nil, fmt.Errorf("invalid pull request number")
	}
	return r, nil
}

func (r *request) snapshot(ctx context.Context) (*model.StatusSnapshot, error) {
	s, err := r.client.Status(ctx, r.number, model.StatusOptions{Threads: true})
	if err != nil {
		return nil, err
	}
	if s == nil || s.PR == nil || s.PR.Number != r.number || !strings.EqualFold(strings.TrimSuffix(s.PR.URL, "/"), strings.TrimSuffix(r.URL, "/")) {
		return nil, fmt.Errorf("provider response does not match %s", r.URL)
	}
	return s, nil
}

func (Kind) Observe(ctx context.Context, _ *fixtures.StepContext, handle any) (map[string]any, error) {
	req, ok := handle.(*request)
	if !ok || req.Action != "status" {
		return nil, fmt.Errorf("only status can be observed")
	}
	result, err := outcome(req.status(ctx))
	return result.Outputs, err
}

func (Kind) FailureCause(outputs map[string]any) string {
	pr, _ := outputs["pr"].(map[string]any)
	reasons, _ := pr["reasons"].([]any)
	return strings.Trim(fmt.Sprint(reasons), "[]")
}

func outcome(value any, err error) (fixtures.StepOutcome, error) {
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	plain, err := fixtures.PlainValue(value)
	if err != nil {
		return fixtures.StepOutcome{}, err
	}
	return fixtures.StepOutcome{Result: fixtures.FixtureResult{Status: task.StatusPASS}, Outputs: plain.(map[string]any)}, nil
}
