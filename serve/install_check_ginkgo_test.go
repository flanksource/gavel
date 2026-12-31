package serve

import (
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// fakeCommands makes a PATH of only these shell scripts, sh and the text tools PortOwnerScript uses.
func fakeCommands(scripts map[string]string) {
	dir := GinkgoT().TempDir()
	for _, tool := range []string{"sh", "sed", "head"} {
		path, err := exec.LookPath(tool)
		Expect(err).NotTo(HaveOccurred())
		Expect(os.Symlink(path, filepath.Join(dir, tool))).To(Succeed())
	}
	for name, script := range scripts {
		Expect(os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+script+"\n"), 0o755)).To(Succeed())
	}
	GinkgoT().Setenv("PATH", dir)
}

// systemctlWith is a systemctl on which only unit is active, listening on port.
func systemctlWith(unit, port string) string {
	return `case "$*" in
"is-active --quiet ` + unit + `") exit 0;;
is-active*) exit 3;;
"show ` + unit + ` --property=ExecStart") echo "ExecStart={ path=/usr/local/bin/gavel ; argv[]=/usr/local/bin/gavel ssh serve --host 0.0.0.0 --port ` + port + ` ; }";;
esac`
}

var _ = Describe("the service that owns a port", func() {
	DescribeTable("is found by its unit, else by the control group of the listening process",
		func(commands map[string]string, want string) {
			fakeCommands(commands)
			Expect(portOwner(2223)).To(Equal(want))
		},
		Entry("a gavel-proxy builder's listener", map[string]string{"systemctl": systemctlWith("gavel-proxy-ssh.service", "2223")}, "gavel-proxy-ssh.service"),
		Entry("a gavel-proxy builder on another port", map[string]string{"systemctl": systemctlWith("gavel-proxy-ssh.service", "22231")}, ""),
		Entry("any other service", map[string]string{
			"ss":  `[ "$2" = "sport = :2223" ] && echo 'LISTEN 0 128 0.0.0.0:2223 0.0.0.0:* users:(("nginx",pid=77,fd=3))'`,
			"cat": `[ "$1" = /proc/77/cgroup ] && echo '0::/system.slice/nginx.service'`,
		}, "nginx.service"),
		Entry("a process outside a service", map[string]string{
			"ss":  `echo 'LISTEN 0 128 0.0.0.0:2223 0.0.0.0:* users:(("gavel",pid=78,fd=3))'`,
			"cat": `echo '0::/user.slice/user-1000.slice/session-5.scope'`,
		}, ""),
		Entry("a host without systemd or ss", nil, ""),
	)

	It("is named by a refused install, with how to update a builder's gavel", func() {
		held, err := net.Listen("tcp", "127.0.0.1:0")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(held.Close)
		_, port, err := net.SplitHostPort(held.Addr().String())
		Expect(err).NotTo(HaveOccurred())
		fakeCommands(map[string]string{"systemctl": systemctlWith("gavel-proxy-ssh.service", port)})

		err = requirePortFree(InstallOptions{Host: "127.0.0.1", Port: held.Addr().(*net.TCPAddr).Port, System: true}, false)
		Expect(err).To(MatchError("port " + port + " is already in use by gavel-proxy-ssh.service, so the gavel-ssh service could not listen on it: " +
			"a gavel-proxy builder runs there, whose gavel is updated with gavel remote update from a client, or gavel-proxy install --update on this host"))
	})
})

var _ = Describe("Install --check --strict", func() {
	It("also reports what a plain check leaves out", func() {
		opts := InstallOptions{DataDir: GinkgoT().TempDir(), Check: true, Strict: true}
		Expect(opts.problems()).To(MatchError(ContainSubstring("gavel ssh authorize")))

		Expect(os.WriteFile(filepath.Join(opts.DataDir, AuthorizedKeysFile), nil, 0o600)).To(Succeed())
		opts.System = true
		if os.Geteuid() != 0 {
			Expect(opts.problems()).To(MatchError(ContainSubstring("must be run as root")))
		}
	})

	DescribeTable("reads whether linger is on",
		func(loginctl, want string) {
			fakeCommands(map[string]string{"loginctl": loginctl})
			err := requireLinger("ci")
			if want == "" {
				Expect(err).NotTo(HaveOccurred())
				return
			}
			Expect(err).To(MatchError(ContainSubstring(want)))
		},
		Entry("on", "echo Linger=yes", ""),
		Entry("off", "echo Linger=no", "linger is off for ci, so systemd stops its user services at logout; run: sudo loginctl enable-linger ci"),
		Entry("unreadable", "echo no such user >&2; exit 1", "no such user"),
	)

	It("is refused without --check, where it would mean nothing", func() {
		_, err := Install(InstallOptions{Strict: true, BinaryPath: "/opt/gavel", DataDir: GinkgoT().TempDir()})
		Expect(err).To(MatchError("--strict only applies with --check"))
	})

	It("prints a script a runner's sh accepts", func() {
		out, err := exec.Command("sh", "-n", "-c", PortOwnerScript(2222)).CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), strings.TrimSpace(string(out)))
	})
})
