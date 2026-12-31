package prepare

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/deps/pkg/projectenv"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("jobs preparing one leased worktree", func() {
	const slow = "echo run >> runs; rm -f generated; sleep 0.5; echo done > generated"
	var src, leased string

	target := func(run string) Target {
		return Target{Category: "lint", Name: "betterleaks", WorkDir: src, Root: src, Config: verify.GavelConfig{Lint: verify.LintConfig{
			Linters: map[string]verify.LintLinterConfig{"betterleaks": {Prepare: []verify.PrepareStep{{Name: "generate", Run: run}}}}}}}
	}
	// ensure prepares target as a process of its own would, returning the state of its output once it goes on.
	ensure := func(ctx context.Context, target Target) (string, error) {
		session := NewSession(func(_ Step, run func(io.Writer) error) error { return run(GinkgoWriter) })
		session.tools[src] = projectenv.Result{ProjectDir: src} // src has no toolchain to provision
		_, err := session.Ensure(ctx, target)
		generated, readErr := os.ReadFile(filepath.Join(src, "generated"))
		if errors.Is(readErr, os.ErrNotExist) {
			readErr = nil
		}
		return strings.TrimSpace(string(generated)), errors.Join(err, readErr)
	}
	runs := func() int {
		GinkgoHelper()
		data, err := os.ReadFile(filepath.Join(src, "runs"))
		Expect(err).NotTo(HaveOccurred())
		return strings.Count(string(data), "run\n")
	}

	BeforeEach(func() {
		home := GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
		GinkgoT().Setenv("XDG_CACHE_HOME", home)
		dir := GinkgoT().TempDir()
		src, leased = filepath.Join(dir, "src"), filepath.Join(dir, LeaseDirName)
		Expect(errors.Join(os.Mkdir(src, 0o755), os.Mkdir(leased, 0o755))).To(Succeed())
		GinkgoT().Setenv(LeaseEnv, leased)
		GinkgoT().Setenv(LeaseSourceEnv, src)
	})

	It("share a lease that is not beside the worktree, such as one in the home directory", func(ctx SpecContext) {
		home, err := NewHomeLease()
		Expect(err).NotTo(HaveOccurred())
		GinkgoT().Setenv(LeaseEnv, home)
		for range 2 {
			Expect(ensure(ctx, target(slow))).To(Equal("done"))
		}
		Expect(runs()).To(Equal(1))

		// A new preparation of the workspace starts over.
		Expect(NewHomeLease()).To(Equal(home))
		Expect(ensure(ctx, target(slow))).To(Equal("done"))
		Expect(runs()).To(Equal(2))
	})

	It("fail when the lease does not say which worktree it is for", func(ctx SpecContext) {
		GinkgoT().Setenv(LeaseSourceEnv, "")
		_, err := ensure(ctx, target(slow))
		Expect(err).To(MatchError(ContainSubstring("GAVEL_PREPARE_LEASE is set without GAVEL_PREPARE_SOURCE")))
	})

	It("run an uncached step once, and go on only when it has finished", func(ctx SpecContext) {
		type outcome struct {
			generated string
			err       error
		}
		done := make(chan outcome, 2)
		for range 2 {
			go func() {
				generated, err := ensure(ctx, target(slow))
				done <- outcome{generated, err}
			}()
		}
		Expect([]outcome{<-done, <-done}).To(HaveEach(outcome{generated: "done"}))
		Expect(runs()).To(Equal(1))
	})

	It("each report a step that fails, which is run again", func(ctx SpecContext) {
		failing := target("echo run >> runs; exit 3")
		for range 2 {
			_, err := ensure(ctx, failing)
			Expect(err).To(MatchError(ContainSubstring("prepare generate: ")))
		}
		Expect(runs()).To(Equal(2))
	})

	It("stop waiting for another job when cancelled", func(ctx SpecContext) {
		started := make(chan struct{})
		release := make(chan struct{})
		finished := make(chan error, 1)
		held, err := leaseOf(src)
		Expect(err).NotTo(HaveOccurred())
		go func() {
			finished <- held.exclusive(ctx, func() error { close(started); <-release; return nil })
		}()
		<-started
		short, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
		defer cancel()
		_, err = ensure(short, target(slow))
		Expect(err).To(MatchError(context.DeadlineExceeded))
		close(release)
		Expect(<-finished).To(Succeed())
	})

	It("take over a toolchain another job provisioned", func(ctx SpecContext) {
		want := projectenv.Result{ProjectDir: src, Tools: []projectenv.Tool{{Name: "node", Version: "22.0.0", Path: "/opt/node"}},
			Environment: projectenv.Environment{Set: map[string]string{"A": "b"}, PathPrepend: []string{"/opt"}}}
		held, err := leaseOf(src)
		Expect(err).NotTo(HaveOccurred())
		provisions := 0
		for _, status := range []string{"ran", "reused"} {
			result, got, err := once(ctx, held, "toolchains", func() (projectenv.Result, string, error) {
				provisions++
				return want, "ran", nil
			})
			Expect(err).NotTo(HaveOccurred())
			Expect([]any{result, got}).To(Equal([]any{want, status}))
		}
		Expect(provisions).To(Equal(1))
	})

	It("share nothing outside the worktree, or without a lease", func(ctx SpecContext) {
		Expect(leaseOf(filepath.Dir(src))).To(BeNil())
		GinkgoT().Setenv(LeaseEnv, "")
		for range 2 {
			Expect(ensure(ctx, target("echo run >> runs"))).Error().NotTo(HaveOccurred())
		}
		Expect(runs()).To(Equal(2))
		Expect(os.ReadDir(leased)).To(BeEmpty())
	})

	It("fail when the lease's directory is gone", func(ctx SpecContext) {
		Expect(os.Remove(leased)).To(Succeed())
		_, err := ensure(ctx, target(slow))
		Expect(err).To(MatchError(os.ErrNotExist))
	})
})
