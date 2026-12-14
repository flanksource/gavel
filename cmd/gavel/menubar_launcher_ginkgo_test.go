package main

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/flanksource/commons/logger"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gbytes"
)

var _ = Describe("standalone menu bar launcher", func() {
	It("prefers an executable sibling and searches PATH for a directory or non-executable sibling", func() {
		dir, bin := GinkgoT().TempDir(), GinkgoT().TempDir()
		GinkgoT().Setenv("PATH", bin)
		installed := filepath.Join(bin, menuBarBinary)
		Expect(os.WriteFile(installed, nil, 0o755)).To(Succeed())
		sibling := filepath.Join(dir, menuBarBinary)
		Expect(os.Mkdir(sibling, 0o755)).To(Succeed())
		Expect(lookupMenuBar(dir)).To(Equal(installed))
		Expect(os.Remove(sibling)).To(Succeed())
		Expect(os.WriteFile(sibling, nil, 0o644)).To(Succeed())
		Expect(lookupMenuBar(dir)).To(Equal(installed))
		Expect(os.Chmod(sibling, 0o755)).To(Succeed())
		Expect(lookupMenuBar(dir)).To(Equal(sibling))
	})

	It("passes the bound URL to the companion and stops it when the dashboard is canceled", func() {
		if runtime.GOOS != "darwin" {
			Skip("the dashboard only launches the macOS companion on Darwin")
		}
		dir := GinkgoT().TempDir()
		called := filepath.Join(dir, "arguments")
		stopped := filepath.Join(dir, "stopped")
		GinkgoT().Setenv("MENU_ARGS", called)
		GinkgoT().Setenv("MENU_STOPPED", stopped)
		GinkgoT().Setenv("PATH", dir)
		Expect(os.WriteFile(filepath.Join(dir, "gavel-menu-bar"), []byte(`#!/bin/sh
trap '/usr/bin/touch "$MENU_STOPPED"
exit 0' TERM
printf '%s\n' "$@" > "$MENU_ARGS"
while :
do
  /bin/sleep 0.1
done
`), 0o700)).To(Succeed())

		ctx, cancel := context.WithCancel(context.Background())
		DeferCleanup(cancel)
		done := make(chan error, 1)
		go func() {
			done <- runDashboardFrontend(ctx, "http://localhost:19093", PRListOptions{MenuBar: true})
		}()
		Eventually(func(g Gomega) {
			args, err := os.ReadFile(called)
			g.Expect(err).NotTo(HaveOccurred())
			g.Expect(string(args)).To(Equal("--url\nhttp://localhost:19093\n"))
		}).Should(Succeed())
		cancel()
		Eventually(done).WithTimeout(3 * time.Second).Should(Receive(BeNil()))
		Expect(stopped).To(BeAnExistingFile())
	})

	It("warns and keeps serving when the optional companion is unavailable", func() {
		GinkgoT().Setenv("PATH", GinkgoT().TempDir())
		output := gbytes.NewBuffer()
		previous := logger.GetOutput()
		logger.SetOutput(output)
		DeferCleanup(func() { logger.SetOutput(previous) })
		ctx, cancel := context.WithCancel(context.Background())
		DeferCleanup(cancel)
		done := make(chan error, 1)
		go func() {
			done <- runDashboardFrontend(ctx, "http://localhost:19093", PRListOptions{MenuBar: true})
		}()

		Eventually(output).Should(gbytes.Say("gavel-menu-bar"))
		Expect(string(output.Contents())).To(ContainSubstring("WRN"))
		Consistently(done).WithTimeout(150 * time.Millisecond).ShouldNot(Receive())
		cancel()
		Eventually(done).Should(Receive(BeNil()))
	})
})
