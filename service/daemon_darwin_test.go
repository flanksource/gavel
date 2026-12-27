//go:build darwin

package service

import (
	"os"
	"os/user"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("a LaunchDaemon", func() {
	var (
		account     Account
		path, agent string
		calls       func() []string
	)
	const system = "system/com.flanksource.gavel-ssh"
	const background = "user/503/com.flanksource.gavel-ssh"
	force := InstallOptions{BinaryPath: "/usr/local/bin/gavel", Force: true}

	BeforeEach(func() {
		account = Account{Name: "example", UID: "503", Home: GinkgoT().TempDir(), Shell: "/bin/zsh"}
		path = filepath.Join(GinkgoT().TempDir(), "daemon.plist")
		agent = filepath.Join(account.Home, "Library", "LaunchAgents", runnerSpec.Label+".plist")
	})
	// The fake names what bootstrap loads by its file, as launchd does by its label.
	named := func() {
		path = filepath.Join(filepath.Dir(path), runnerSpec.Label+".plist")
	}

	It("runs as the account in a session of its own, with what a login would set", func() {
		plist, err := renderDaemonPlist(runnerSpec, Account{Name: "example", UID: "503", Home: "/Users/example", Shell: "/bin/zsh"}, "/usr/local/bin/gavel")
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
    <string>/usr/local/bin/gavel</string>
    <string>ssh</string>
    <string>serve</string>
    <string>--port</string>
    <string>2222</string>
  </array>
  <key>WorkingDirectory</key><string>/Users/example</string>
  <key>EnvironmentVariables</key>
  <dict>
    <key>GAVEL_RUNNER</key><string>100%</string>
    <key>HOME</key><string>/Users/example</string>
    <key>LOGNAME</key><string>example</string>
    <key>SHELL</key><string>/bin/zsh</string>
    <key>TERM</key><string>dumb</string>
    <key>USER</key><string>example</string>
  </dict>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key>
  <dict>
    <key>SuccessfulExit</key><false/>
  </dict>
  <key>StandardOutPath</key><string>/home/example/.gavel/gavel-ssh.log</string>
  <key>StandardErrorPath</key><string>/home/example/.gavel/gavel-ssh.log</string>
  <key>UserName</key><string>example</string>
  <key>SessionCreate</key><true/>
  <key>ProcessType</key><string>Interactive</string>
</dict>
</plist>
`))
	})

	It("replaces the account's LaunchAgent, then changes nothing the second time", func() {
		named()
		calls = fakeLaunchctl(background)
		Expect(writeServiceFile(agent, "agent")).To(Succeed())

		Expect(InstallDaemon(path, runnerSpec, account, force)).To(Equal(InstallResult{Path: path, Wrote: true, Restarted: true}))

		Expect(calls()).To(Equal([]string{"bootout " + background, "enable " + system, "bootstrap system " + path}))
		Expect(agent).NotTo(BeAnExistingFile())
		Expect(ReadDaemonState(runnerSpec, account)).To(Equal(DaemonState{Running: true}))

		Expect(InstallDaemon(path, runnerSpec, account, force)).To(Equal(InstallResult{Path: path, WasRunning: true}))
		Expect(calls()).To(HaveLen(3))
	})

	It("removes a LaunchAgent that is not loaded, which would come back at the next login", func() {
		named()
		calls = fakeLaunchctl()
		Expect(InstallDaemon(path, runnerSpec, account, force)).NotTo(BeZero())
		Expect(writeServiceFile(agent, "agent")).To(Succeed())
		Expect(InstallDaemon(path, runnerSpec, account, force)).To(Equal(InstallResult{Path: path, WasRunning: true, Restarted: true}))
		Expect(agent).NotTo(BeAnExistingFile())
	})

	It("keeps the LaunchAgent's file when launchd refuses the daemon", func() {
		calls = fakeLaunchctl(background)
		Expect(writeServiceFile(agent, "agent")).To(Succeed())
		dir := GinkgoT().TempDir()
		Expect(os.WriteFile(filepath.Join(dir, "launchctl"), []byte("#!/bin/sh\n[ \"$1\" = enable ] || exit 5\n"), 0o755)).To(Succeed())
		GinkgoT().Setenv("PATH", dir+":"+os.Getenv("PATH"))
		_, err := InstallDaemon(path, runnerSpec, account, force)
		Expect(err).To(MatchError(ContainSubstring("bootstrap system")))
		Expect(agent).To(BeAnExistingFile())
	})

	It("only reports with Check", func() {
		calls = fakeLaunchctl(background)
		Expect(InstallDaemon(path, runnerSpec, account, InstallOptions{BinaryPath: "/usr/local/bin/gavel", Check: true})).To(Equal(InstallResult{Path: path, Checked: true, Wrote: true, Restarted: true}))
		Expect(calls()).To(BeEmpty())
		Expect(path).NotTo(BeAnExistingFile())
	})

	It("stops and removes the daemon", func() {
		calls = fakeLaunchctl(system)
		Expect(writeServiceFile(path, "daemon")).To(Succeed())
		Expect(UninstallDaemon(path, runnerSpec)).To(Succeed())
		Expect(calls()).To(Equal([]string{"bootout " + system}))
		Expect(path).NotTo(BeAnExistingFile())
	})

	It("reads the login shell and home of an account", func() {
		current, err := user.Current()
		Expect(err).NotTo(HaveOccurred())
		found, err := LookupAccount(current.Username)
		Expect(err).NotTo(HaveOccurred())
		Expect([]string{found.Name, found.UID, found.Home}).To(Equal([]string{current.Username, current.Uid, current.HomeDir}))
		Expect(found.Shell).To(BeAnExistingFile())
	})
})
