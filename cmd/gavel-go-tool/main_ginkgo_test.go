//go:build darwin || linux

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/flanksource/gavel/slots"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestMain(m *testing.M) {
	if os.Getenv("GAVEL_TOOL_TEST_CHILD") == "1" {
		main()
		return
	}
	os.Exit(m.Run())
}

func TestGoTool(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Go tool wrapper")
}

var _ = Describe("Go -toolexec", func() {
	var home, cache, wrapper, tool string
	BeforeEach(func() {
		home = GinkgoT().TempDir()
		cache = filepath.Join(home, "gavel")
		GinkgoT().Setenv("HOME", home)
		GinkgoT().Setenv("XDG_CACHE_HOME", home)
		GinkgoT().Setenv("GAVEL_TOOL_TEST_CHILD", "1")
		GinkgoT().Setenv("TOOLEXEC_IMPORTPATH", "example/widget")
		var err error
		wrapper, err = os.Executable()
		Expect(err).NotTo(HaveOccurred())
		tool = filepath.Join(home, "compile")
	})
	// A script rather than a link: a multi-call coreutils picks its utility by
	// the name it is run under, and compile is none of them. exec keeps the PID.
	runs := func(program string) {
		GinkgoHelper()
		Expect(os.WriteFile(tool, []byte("#!/bin/sh\nexec "+program+" \"$@\"\n"), 0o700)).To(Succeed())
	}
	It("passes cache identity probes through without loading configuration", func(ctx SpecContext) {
		runs("/bin/echo")
		out, err := exec.CommandContext(ctx, wrapper, tool, "-V=full").CombinedOutput()
		Expect(err).NotTo(HaveOccurred())
		Expect(string(out)).To(Equal("-V=full\n"))
	})
	It("runs tools without a limit for a home that has no configuration", func(ctx SpecContext) {
		runs("/bin/echo")
		out, err := exec.CommandContext(ctx, wrapper, tool, "unlimited").CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(out))
		Expect(string(out)).To(Equal("unlimited\n"))
	})
	It("refuses a configuration that limits neither tool", func(ctx SpecContext) {
		runs("/bin/echo")
		Expect(os.WriteFile(filepath.Join(home, ".gavel.yaml"), []byte("slots: {global: 2}\n"), 0600)).To(Succeed())
		out, err := exec.CommandContext(ctx, wrapper, tool, "unlimited").CombinedOutput()
		Expect(err).To(HaveOccurred())
		Expect(string(out)).To(ContainSubstring("configure slots.go.compile or slots.go.link"))
	})
	It("admits adaptive compiles from host pressure the slots daemon samples", func(ctx SpecContext) {
		runs("/bin/echo")
		Expect(os.WriteFile(filepath.Join(home, ".gavel.yaml"), []byte("slots: {go: {compile: 1, adaptive: true}}\n"), 0600)).To(Succeed())
		out, err := exec.CommandContext(ctx, wrapper, tool, "admitted").CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), string(out))
		Expect(string(out)).To(Equal("admitted\n"))
		if runtime.GOOS != "darwin" {
			return
		}
		data, err := os.ReadFile(slots.DaemonLock(cache))
		Expect(err).NotTo(HaveOccurred())
		pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
		Expect(err).NotTo(HaveOccurred())
		Expect(syscall.Kill(pid, 0)).To(Succeed())
		Expect(syscall.Kill(pid, syscall.SIGTERM)).To(Succeed())
	}, SpecTimeout(time.Minute))
	It("holds the slot through exec and releases it on process exit", func(ctx SpecContext) {
		runs("/bin/cat")
		Expect(os.WriteFile(filepath.Join(home, ".gavel.yaml"), []byte("slots: {go: {compile: 1}}\n"), 0600)).To(Succeed())
		cmd := exec.CommandContext(ctx, wrapper, tool)
		input, err := cmd.StdinPipe()
		Expect(err).NotTo(HaveOccurred())
		var output bytes.Buffer
		cmd.Stdout = &output
		cmd.Stderr = GinkgoWriter
		Expect(cmd.Start()).To(Succeed())
		inspect := func() []slots.Slot {
			pools, err := slots.Inspect(cache, slots.Limits{Go: slots.ToolLimits{Compile: 1}})
			Expect(err).NotTo(HaveOccurred())
			return pools[0].Held
		}
		Eventually(inspect).Should(ContainElement(And(HaveField("Owner.PID", cmd.Process.Pid), HaveField("Owner.Command", "compile example/widget"))))
		Consistently(inspect).Should(HaveLen(1))
		_, err = input.Write([]byte("streamed output"))
		Expect(err).NotTo(HaveOccurred())
		Expect(input.Close()).To(Succeed())
		Expect(cmd.Wait()).To(Succeed())
		Expect(output.String()).To(Equal("streamed output"))
		Expect(inspect()).To(BeEmpty())
	})
})
