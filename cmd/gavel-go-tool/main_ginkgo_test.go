//go:build darwin || linux

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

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
	It("passes cache identity probes through without loading configuration", func(ctx SpecContext) {
		Expect(os.Symlink("/bin/echo", tool)).To(Succeed())
		out, err := exec.CommandContext(ctx, wrapper, tool, "-V=full").CombinedOutput()
		Expect(err).NotTo(HaveOccurred())
		Expect(string(out)).To(Equal("-V=full\n"))
	})
	It("holds the slot through exec and releases it on process exit", func(ctx SpecContext) {
		Expect(os.Symlink("/bin/cat", tool)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(home, ".gavel.yaml"), []byte("slots: {go: {compile: 1}}\n"), 0600)).To(Succeed())
		cmd := exec.CommandContext(ctx, wrapper, tool)
		input, err := cmd.StdinPipe()
		Expect(err).NotTo(HaveOccurred())
		var output bytes.Buffer
		cmd.Stdout = &output
		cmd.Stderr = GinkgoWriter
		Expect(cmd.Start()).To(Succeed())
		inspect := func() []slots.Slot {
			pools, err := slots.Inspect(cache, slots.ToolLimits{Compile: 1})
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
