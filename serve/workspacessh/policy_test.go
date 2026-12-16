package workspacessh

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestWorkspaceSSH(t *testing.T) { RegisterFailHandler(Fail); RunSpecs(t, "Workspace SSH") }

var _ = Describe("credential permissions", func() {
	It("only accepts the exact approved guest command", func() {
		p := Policy{Commands: []string{"pwd"}}
		Expect(p.command(Request{Op: "exec", Raw: "pwd"}, "bash")).To(Equal([]string{"/usr/bin/pwd"}))
		for _, raw := range []string{"bash", "pwd; id", "pwd -P", "/bin/pwd", "env bash", "zsh", ""} {
			Expect(p.command(Request{Op: "exec", Raw: raw}, "bash")).Error().To(HaveOccurred())
		}
		Expect(p.command(Request{Op: "shell"}, "bash")).Error().To(HaveOccurred())
	})
	It("starts only the shell supplied by the node", func() {
		p := Policy{Shell: true}
		for _, name := range []string{"bash", "zsh"} {
			Expect(p.command(Request{Op: "shell"}, name)).To(Equal([]string{"/bin/" + name, "-i"}))
		}
		Expect(p.command(Request{Op: "shell"}, "")).Error().To(HaveOccurred())
		Expect(p.command(Request{Op: "shell", Argv: []string{"zsh"}}, "bash")).Error().To(HaveOccurred())
	})
})
