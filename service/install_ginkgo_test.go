package service

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var runnerSpec = Spec{
	Name:        "gavel-ssh",
	Label:       "com.flanksource.gavel-ssh",
	Description: "Gavel SSH runner",
	Args:        []string{"ssh", "serve", "--port", "2222"},
	LogPath:     "/home/example/.gavel/gavel-ssh.log",
	Env:         map[string]string{"TERM": "dumb", "GAVEL_RUNNER": "100%"},
}

var _ = Describe("userShellInvocation", func() {
	It("runs gavel through the user's login and interactive shell", func() {
		Expect(userShellInvocation(systemSpec("/tmp/pr-ui.log"), invocation{Shell: "/bin/zsh", Binary: "/Users/example/go/bin/gavel"})).To(Equal([]string{
			"/bin/zsh", "-l", "-i", "-c", `exec "$@"`, "gavel-system", "/Users/example/go/bin/gavel",
			"pr", "list", "--all", "--ui", "--menu-bar", "--port=0", "--persist-port",
		}))
	})
})

var _ = Describe("renderUserUnit", func() {
	It("renders the gavel system install unit with TERM=dumb so the user's rc files can run tput", func() {
		unit, err := renderUserUnit(systemSpec("/tmp/pr-ui.log"), invocation{Shell: "/bin/zsh", Binary: "/home/example/go/bin/gavel", Home: "/home/example"})
		Expect(err).NotTo(HaveOccurred())
		Expect(unit).To(Equal(`[Unit]
Description=Gavel PR UI (pr list --all --ui)
After=default.target

[Service]
Type=simple
WorkingDirectory=/home/example
Environment="TERM=dumb"
ExecStart="/bin/zsh" "-l" "-i" "-c" "exec \"$$@\"" "gavel-system" "/home/example/go/bin/gavel" "pr" "list" "--all" "--ui" "--menu-bar" "--port=0" "--persist-port"
Restart=on-failure
RestartSec=5s

[Install]
WantedBy=default.target
`))
	})

	It("renders a runner spec as a user unit with its environment sorted and %-escaped", func() {
		unit, err := renderUserUnit(runnerSpec, invocation{Shell: "/bin/bash", Binary: "/home/example/.gavel/bin/gavel", Home: "/home/example"})
		Expect(err).NotTo(HaveOccurred())
		Expect(unit).To(Equal(`[Unit]
Description=Gavel SSH runner
After=default.target

[Service]
Type=simple
WorkingDirectory=/home/example
Environment="GAVEL_RUNNER=100%%"
Environment="TERM=dumb"
ExecStart="/bin/bash" "-l" "-i" "-c" "exec \"$$@\"" "gavel-system" "/home/example/.gavel/bin/gavel" "ssh" "serve" "--port" "2222"
Restart=on-failure
RestartSec=5s

[Install]
WantedBy=default.target
`))
	})
})

