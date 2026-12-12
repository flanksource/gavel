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

// promptTarget asks for the target in a schema form prefilled with form over
// the host's detected runtime, the gavel runner image and the current
// kubeconfig context. A name the form asks for is checked like an argument.
func promptTarget(ctx context.Context, c *targetConfig, force bool, form verify.TargetForm) (verify.TargetForm, error) {
	wd, err := os.Getwd()
	if err != nil {
		return verify.TargetForm{}, err
	}
	detected, err := detectTargetChoices(ctx, wd)
	if err != nil {
		return verify.TargetForm{}, err
	}
	form = verify.TargetForm{Runtime: detected.DefaultRuntime(), Image: verify.DefaultTargetImage, Cluster: detected.CurrentContext}.Merge(form)
	values, err := form.Values()
	if err != nil {
		return verify.TargetForm{}, err
	}
	schema := verify.TargetFormSchema(verify.TargetFormOptions{AskName: c.name == "", Runtimes: detected.Runtimes,
		Clusters: withClusterChoice(detected.Clusters, form.Cluster)})
	answers, err := clicky.PromptForm(ctx, clicky.PromptFormOptions{Title: "Remote target " + c.name,
		Description: "Fixture steps run on it with runsOn; written to " + c.path, Schema: schema, Default: values})
	if errors.Is(err, clicky.ErrPromptCancelled) {
		return verify.TargetForm{}, errors.New("cancelled: nothing written")
	}
	if err != nil {
		return verify.TargetForm{}, err
	}
	answered, err := verify.ParseTargetForm(answers)
	if err != nil {
		return verify.TargetForm{}, err
	}
	if c.name == "" {
		if c.name = answered.Name; c.name == "" {
			return verify.TargetForm{}, errors.New("the form returned no target name")
		}
		if err := c.readExisting(force); err != nil {
			return verify.TargetForm{}, err
		}
	}
	answered.Name = ""
	return answered, nil
}

// withClusterChoice keeps a configured cluster the host no longer lists
// selectable, so editing a target does not drop it.
func withClusterChoice(clusters []verify.TargetFormChoice, cluster string) []verify.TargetFormChoice {
	if cluster == "" || len(clusters) == 0 || slices.ContainsFunc(clusters, func(c verify.TargetFormChoice) bool { return c.Value == cluster }) {
		return clusters
	}
	return append(clusters, verify.TargetFormChoice{Value: cluster, Label: cluster + " (configured, not found on this host)"})
}

// confirmTargetWrite shows the YAML the target is written as and asks before
// writing it.
func confirmTargetWrite(ctx context.Context, c targetConfig, t verify.RemoteTarget) error {
	if err := t.Validate(); err != nil {
		return fmt.Errorf("remote target %s: %w", c.name, err)
	}
	preview, err := verify.TargetYAML(c.name, t)
	if err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, clicky.Text("Writes into ").Append(c.path, "font-mono").Append(":").ANSI())
	fmt.Fprint(os.Stderr, preview)
	choice, ok := clicky.PromptSelectCtx(ctx, []string{"Write", "Cancel"}, clicky.PromptSelectOptions[string]{Title: "Write remote target " + c.name + "?"})
	if !ok || choice != "Write" {
		return errors.New("cancelled: nothing written")
	}
	return nil
}
