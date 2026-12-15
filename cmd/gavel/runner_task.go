// `gavel runner run-task`, gavel's program in a substrate environment: the environment's side of a
// whole run, with gavel's hooks rebuilt from the run's host data and the run API served to it.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	captainai "github.com/flanksource/captain/pkg/ai"
	captaindriver "github.com/flanksource/captain/pkg/ai/provider"
	"github.com/flanksource/captain/pkg/ai/provider/claudeagent"
	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/promptrun/remoterun"
	"github.com/flanksource/captain/pkg/sandbox/substraterun"
	"github.com/flanksource/gavel/commitauthor"
	"github.com/flanksource/gavel/modelkeys"
	"github.com/flanksource/gavel/pr/provider"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/sandbox/runclient"
	"github.com/flanksource/gavel/todos/lifecycle"
)

type runTaskOptions struct {
	// Dir is the run's directory, holding its task and workspace bundle.
	Dir string
	// Agent is the provider the step's turns go to; nil builds it from the job's model.
	Agent captainai.Provider
}

// Only the single-task runner installs these factories. Let Captain resolve the Claude runtime,
// tools and approvals first, then send the vendor/model verbatim, even for a vendor Captain knows.
func useOpenRouter() {
	api.RegisterProvider(api.RuntimeOf(api.Anthropic, api.ModeAgent), func(cfg api.Config) (api.Provider, error) {
		cfg.Model.Name = strings.TrimPrefix(cfg.Model.Name, modelkeys.OpenRouterModelPrefix)
		cfg.APIURL = os.Getenv("ANTHROPIC_BASE_URL")
		return claudeagent.New(cfg)
	})
	api.RegisterProvider(api.RuntimeOf(api.Anthropic, api.ModeCLI), func(cfg api.Config) (api.Provider, error) {
		cfg.Model.Name = strings.TrimPrefix(cfg.Model.Name, modelkeys.OpenRouterModelPrefix)
		return captaindriver.NewClaudeCLI(cfg), nil
	})
}

// runnerRunTask runs the task in opts.Dir with out and in as its channel to the caller: the
// step's run, with the hooks a local step runs, rebuilt from the run's host data, and the tools
// that run beside them. The run reaches the caller's run API over a host call: the step's PR this
// process reaches itself, and what the run starts, such as a job's `gavel runner exec`, reaches
// it through the run API's socket, which the run's environment names.
func runnerRunTask(ctx context.Context, opts runTaskOptions, out io.Writer, in io.Reader) (err error) {
	// Before the run starts anything, so its agent, git and jobs trust telltale's CA.
	if err := sandbox.TrustTelltale(); err != nil {
		return err
	}
	// The step's PR, if it has one, is reached through the run's caller, which has the credentials
	// the environment never holds.
	defer provider.UseRunAPI(nil)
	stopServing := func() error { return nil }
	defer func() { err = errors.Join(err, stopServing()) }()
	return substraterun.RunTask(ctx, opts.Dir, out, in, func(job remoterun.Job, src string, call remoterun.HostCall) (remoterun.Host, error) {
		provider.UseRunAPI(runclient.OverHostCall(call))
		stop, err := runclient.ServeRun(call)
		if err != nil {
			return remoterun.Host{}, err
		}
		stopServing = stop
		var hooks lifecycle.RunHooks
		if len(job.Host) > 0 {
			if err := json.Unmarshal(job.Host, &hooks); err != nil {
				return remoterun.Host{}, fmt.Errorf("decode gavel's hooks from the run's host data: %w", err)
			}
		}
		if strings.HasPrefix(job.Resolved.Spec.Name, modelkeys.OpenRouterModelPrefix) {
			if os.Getenv("ANTHROPIC_BASE_URL") == "" || os.Getenv("ANTHROPIC_AUTH_TOKEN") == "" {
				return remoterun.Host{}, errors.New("the sandbox has no OpenRouter endpoint or credential")
			}
			useOpenRouter()
		}
		hooks.CommitModel = commitModel(job.Resolved.Spec.Model)
		if err := commitAs(hooks.Author); err != nil {
			return remoterun.Host{}, err
		}
		built, tools, err := hooks.In(job.Root, src).Build()
		if err != nil {
			return remoterun.Host{}, err
		}
		return remoterun.Host{Provider: opts.Agent, Hooks: built, Tools: tools}, nil
	})
}

// commitModel is the selector of the run's own model, which writes the run's commit messages when
// the repository's .gavel.yaml names none: the environment has no saved Captain settings, and the
// organization's key covers the run's model. A commit message needs no reasoning effort.
func commitModel(model api.Model) string {
	if model.Mode == "" {
		return model.Name
	}
	return string(model.Mode) + ":" + model.Name
}

// committer is who commits a hosted run's work: gavel, whoever the commits are by.
var committer = commitauthor.Author{Name: "gavel", Email: "gavel@flanksource.com"}

// commitAs makes every commit this process and what it starts make, gavel's commit hook,
// Captain's squash and the agent's own git, by author, or gavel without one, and committed by
// gavel: the environment's image sets no git identity.
func commitAs(author *commitauthor.Author) error {
	by := committer
	if author != nil {
		by = *author
	}
	for name, value := range map[string]string{
		"GIT_AUTHOR_NAME": by.Name, "GIT_AUTHOR_EMAIL": by.Email,
		"GIT_COMMITTER_NAME": committer.Name, "GIT_COMMITTER_EMAIL": committer.Email,
	} {
		if err := os.Setenv(name, value); err != nil {
			return fmt.Errorf("set the run's git identity %s: %w", name, err)
		}
	}
	return nil
}
