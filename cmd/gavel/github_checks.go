package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/flanksource/commons-db/git"

	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/github/checks"
	"github.com/flanksource/gavel/prwatch"
	"github.com/flanksource/gavel/snapshots"
	"github.com/flanksource/gavel/verify"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

type checkCommandKey struct{}

func bindCheckFlags(cmd *cobra.Command) {
	f := cmd.Flags()
	f.String("github-checks", "", "Publish GitHub checks (auto, required, false)")
	f.Lookup("github-checks").NoOptDefVal = "required"
	f.String("check-name", "", "GitHub check name")
	f.String("check-url", "", "Full results URL")
	f.Bool("annotations", true, "Publish inline GitHub annotations")
	f.Int("max-annotations", 10, "Maximum inline annotations per check")
	f.Int("max-findings", 10, "Maximum findings in a check summary")
	f.Int("max-per-file", 3, "Maximum annotations per file")
	f.Int("max-message-length", 500, "Maximum characters per diagnostic")
}
func checkConfig(cmd *cobra.Command, c checks.Config) (checks.Config, error) {
	f := cmd.Flags()
	if f.Changed("github-checks") {
		c.Enabled = verify.GitHubCheckMode(f.Lookup("github-checks").Value.String())
	}
	if f.Changed("annotations") {
		v, err := f.GetBool("annotations")
		if err != nil {
			return c, err
		}
		c.Annotations = &v
	}
	for name, target := range map[string]*int{"max-annotations": &c.MaxAnnotations, "max-findings": &c.MaxFindings, "max-per-file": &c.MaxPerFile, "max-message-length": &c.MaxMessageLength} {
		if !f.Changed(name) {
			continue
		}
		n, err := f.GetInt(name)
		if err != nil || n < 1 {
			return c, fmt.Errorf("--%s requires a positive integer", name)
		}
		*target = n
	}
	return c, c.Validate()
}

func startCommandCheck(ctx context.Context, dir, cell, shard, baseline string, fd int) (*checks.Run, error) {
	cmd, _ := ctx.Value(checkCommandKey{}).(*cobra.Command)
	if cmd == nil || fd > 0 || os.Getenv("GAVEL_CHECK_OWNER") != "" {
		return nil, nil
	}
	cfg, err := verify.LoadGavelConfig(dir)
	if err != nil {
		return nil, err
	}
	if !cmd.Flags().Changed("github-checks") && (os.Getenv("CI") != "true" || cfg.GitHub.Checks.Enabled == "") {
		return nil, nil
	}
	c, err := checkConfig(cmd, cfg.GitHub.Checks)
	if err != nil || c.Enabled == "false" {
		return nil, err
	}
	info := snapshots.GitInfo(dir)
	if info == nil || info.SHA == "" {
		return nil, errors.New("GitHub check requires a git commit")
	}
	repo, err := github.ResolveRepoFromDir(dir)
	if err != nil {
		return nil, err
	}
	name := map[string]string{"lint": "Lint", "test": "Test", "verify": "Verify"}[cmd.Name()]
	if cell != "" {
		name += " / " + cell
	}
	if shard != "" {
		name += " / " + shard
	}
	r := &checks.Run{GitHub: github.Options{Repo: repo}, Name: cmp.Or(cmd.Flags().Lookup("check-name").Value.String(), "Gavel / "+name),
		SHA: info.SHA, ExternalID: "gavel:cli:" + uuid.NewString(), Details: cmd.Flags().Lookup("check-url").Value.String(), Config: c, Baseline: baseline != ""}
	return r, r.Start(ctx)
}

