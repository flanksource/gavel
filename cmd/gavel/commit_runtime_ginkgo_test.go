package main

import (
	"context"

	"github.com/flanksource/captain/pkg/api"
	"github.com/flanksource/captain/pkg/captainconfig"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/spf13/cobra"
)

var _ = Describe("commit runtime flag presence", func() {
	DescribeTable("commit preferences", func(project string, args []string, stage, method string, autosquash bool) {
		user, err := verify.ParseGavelConfig(".gavel.yaml", []byte("commit: {stage: staged, mergeType: merge, autosquash: false}"))
		Expect(err).NotTo(HaveOccurred())
		repo, err := verify.ParseGavelConfig(".gavel.yaml", []byte("commit: {"+project+"}"))
		Expect(err).NotTo(HaveOccurred())
		var captured CommitOptions
		cmd := registerCommitCommand(&cobra.Command{Use: "gavel"}, func(_ context.Context, opts CommitOptions) (any, error) {
			captured = opts
			return nil, nil
		})
		Expect(cmd.ParseFlags(args)).To(Succeed())
		cmd.SetContext(context.Background())
		Expect(cmd.RunE(cmd, nil)).To(Succeed())
		got := buildCommitOptions(captured, "/repo", verify.MergeGavelConfig(user, repo), nil)
		Expect(got.Stage).To(Equal(stage))
		Expect(got.MergeType).To(Equal(method))
		Expect(got.Autosquash).To(Equal(autosquash))
		Expect(got.Push || got.AutoMerge || got.CommitAll).To(BeFalse())
	},
		Entry("inherits user preferences", "", []string{}, "staged", "merge", false),
		Entry("uses project overrides", "stage: unstaged, mergeType: squash, autosquash: true", []string{}, "unstaged", "squash", true),
		Entry("explicit built-in values win", "", []string{"--stage=session", "--merge-type=rebase", "--no-autosquash=false"}, "session", "rebase", true),
		Entry("respects explicit staged snapshots", "stage: all, autosquash: true", []string{"--stage=staged", "--no-autosquash"}, "staged", "merge", false),
	)

	DescribeTable("rejects invalid commit preferences", func(setting string) {
		_, err := verify.ParseGavelConfig(".gavel.yaml", []byte("commit: {"+setting+"}"))
		Expect(err).To(HaveOccurred())
	}, Entry("session IDs", "stage: abc123"), Entry("invalid merge method", "mergeType: fast-forward"))

	It("preserves disabled commit metadata in merged JSON and YAML", func() {
		cfg, err := verify.ParseGavelConfig(".gavel.yaml", []byte("commit:\n  addMetadata: false\n"))
		Expect(err).NotTo(HaveOccurred())
		result := ConfigResult{Merged: cfg}
		Expect(result.MarshalJSON()).To(MatchJSON(`{"commit":{"addMetadata":false}}`))
		Expect(result.MarshalYAML()).To(MatchYAML("commit:\n  addMetadata: false\n"))
	})

	DescribeTable("commit metadata precedence", func(user, project, flag string, want bool) {
		parse := func(value string) verify.GavelConfig {
			if value == "" {
				return verify.GavelConfig{}
			}
			cfg, err := verify.ParseGavelConfig(".gavel.yaml", []byte("commit:\n  addMetadata: "+value+"\n"))
			Expect(err).NotTo(HaveOccurred())
			return cfg
		}
		cfg := verify.MergeGavelConfig(parse(user), parse(project))
		var captured CommitOptions
		cmd := registerCommitCommand(&cobra.Command{Use: "gavel"}, func(_ context.Context, opts CommitOptions) (any, error) {
			captured = opts
			return nil, nil
		})
		var args []string
		if flag != "" {
			args = append(args, flag)
		}
		Expect(cmd.ParseFlags(args)).To(Succeed())
		cmd.SetContext(context.Background())
		Expect(cmd.RunE(cmd, nil)).To(Succeed())
		Expect(buildCommitOptions(captured, "/repo", cfg, nil).AddMetadata).To(Equal(want))
	},
		Entry("defaults to enabled", "", "", "", true),
		Entry("inherits disabled user setting", "false", "", "", false),
		Entry("project disables user setting", "true", "false", "", false),
		Entry("project enables user setting", "false", "true", "", true),
		Entry("explicit flag enables metadata", "", "false", "--add-metadata", true),
		Entry("explicit flag disables metadata", "", "true", "--add-metadata=false", false),
	)

	It("preserves an explicitly empty group model through the actual command binder", func() {
		var captured CommitOptions
		cmd := registerCommitCommand(&cobra.Command{Use: "gavel"}, func(_ context.Context, opts CommitOptions) (any, error) {
			captured = opts
			return nil, nil
		})
		Expect(cmd.ParseFlags([]string{"--model=api:sonnet", "--group-model="})).To(Succeed())
		cmd.SetContext(context.Background())
		Expect(cmd.RunE(cmd, nil)).To(Succeed())
		opts := buildCommitOptions(captured, "/work/review", verify.GavelConfig{}, nil)
		model, err := opts.Flags.ToModel()
		Expect(err).NotTo(HaveOccurred())
		_, err = api.ResolveSpecLayers(api.ResolveSpecOptions{
			Layers: []api.SpecLayer{
				api.RequestSpecLayer("command", api.Spec{Model: model}),
				api.RequestSpecLayer("group override", api.Spec{Model: opts.GroupModel}),
			},
			Saved: &captainconfig.AIDefaults{DefaultModel: "api:gpt-5"}, RequireModel: true,
		})
		Expect(err).To(MatchError(ContainSubstring("configure")))
	})

	It("keeps an explicit empty effort above saved provider effort through the actual command binder", func() {
		var captured CommitOptions
		cmd := registerCommitCommand(&cobra.Command{Use: "gavel"}, func(_ context.Context, opts CommitOptions) (any, error) {
			captured = opts
			return nil, nil
		})
		Expect(cmd.ParseFlags([]string{"--model=api:sonnet", "--effort="})).To(Succeed())
		cmd.SetContext(context.Background())
		Expect(cmd.RunE(cmd, nil)).To(Succeed())
		model, err := captured.ModelFlags.ToModel()
		Expect(err).NotTo(HaveOccurred())
		resolved, err := api.ResolveSpecLayers(api.ResolveSpecOptions{
			Layers: []api.SpecLayer{api.RequestSpecLayer("command", api.Spec{Model: model})},
			Saved: &captainconfig.AIDefaults{Providers: map[string]captainconfig.ProviderDefaults{
				"anthropic": {Mode: "api", ReasoningEffort: "high"},
			}}, RequireModel: true,
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(resolved.Spec.Effort).To(BeEmpty())
		Expect(resolved.Provenance["/effort"].Source.Name).To(Equal("command"))
	})

	It("keeps explicit false and an empty fallback above configured values through the actual command binder", func() {
		var captured CommitOptions
		cmd := registerCommitCommand(&cobra.Command{Use: "gavel"}, func(_ context.Context, opts CommitOptions) (any, error) {
			captured = opts
			return nil, nil
		})
		Expect(cmd.ParseFlags([]string{"--model=api:sonnet", "--no-cache=false", "--fallback="})).To(Succeed())
		cmd.SetContext(context.Background())
		Expect(cmd.RunE(cmd, nil)).To(Succeed())
		model, err := captured.ModelFlags.ToModel()
		Expect(err).NotTo(HaveOccurred())
		resolved, err := api.ResolveSpecLayers(api.ResolveSpecOptions{
			Layers: []api.SpecLayer{
				api.RequestSpecLayer("configured", api.Spec{Model: api.Model{Fallbacks: api.ModelList{{Name: "api:gpt-5"}}}}),
				api.RequestSpecLayer("command", api.Spec{Model: model}),
			},
			Saved: &captainconfig.AIDefaults{NoCache: true}, RequireModel: true,
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(resolved.Spec.NoCache).To(BeFalse())
		Expect(resolved.Spec.Fallbacks).To(BeEmpty())
	})
})
