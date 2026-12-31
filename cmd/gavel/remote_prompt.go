package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/flanksource/clicky"

	"github.com/flanksource/gavel/verify"
)

// promptRunner asks for the runner in a schema form prefilled with form over
// the host's detected runtime, the gavel runner image, the default gavel ssh
// port and the current kubeconfig context.
func promptRunner(ctx context.Context, c *runnerConfig, form verify.RunnerForm) (verify.RunnerForm, error) {
	wd, err := os.Getwd()
	if err != nil {
		return verify.RunnerForm{}, err
	}
	detected, err := detectRunnerChoices(ctx, wd)
	if err != nil {
		return verify.RunnerForm{}, err
	}
	form = verify.RunnerForm{Runtime: detected.DefaultRuntime(), Image: verify.DefaultRunnerImage, Port: defaultGavelSSHPort,
		Cluster: detected.CurrentContext}.Merge(form)
	values, err := form.Values()
	if err != nil {
		return verify.RunnerForm{}, err
	}
	schema := verify.RunnerFormSchema(verify.RunnerFormOptions{AskName: c.name == "", Edit: c.edit, Runtimes: detected.Runtimes,
		Clusters: withClusterChoice(detected.Clusters, form.Cluster)})
	answers, err := clicky.PromptForm(ctx, clicky.PromptFormOptions{Title: "Remote runner " + c.name,
		Description: "gavel test and lint offload to it through remote.rules, fixture steps through runsOn; written to " + c.path, Schema: schema, Default: values})
	if errors.Is(err, clicky.ErrPromptCancelled) {
		return verify.RunnerForm{}, errors.New("cancelled: nothing written")
	}
	if err != nil {
		return verify.RunnerForm{}, err
	}
	answered, err := verify.ParseRunnerForm(answers)
	if err != nil {
		return verify.RunnerForm{}, err
	}
	if c.name == "" {
		if c.name = answered.Name; c.name == "" {
			return verify.RunnerForm{}, errors.New("the form returned no runner name")
		}
	}
	answered.Name = ""
	return answered, nil
}

// withClusterChoice keeps a configured cluster the host no longer lists
// selectable, so editing a runner does not drop it.
func withClusterChoice(clusters []verify.RunnerFormChoice, cluster string) []verify.RunnerFormChoice {
	if cluster == "" || len(clusters) == 0 || slices.ContainsFunc(clusters, func(c verify.RunnerFormChoice) bool { return c.Value == cluster }) {
		return clusters
	}
	return append(clusters, verify.RunnerFormChoice{Value: cluster, Label: cluster + " (configured, not found on this host)"})
}

// confirmRunnerWrite shows the YAML the runner is written as and asks before
// writing it.
func confirmRunnerWrite(ctx context.Context, c runnerConfig, r verify.RemoteRunner) error {
	if err := r.Validate(); err != nil {
		return fmt.Errorf("remote runner %s: %w", c.name, err)
	}
	preview, err := verify.RunnerYAML(c.name, r.Masked())
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, clicky.Text("Writes into ").Append(c.path, "font-mono").Append(":").ANSI())
	fmt.Fprint(os.Stderr, preview)
	choice, ok := clicky.PromptSelectCtx(ctx, []string{"Write", "Cancel"}, clicky.PromptSelectOptions[string]{Title: "Write remote runner " + c.name + "?"})
	if !ok || choice != "Write" {
		return errors.New("cancelled: nothing written")
	}
	return nil
}