func actionOutput(name, value string) error {
	f, err := os.OpenFile(os.Getenv("GITHUB_OUTPUT"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(f, "%s=%s\n", name, value)
	return errors.Join(err, f.Close())
}

func ciCheckCommand(writer git.PullRequestCheckWriter) *cobra.Command {
	var id int64
	var input, sha, artifact string
	var exit int
	cmd := &cobra.Command{Use: "check", Short: "Start or complete a GitHub Actions check run", Args: cobra.NoArgs}
	bindCheckFlags(cmd)
	f := cmd.Flags()
	f.Int64Var(&id, "check-id", 0, "Complete this check run")
	f.StringVar(&input, "input", "", "Results JSON")
	f.StringVar(&sha, "sha", "", "Evaluated commit")
	f.StringVar(&artifact, "artifact-name", "gavel-results", "Matrix artifact name")
	f.IntVar(&exit, "exit-code", 0, "Execution exit code")
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		for _, key := range []string{"annotations", "max-annotations", "max-findings", "max-per-file", "max-message-length"} {
			value := os.Getenv("GAVEL_CHECK_" + strings.ToUpper(strings.ReplaceAll(key, "-", "_")))
			if value != "" && !f.Changed(key) {
				if err := f.Set(key, value); err != nil {
					return err
				}
			}
		}
		cfg, err := verify.LoadGavelConfig(".")
		if err != nil {
			return err
		}
		if cfg.GitHub.Comments.Enabled && id == 0 && os.Getenv("GITHUB_OUTPUT") != "" {
			if err := actionOutput("comment", "true"); err != nil {
				return err
			}
		}
		c, err := checkConfig(cmd, cfg.GitHub.Checks)
		if f.Lookup("github-checks").Value.String() == "auto" && cfg.GitHub.Checks.Enabled != "" {
			c.Enabled = cfg.GitHub.Checks.Enabled
		}
		if err != nil || c.Enabled == "false" {
			return err
		}
		repo := os.Getenv("GITHUB_REPOSITORY")
		run := os.Getenv("GITHUB_RUN_ID")
		if run == "" || repo == "" {
			return errors.New("GITHUB_RUN_ID and GITHUB_REPOSITORY are required")
		}
		label := "Test"
		switch strings.Fields(os.Getenv("GAVEL_ARGS") + " test")[0] {
		case "lint":
			label = "Lint"
		case "verify":
			label = "Verify"
		}
		if artifact != "gavel-results" {
			label += " / " + artifact
		}
		name := cmp.Or(f.Lookup("check-name").Value.String(), "Gavel / "+label)
		link := cmp.Or(os.Getenv("GITHUB_SERVER_URL"), "https://github.com") + "/" + repo + "/actions/runs/" + run
		r := checks.Run{Writer: writer, GitHub: github.Options{Repo: repo, Token: os.Getenv("GITHUB_TOKEN")}, ID: id, Config: c, Name: name, SHA: cmp.Or(sha, os.Getenv("GITHUB_SHA")),
			ExternalID: strings.Join([]string{"gavel", "actions", run, os.Getenv("GITHUB_RUN_ATTEMPT"), os.Getenv("GITHUB_JOB"), artifact}, ":"), Details: cmp.Or(f.Lookup("check-url").Value.String(), link)}
		if id == 0 {
			if input != "" {
				return errors.New("--input requires --check-id")
			}
			if err := r.Start(cmd.Context()); err != nil {
				return err
			}
			if r.ID != 0 {
				fmt.Fprintln(cmd.OutOrStdout(), strconv.FormatInt(r.ID, 10))
			}
			return nil
		}
		r.LogURL = link
		r.HostedRun = os.Getenv("GAVEL_UPLOADED_RUN")
		if os.Getenv("GAVEL_CHECK_CANCELLED") == "true" {
			return r.Finish(cmd.Context(), nil, context.Canceled)
		}
		data, err := snapshots.ReadFile(input)
		if err != nil {
			return errors.Join(err, r.Finish(cmd.Context(), nil, err))
		}
		snap, err := prwatch.DecodeArtifactSnapshot(data)
		if err != nil {
			return errors.Join(err, r.Finish(cmd.Context(), nil, err))
		}
		if snap.Git == nil {
			snap.Git = snapshots.GitInfo(".")
		}
		var failure error
		if exit != 0 {
			failure = fmt.Errorf("gavel exited with code %d", exit)
		}
		return r.Finish(cmd.Context(), &snap, failure)
	}
	return cmd
}
