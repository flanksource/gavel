package main

import (
	"context"
	"os"
	"path/filepath"

	"github.com/flanksource/gavel/todos"
	"github.com/flanksource/gavel/todos/bulk"
	"github.com/flanksource/gavel/todos/follow"
	"github.com/flanksource/gavel/todos/run"
	"github.com/flanksource/gavel/todos/types"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("TODO project configuration CLI", func() {
	It("identifies the invalid project layer during dry-run even when a flag overrides it", func() {
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		dir := GinkgoT().TempDir()
		provider := testProviderFor(dir)
		todo, err := provider.Create(context.Background(), todos.CreateRequest{Title: "Preview configuration", Status: types.StatusPending})
		Expect(err).NotTo(HaveOccurred())
		Expect(os.WriteFile(filepath.Join(dir, ".gavel.yaml"), []byte("ai:\n  budget:\n    maxTurns: -1\n"), 0o600)).To(Succeed())
		opts, err := bulk.DefaultRunResolver(context.Background(), bulk.RunRequest{Step: "plan", Flags: bulk.RunFlags{MaxTurns: 5}})
		Expect(err).NotTo(HaveOccurred())
		captureStdout(GinkgoTB(), func() {
			_, err = follow.Step(context.Background(), run.Request{Provider: provider, Registry: run.Shared(), Todo: todo, Dir: dir, Options: opts},
				follow.Policy{DryRun: true, AllowCommit: true})
		})
		Expect(err).To(MatchError(And(
			ContainSubstring("configuration"), ContainSubstring(".gavel.yaml"), ContainSubstring("maxTurns"),
		)))
	})
})