var _ = Describe("renderPlist", func() {
	It("renders a runner spec as a LaunchAgent with its environment", func() {
		plist, err := renderPlist(runnerSpec, invocation{Shell: "/bin/zsh", Binary: "/Users/example/.gavel/bin/gavel", Home: "/Users/example"})
		Expect(err).NotTo(HaveOccurred())
		Expect(plist).To(Equal(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>com.flanksource.gavel-ssh</string>
  <key>ProgramArguments</key>
  <array>
    <string>/bin/zsh</string>
    <string>-l</string>
    <string>-i</string>
    <string>-c</string>
    <string>exec "$@"</string>
    <string>gavel-system</string>
    <string>/Users/example/.gavel/bin/gavel</string>
    <string>ssh</string>
    <string>serve</string>
    <string>--port</string>
    <string>2222</string>
  </array>
  <key>WorkingDirectory</key><string>/Users/example</string>
  <key>EnvironmentVariables</key>
  <dict>
    <key>GAVEL_RUNNER</key><string>100%</string>
    <key>TERM</key><string>dumb</string>
  </dict>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key>
  <dict>
    <key>SuccessfulExit</key><false/>
  </dict>
  <key>StandardOutPath</key><string>/home/example/.gavel/gavel-ssh.log</string>
  <key>StandardErrorPath</key><string>/home/example/.gavel/gavel-ssh.log</string>
  <key>ProcessType</key><string>Background</string>
</dict>
</plist>
`))
	})
})

var _ = Describe("Spec.Validate", func() {
	It("rejects a spec without a label", func() {
		spec := runnerSpec
		spec.Label = ""
		Expect(spec.Validate()).To(MatchError(`service spec "gavel-ssh": name, label, args and log path are required`))
	})

	It("rejects an environment variable name a service manager cannot set", func() {
		spec := runnerSpec
		spec.Env = map[string]string{"BAD NAME": "x"}
		Expect(spec.Validate()).To(MatchError(`service spec "gavel-ssh": environment variable name "BAD NAME" must match [A-Za-z_][A-Za-z0-9_]*`))
	})
})

var _ = Describe("PlanInstall", func() {
	const rendered = "rendered service file"
	var path string
	BeforeEach(func() { path = filepath.Join(GinkgoT().TempDir(), "unit.service") })

	DescribeTable("writes only a different file, and restarts only when it changed, the service is down or --restart is passed",
		func(existing string, running bool, opts InstallOptions, want InstallResult) {
			if existing != "" {
				Expect(os.WriteFile(path, []byte(existing), 0o644)).To(Succeed())
			}
			got, err := PlanInstall(path, rendered, running, opts)
			Expect(err).NotTo(HaveOccurred())
			want.Path = path
			Expect(got).To(Equal(want))
			if existing != "" {
				Expect(os.ReadFile(path)).To(Equal([]byte(existing)), "PlanInstall only decides; it never writes")
			}
		},
		Entry("a first install writes and starts", "", false, InstallOptions{}, InstallResult{Wrote: true, Restarted: true}),
		Entry("an identical file of a running service is left alone", rendered, true, InstallOptions{}, InstallResult{WasRunning: true}),
		Entry("--restart restarts an identical, running service", rendered, true, InstallOptions{Restart: true}, InstallResult{WasRunning: true, Restarted: true}),
		Entry("an identical file of a stopped service starts it", rendered, false, InstallOptions{}, InstallResult{Restarted: true}),
		Entry("--force replaces a different file and restarts", "old", true, InstallOptions{Force: true}, InstallResult{Wrote: true, WasRunning: true, Restarted: true}),
		Entry("--check reports what an install would do", "old", true, InstallOptions{Force: true, Check: true}, InstallResult{Checked: true, Wrote: true, WasRunning: true, Restarted: true}),
	)

	It("refuses to replace a different file without --force", func() {
		Expect(os.WriteFile(path, []byte("old"), 0o644)).To(Succeed())
		_, err := PlanInstall(path, rendered, true, InstallOptions{})
		Expect(err).To(MatchError(ContainSubstring("already exists with different content (use --force to overwrite)")))
	})
})

var _ = Describe("linger", func() {
	DescribeTable("parses loginctl show-user output",
		func(out string, want bool) {
			Expect(parseLinger(out)).To(Equal(want))
		},
		Entry("enabled", "Linger=yes\n", true),
		Entry("disabled", "Linger=no\n", false),
	)

	It("rejects unexpected loginctl output", func() {
		_, err := parseLinger("Unknown user\n")
		Expect(err).To(MatchError(`unexpected loginctl output "Unknown user\n" (want Linger=yes|no)`))
	})

	It("names the exact command that enables linger", func() {
		Expect(lingerError("builder")).To(MatchError("linger is off for builder, so systemd stops its user services at logout; run: sudo loginctl enable-linger builder (or pass --enable-linger)"))
	})
})

var _ = Describe("userShellPath", func() {
	It("uses the current user's configured shell", func() {
		executable, err := os.Executable()
		Expect(err).NotTo(HaveOccurred())
		GinkgoT().Setenv("SHELL", executable)

		Expect(userShellPath()).To(Equal(executable))
	})

	It("fails when the user shell is unavailable", func() {
		GinkgoT().Setenv("SHELL", "")

		_, err := userShellPath()
		Expect(err).To(MatchError("resolve user shell: SHELL is not set"))
	})
})
