package lint

import (
	"bytes"
	"context"
	"encoding/json"
	commonsContext "github.com/flanksource/commons/context"
	"github.com/flanksource/gavel/linters"
	"github.com/flanksource/gavel/processruntime"
	"github.com/flanksource/gavel/slots"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLint(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Lint")
}

func TestMain(m *testing.M) {
	if mode := os.Getenv("GAVEL_RUNTIME_LINTER_CHILD"); mode != "" {
		if mode == "env" {
			if err := json.NewEncoder(os.Stdout).Encode(map[string]any{"Issues": []any{}, "runtimeEnv": os.Getenv("GAVEL_INVOCATION_TEST")}); err != nil {
				os.Exit(1)
			}
			os.Exit(0)
		}
		if mode == "output" {
			_, _ = os.Stdout.WriteString(`{"diagnostics":[]}`)
		}
		time.Sleep(30 * time.Second)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

var _ = Describe("Shared linter runtime", func() {
	It("respects a persisted Go trimpath opt-out on the runner", func() {
		dir := GinkgoT().TempDir()
		GinkgoT().Setenv("GOFLAGS", "")
		GinkgoT().Setenv("GOENV", filepath.Join(dir, "goenv"))
		Expect(os.WriteFile(os.Getenv("GOENV"), []byte("GOFLAGS=-trimpath=false -p=3\n"), 0o600)).To(Succeed())
		opts := linters.RunOptions{WorkDir: dir, TrimGoPaths: true}
		got, err := opts.CommandContext(context.Background(), "golangci-lint", "go", "env", "GOFLAGS").CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(got))
		Expect(string(got)).To(Equal("-trimpath=false -p=3\n"))
	})
	DescribeTable("Go lint cache paths", func(remote bool, inherited, configured, expected string) {
		dir := GinkgoT().TempDir()
		GinkgoT().Setenv("GOFLAGS", inherited)
		GinkgoT().Setenv("GOENV", "off")
		if configured != "" {
			Expect(os.WriteFile(filepath.Join(dir, ".gavel.yaml"), []byte("runtime: {env: {GOFLAGS: '"+configured+"'}}\n"), 0o600)).To(Succeed())
		}
		opts := linters.RunOptions{WorkDir: dir, TrimGoPaths: remote}
		got, err := opts.CommandContext(context.Background(), "golangci-lint", "go", "env", "GOFLAGS").CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(got))
		Expect(string(got)).To(Equal(expected + "\n"))
		Expect(os.Getenv("GOFLAGS")).To(Equal(inherited))
	},
		Entry("defaults remote jobs", true, "", "", "-trimpath"),
		Entry("retains runner flags", true, "-p=2", "", "-trimpath -p=2"),
		Entry("uses the project environment", true, "-p=2", "-mod=readonly", "-trimpath -mod=readonly"),
		Entry("respects explicit opt out", true, "", "-trimpath=false", "-trimpath=false"),
		Entry("avoids duplicates", true, "--trimpath -p=2", "", "--trimpath -p=2"),
		Entry("leaves local jobs alone", false, "-p=2", "", "-p=2"),
	)
	It("takes a slot and excludes waiting from the linter invocation timeout", func() {
		home, dir := GinkgoT().TempDir(), GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
		GinkgoT().Setenv("XDG_CACHE_HOME", GinkgoT().TempDir())
		Expect(os.WriteFile(filepath.Join(home, ".gavel.yaml"), []byte("slots: {global: 1}\n"), 0o600)).To(Succeed())
		lease, err := slots.Acquire(context.Background(), slots.Request{Limits: slots.Limits{Global: 1}, WorkDir: dir, Command: "blocker"})
		Expect(err).NotTo(HaveOccurred())
		defer lease.Close()
		executable := filepath.Join(dir, "golangci-lint")
		Expect(os.WriteFile(executable, []byte("#!/bin/sh\nprintf '%s\\n' '{\"Issues\":[]}'\n"), 0o700)).To(Succeed())
		linter, exists := builtinLinterRegistry(dir).Get("golangci-lint")
		Expect(exists).To(BeTrue())
		released := make(chan error, 1)
		time.AfterFunc(350*time.Millisecond, func() { released <- lease.Close() })
		started := time.Now()
		result := linters.RunLinterWithTask(context.Background(), nil, linter, linters.RunOptions{WorkDir: dir, Executable: executable, Timeout: 150 * time.Millisecond, Runtime: processruntime.Options{Env: map[string]string{"GAVEL_RUNTIME_LINTER_CHILD": "env"}}})
		Expect(<-released).To(Succeed())
		Expect(time.Since(started)).To(BeNumerically(">=", 350*time.Millisecond))
		Expect(result.Success).To(BeTrue(), result.Error)
	})
	It("retains invocation configuration while executing at the project root", func() {
		root := GinkgoT().TempDir()
		pkg := filepath.Join(root, "pkg")
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		Expect(os.MkdirAll(filepath.Join(root, ".git"), 0o755)).To(Succeed())
		Expect(os.MkdirAll(pkg, 0o755)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(pkg, ".gavel.yaml"), []byte("runtime: {env: {GAVEL_INVOCATION_TEST: child}}\n"), 0o600)).To(Succeed())
		executable, err := os.Executable()
		Expect(err).NotTo(HaveOccurred())
		linter, exists := builtinLinterRegistry(root).Get("golangci-lint")
		Expect(exists).To(BeTrue())
		var output bytes.Buffer
		result := linters.RunLinterWithTask(context.Background(), nil, linter, linters.RunOptions{WorkDir: root, ConfigDir: pkg, Executable: executable, Runtime: processruntime.Options{Env: map[string]string{"GAVEL_RUNTIME_LINTER_CHILD": "env"}}, OutputTee: &output})
		Expect(result.Success).To(BeTrue(), result.Error)
		Expect(output.String()).To(ContainSubstring(`"runtimeEnv":"child"`))
	})
	It("fails react-doctor after timeout even when it emitted valid JSON", func() {
		dir := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(dir, ".gavel.yaml"), []byte("runtime: {timeout: 300ms, env: {GAVEL_RUNTIME_LINTER_CHILD: output}}\n"), 0o600)).To(Succeed())
		executable, err := os.Executable()
		Expect(err).NotTo(HaveOccurred())
		linter, exists := builtinLinterRegistry(dir).Get("react-doctor")
		Expect(exists).To(BeTrue())
		linter.(linters.OptionsMixin).SetOptions(linters.RunOptions{WorkDir: dir, Executable: executable})
		_, err = linter.Run(commonsContext.NewContext(context.Background()), nil)
		Expect(err).To(MatchError(ContainSubstring("timed out")))
	})
	for _, name := range verify.BuiltinLinterNames {
		linter, exists := builtinLinterRegistry("").Get(name)
		Expect(exists).To(BeTrue())
		if required, ok := linter.(linters.ExecutableRequired); ok && !required.RequiresExecutable() {
			continue
		}
		It("enforces memory limits for "+name, func() {
			dir := GinkgoT().TempDir()
			Expect(os.WriteFile(filepath.Join(dir, ".gavel.yaml"), []byte("runtime:\n  mem: 1B\n  env: {GAVEL_RUNTIME_LINTER_CHILD: '1'}\n"), 0o600)).To(Succeed())
			Expect(os.MkdirAll(filepath.Join(dir, "node_modules", "typescript"), 0o755)).To(Succeed())
			Expect(os.WriteFile(filepath.Join(dir, "node_modules", "typescript", "index.js"), []byte("Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, 30000)\n"), 0o600)).To(Succeed())
			executable, err := os.Executable()
			Expect(err).NotTo(HaveOccurred())
			linter, exists := builtinLinterRegistry(dir).Get(name)
			Expect(exists).To(BeTrue())
			result := linters.RunLinterWithTask(context.Background(), nil, linter, linters.RunOptions{WorkDir: dir, Executable: executable})
			Expect(result.Success).To(BeFalse())
			Expect(result.Error).To(ContainSubstring("resource limit exceeded"))
		})
	}
})
