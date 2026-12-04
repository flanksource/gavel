//go:build unix

package serve

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/flanksource/gavel/remote"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// closedSession is a session's output once the client has gone: every write fails.
type closedSession struct{}

func (closedSession) Write([]byte) (int, error) { return 0, errors.New("session closed") }

func alive(pid int) bool { return syscall.Kill(pid, 0) == nil }

var _ = Describe("gavel-run child process", func() {
	It("leaves neither the child nor its grandchildren behind when the client goes away mid-run", func() {
		dir := GinkgoT().TempDir()
		pids := filepath.Join(dir, "pids")
		gavel := filepath.Join(dir, "gavel")
		script := fmt.Sprintf("#!/bin/sh\nsleep 300 &\necho $$ $! > %[1]s.tmp && mv %[1]s.tmp %[1]s\nwait\n", pids)
		Expect(os.WriteFile(gavel, []byte(script), 0o700)).To(Succeed())
		f := newRunFixture()
		f.serve(Options{RepoDir: GinkgoT().TempDir(), GavelPath: gavel})
		gitRoot, sha := committedRepo("package main\n\nfunc main() {}\n")

		ctx, interrupt := context.WithCancel(context.Background())
		go func() {
			defer GinkgoRecover()
			Eventually(pids).WithTimeout(30 * time.Second).Should(BeAnExistingFile())
			interrupt()
		}()
		_, _, err := remote.Run(ctx, remote.RunOptions{Runner: f.runner(), Name: "local", ClientVersion: testVersion, GitRoot: gitRoot, Stderr: GinkgoWriter,
			Job: remote.Job{Kind: remote.KindTest, SHA: sha, Frameworks: []string{"go"}}})
		Expect(err).To(HaveOccurred())

		data, err := os.ReadFile(pids)
		Expect(err).NotTo(HaveOccurred())
		var child, grandchild int
		_, err = fmt.Sscan(string(data), &child, &grandchild)
		Expect(err).NotTo(HaveOccurred())
		Eventually(func() []bool { return []bool{alive(child), alive(grandchild)} }).WithTimeout(5*time.Second).
			Should(Equal([]bool{false, false}), "child %d and grandchild %d must be gone", child, grandchild)
	})

	It("keeps the child alive to handle SIGTERM when it writes after the session closed", func() {
		ready := filepath.Join(GinkgoT().TempDir(), "ready")
		script := fmt.Sprintf("trap 'echo stopping; echo stopping >&2; exit 7' TERM\necho started\ntouch %s\nwhile :; do sleep 0.1; done\n", ready)
		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			defer GinkgoRecover()
			Eventually(ready).Should(BeAnExistingFile())
			cancel()
		}()

		code, err := runCommand(ctx, RunCommandSpec{Args: []string{"/bin/sh", "-c", script}, Stdout: closedSession{}, Stderr: closedSession{}})

		Expect([]any{code, err}).To(Equal([]any{7, nil}), "the child's SIGTERM trap ran and set its exit code")
	})
})
