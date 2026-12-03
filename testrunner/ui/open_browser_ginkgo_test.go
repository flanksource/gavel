package testui_test

import (
	"os"
	"path/filepath"
	"runtime"
	"time"

	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("OpenBrowser", func() {
	const pageURL = "http://localhost:19094/page"

	DescribeTable("launches the desktop browser only outside test runs or when re-enabled", func(noBrowser string, wantOpen bool) {
		if runtime.GOOS == "windows" {
			Skip("browser launcher fixture uses a POSIX executable")
		}
		dir := GinkgoT().TempDir()
		called := filepath.Join(dir, "browser-url")
		GinkgoT().Setenv("GAVEL_BROWSER_CALLED", called)
		GinkgoT().Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
		GinkgoT().Setenv(testui.NoBrowserEnv, noBrowser)
		for _, name := range []string{"open", "xdg-open"} {
			Expect(os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$GAVEL_BROWSER_CALLED\"\n"), 0o700)).To(Succeed())
		}

		Expect(testui.OpenBrowser(pageURL)).To(Succeed())

		if wantOpen {
			Eventually(func() string {
				data, _ := os.ReadFile(called)
				return string(data)
			}).WithTimeout(time.Second).Should(Equal(pageURL + "\n"))
			return
		}
		Consistently(func() bool {
			_, err := os.Stat(called)
			return os.IsNotExist(err)
		}).WithTimeout(150 * time.Millisecond).Should(BeTrue())
	},
		Entry("unset under a test binary", "", false),
		Entry("explicitly disabled", "1", false),
		Entry("explicitly re-enabled", "0", true),
	)

	It("rejects an unparseable GAVEL_NO_BROWSER", func() {
		GinkgoT().Setenv(testui.NoBrowserEnv, "maybe")
		Expect(testui.OpenBrowser(pageURL)).To(MatchError(ContainSubstring(testui.NoBrowserEnv)))
	})
})
