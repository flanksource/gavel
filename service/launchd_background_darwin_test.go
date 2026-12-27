//go:build darwin

package service

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// fakeLaunchctl puts a launchctl on PATH that logs its arguments and keeps one
// file per loaded target, so print and bootout answer as launchd does.
func fakeLaunchctl(loaded ...string) (calls func() []string) {
	dir := GinkgoT().TempDir()
	log, state := filepath.Join(dir, "calls"), filepath.Join(dir, "loaded")
	Expect(os.Mkdir(state, 0o755)).To(Succeed())
	script := `#!/bin/sh
echo "$*" >> "` + log + `"
key() { echo "` + state + `/$(echo "$1" | tr / _)"; }
case "$1" in
print) [ -f "$(key "$2")" ] || exit 113; printf 'x = {\n\tstate = running\n\tpid = 42\n}\n' ;;
bootout) rm "$(key "$2")" ;;
bootstrap) touch "$(key "$2/$(basename "$3" .plist)")" ;;
kickstart) [ -f "$(key "$3")" ] || exit 113 ;;
esac
`
	Expect(os.WriteFile(filepath.Join(dir, "launchctl"), []byte(script), 0o755)).To(Succeed())
	for _, target := range loaded {
		Expect(os.WriteFile(filepath.Join(state, strings.ReplaceAll(target, "/", "_")), nil, 0o644)).To(Succeed())
	}
	GinkgoT().Setenv("PATH", dir+":"+os.Getenv("PATH"))
	return func() []string {
		data, err := os.ReadFile(log)
		Expect(err).NotTo(HaveOccurred())
		var changes []string
		for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
			if !strings.HasPrefix(line, "print ") {
				changes = append(changes, line)
			}
		}
		return changes
	}
}

var _ = Describe("a launchd service that needs no desktop session", func() {
	spec := runnerSpec
	spec.WithoutDesktop = true
	background := fmt.Sprintf("user/%d", os.Getuid())
	desktop := fmt.Sprintf("gui/%d", os.Getuid())
	var path string
	BeforeEach(func() {
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		var err error
		path, err = launchAgentPath(spec.Label)
		Expect(err).NotTo(HaveOccurred())
	})

	It("is limited to the background session, which needs no desktop login", func() {
		inv := invocation{Shell: "/bin/zsh", Binary: "/usr/local/bin/gavel", Home: "/Users/example"}
		Expect(renderPlist(spec, inv)).To(ContainSubstring("<key>LimitLoadToSessionType</key><string>Background</string>"))
		Expect(renderPlist(runnerSpec, inv)).NotTo(ContainSubstring("LimitLoadToSessionType"))
	})

	DescribeTable("loads into the background session, first unloading a running copy",
		func(running []string, want []string) {
			calls := fakeLaunchctl(running...)
			Expect(applyLaunchAgent(spec, path, "plist", InstallResult{Wrote: true, Restarted: true})).To(Succeed())
			Expect(calls()).To(Equal(append(want, "enable "+background+"/"+spec.Label, "bootstrap "+background+" "+path)))
			Expect(serviceStatus(spec)).To(Equal(Status{Running: true, PID: 42, LogFile: spec.LogPath}))
		},
		Entry("a first install", nil, nil),
		Entry("loaded in the background session", []string{background + "/" + spec.Label}, []string{"bootout " + background + "/" + spec.Label}),
		Entry("loaded in the desktop session by an older gavel", []string{desktop + "/" + spec.Label}, []string{"bootout " + desktop + "/" + spec.Label}),
	)

	It("reports a copy that an older gavel left in the desktop session as running, so its port is not a conflict", func() {
		fakeLaunchctl(desktop + "/" + spec.Label)
		Expect(serviceStatus(spec)).To(Equal(Status{Running: true, PID: 42, LogFile: spec.LogPath}))
	})

	It("starts a stopped service, and removes it from launchd on stop and uninstall", func() {
		calls := fakeLaunchctl()
		Expect(writeServiceFile(path, "plist")).To(Succeed())
		Expect(serviceStart(spec)).To(Succeed())
		Expect(serviceStop(spec)).To(Succeed())
		Expect(serviceStart(spec)).To(Succeed())
		Expect(Uninstall(spec)).To(Succeed())
		target := background + "/" + spec.Label
		start := []string{"kickstart -k " + target, "enable " + target, "bootstrap " + background + " " + path}
		Expect(calls()).To(Equal(append(append(append(append([]string{}, start...), "bootout "+target), start...), "bootout "+target)))
		Expect(path).NotTo(BeAnExistingFile())
	})
})
