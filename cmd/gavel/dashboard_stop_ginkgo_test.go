package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"github.com/onsi/gomega/gbytes"
)

// TestDashboardStopChild serves until it is signaled, in a process where a library has already
// registered for the same signals, as genkit.Init does for good.
func TestDashboardStopChild(t *testing.T) {
	mode := os.Getenv("GAVEL_DASHBOARD_STOP_CHILD")
	if mode == "" {
		return
	}
	signal.Notify(make(chan os.Signal, 1), os.Interrupt, syscall.SIGTERM)
	ctx, stop := dashboardContext()
	defer stop()
	fmt.Println("serving")
	if err := runDashboardFrontend(ctx, "http://localhost:19093", PRListOptions{UI: true}); err != nil {
		t.Fatal(err)
	}
	fmt.Println("stopping")
	if mode == "stuck" {
		select {}
	}
}

var _ = Describe("stopping the dashboard", func() {
	start := func(mode string) (*exec.Cmd, *gbytes.Buffer, chan int) {
		if runtime.GOOS == "windows" {
			Skip("Windows processes can't be sent SIGTERM")
		}
		output := gbytes.NewBuffer()
		cmd := exec.Command(os.Args[0], "-test.run=^TestDashboardStopChild$")
		cmd.Env = append(os.Environ(), "GAVEL_DASHBOARD_STOP_CHILD="+mode)
		cmd.Stdout, cmd.Stderr = output, output
		Expect(cmd.Start()).To(Succeed())
		exited := make(chan int, 1)
		go func() {
			_ = cmd.Wait()
			exited <- cmd.ProcessState.ExitCode()
		}()
		DeferCleanup(func() { _ = cmd.Process.Kill() })
		Eventually(output).WithTimeout(20 * time.Second).Should(gbytes.Say("serving"))
		return cmd, output, exited
	}

	DescribeTable("stops on a signal another registration would swallow", func(sig os.Signal) {
		cmd, _, exited := start("clean")
		Expect(cmd.Process.Signal(sig)).To(Succeed())
		Eventually(exited).WithTimeout(5 * time.Second).Should(Receive(Equal(0)))
	},
		Entry("SIGTERM", syscall.SIGTERM),
		Entry("interrupt", os.Interrupt),
	)

	It("exits at once on a second signal while a shutdown is stuck", func() {
		cmd, output, exited := start("stuck")
		Expect(cmd.Process.Signal(syscall.SIGTERM)).To(Succeed())
		Eventually(output).WithTimeout(5 * time.Second).Should(gbytes.Say("stopping"))
		Consistently(exited).WithTimeout(200 * time.Millisecond).ShouldNot(Receive())
		Expect(cmd.Process.Signal(syscall.SIGTERM)).To(Succeed())
		Eventually(exited).WithTimeout(5 * time.Second).Should(Receive(Equal(1)))
	})
})
