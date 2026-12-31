package serve

import (
	"bytes"
	"os"
	"os/user"
	"path/filepath"
	"runtime"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("renderUnit", func() {
	It("renders the root systemd unit with the shared serve argv and the non-interactive environment", func() {
		unit, err := renderUnit(InstallOptions{
			Port:       2222,
			Host:       "0.0.0.0",
			User:       "gavel",
			DataDir:    "/var/lib/gavel",
			BinaryPath: "/usr/local/bin/gavel",
		})
		Expect(err).ToNot(HaveOccurred())
		Expect(unit).To(Equal(`[Unit]
Description=Gavel SSH git-push backend
After=network.target
Wants=network.target

[Service]
Type=simple
User=gavel
Group=gavel
WorkingDirectory=/var/lib/gavel
Environment="TERM=dumb"
ExecStart=/usr/local/bin/gavel ssh serve --host 0.0.0.0 --port 2222 --host-key /var/lib/gavel/ssh_host_key --repo-dir /var/lib/gavel/repos --authorized-keys /var/lib/gavel/authorized_keys
Restart=on-failure
RestartSec=5s

[Install]
WantedBy=multi-user.target
`))
	})
})

var _ = Describe("InstallOptions.applyDefaults", func() {
	It("puts a user-level install's data under ~/.gavel", func() {
		home := GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
		opts := InstallOptions{BinaryPath: "/opt/gavel"}
		Expect(opts.applyDefaults()).To(Succeed())
		Expect(opts).To(Equal(InstallOptions{Port: 2222, Host: "0.0.0.0", DataDir: filepath.Join(home, ".gavel"), BinaryPath: "/opt/gavel"}))
	})

	It("puts a --system install's data under /var/lib/gavel, run as the gavel user", func() {
		if runtime.GOOS != "linux" {
			Skip("needs Linux")
		}
		opts := InstallOptions{System: true, BinaryPath: "/opt/gavel"}
		Expect(opts.applyDefaults()).To(Succeed())
		Expect(opts).To(Equal(InstallOptions{Port: 2222, Host: "0.0.0.0", System: true, User: "gavel", UnitPath: "/etc/systemd/system/gavel-ssh.service", DataDir: "/var/lib/gavel", BinaryPath: "/opt/gavel"}))
	})

	It("runs a --system install on a Mac as who ran sudo, with their ~/.gavel", func() {
		if runtime.GOOS != "darwin" {
			Skip("needs macOS")
		}
		current, err := user.Current()
		Expect(err).NotTo(HaveOccurred())
		GinkgoT().Setenv("SUDO_USER", current.Username)
		GinkgoT().Setenv("HOME", "/var/root")
		opts := InstallOptions{System: true, BinaryPath: "/opt/gavel"}
		Expect(opts.applyDefaults()).To(Succeed())
		data := filepath.Join(current.HomeDir, ".gavel")
		Expect(opts).To(Equal(InstallOptions{Port: 2222, Host: "0.0.0.0", System: true, User: current.Username, UnitPath: "/Library/LaunchDaemons/com.flanksource.gavel-ssh.plist", DataDir: data, BinaryPath: "/opt/gavel"}))
		runner, err := NewRunnerData("", true, "")
		Expect(err).NotTo(HaveOccurred())
		Expect([]string{runner.Dir, runner.Owner}).To(Equal([]string{data, current.Username}))
	})

	It("never runs a Mac's --system install as root", func() {
		if runtime.GOOS != "darwin" {
			Skip("needs macOS")
		}
		opts := InstallOptions{System: true, User: "root", BinaryPath: "/opt/gavel"}
		Expect(opts.applyDefaults()).To(MatchError(ContainSubstring("runs as a person's account, not as root")))
	})

	It("rejects --user without --system", func() {
		opts := InstallOptions{User: "ci"}
		Expect(opts.applyDefaults()).To(MatchError("--user and --unit-path only apply with --system"))
	})

	It("rejects --force without --system, since a user-level service file always converges", func() {
		opts := InstallOptions{Force: true}
		Expect(opts.applyDefaults()).To(MatchError("--force only applies with --system: a user-level service file is rewritten whenever it differs"))
	})
})

var _ = Describe("Install without authorized keys", func() {
	It("fails before installing the service, naming the file and gavel ssh authorize", func() {
		dataDir := GinkgoT().TempDir()
		_, err := Install(InstallOptions{DataDir: dataDir, BinaryPath: "/opt/gavel"})
		Expect(err).To(MatchError(And(ContainSubstring(filepath.Join(dataDir, "authorized_keys")), ContainSubstring("gavel ssh authorize"))))
	})
})

var _ = Describe("Install --dry-run", func() {
	It("prints the user-level service argv and a service file that sets TERM=dumb, without touching disk", func() {
		home := GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
		executable, err := os.Executable()
		Expect(err).NotTo(HaveOccurred())
		GinkgoT().Setenv("SHELL", executable)
		var out bytes.Buffer

		Expect(Install(InstallOptions{Port: 2299, BinaryPath: "/opt/gavel", DryRun: true, Out: &out, RepoCacheMaxBytes: 1 << 30})).To(BeZero())

		data := filepath.Join(home, ".gavel")
		Expect(out.String()).To(HavePrefix("[dry-run] argv: /opt/gavel ssh serve --host 0.0.0.0 --port 2299 --host-key " + data + "/ssh_host_key --repo-dir " + data + "/repos --authorized-keys " + data + "/authorized_keys --repo-cache-max-size 1073741824\n"))
		Expect(out.String()).To(MatchRegexp(`TERM(</key><string>|=)dumb`))
		Expect(data).NotTo(BeADirectory())
	})
})
