package goroutines_test

import (
	"bytes"
	"strings"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/traces/goroutines"
)

func TestGoroutines(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "traces/goroutines")
}

// dump is a goroutine dump as runtime/pprof writes it with debug=2: the
// running goroutine, two parked on the same first-party stack with different
// arguments, and three ssh read loops parked in library code.
const dump = `goroutine 1 [running]:
runtime/pprof.writeGoroutineStacks({0x1046c2e40, 0xc0001a2000})
	/usr/local/go/src/runtime/pprof/pprof.go:761 +0x6c
github.com/flanksource/gavel/cmd/gavel.(*runDiagnosticsReporter).Capture(0xc000180000, {0x1045a1b2c, 0x7})
	/src/gavel/cmd/gavel/run_diagnostics.go:96 +0x1d0

goroutine 20 [chan receive, 9 minutes]:
runtime.gopark(0x0?, 0x0?, 0x0?, 0x0?, 0x0?)
	/usr/local/go/src/runtime/proc.go:435 +0xce
runtime.chanrecv1(0xc000222000, 0x0)
	/usr/local/go/src/runtime/chan.go:489 +0x12
github.com/flanksource/gavel/remote/runner.runExecJob({0x1046c3000, 0xc000300000}, 0xc000310000)
	/src/gavel/remote/runner/runjob.go:212 +0x45
created by github.com/flanksource/clicky/task.(*Group).Start in goroutine 1
	/src/clicky/task/group.go:88 +0x99

goroutine 21 [chan receive, 7 minutes]:
runtime.gopark(0x0?, 0x0?, 0x0?, 0x0?, 0x0?)
	/usr/local/go/src/runtime/proc.go:435 +0xce
runtime.chanrecv1(0xc000222100, 0x0)
	/usr/local/go/src/runtime/chan.go:489 +0x12
github.com/flanksource/gavel/remote/runner.runExecJob({0x1046c3000, 0xc000300100}, 0xc000310100)
	/src/gavel/remote/runner/runjob.go:212 +0x45
created by github.com/flanksource/clicky/task.(*Group).Start in goroutine 1
	/src/clicky/task/group.go:88 +0x99

goroutine 30 [IO wait, 9 minutes]:
internal/poll.runtime_pollWait(0x7f0000000000, 0x72)
	/usr/local/go/src/runtime/netpoll.go:351 +0x85
io.ReadAtLeast({0x1046c4000, 0xc000400000}, {0xc000410000, 0x5, 0x5}, 0x5)
	/usr/local/go/src/io/io.go:335 +0x90
golang.org/x/crypto/ssh.(*handshakeTransport).readLoop(0xc000420000)
	/go/pkg/mod/golang.org/x/crypto@v0.58.0/ssh/handshake.go:238 +0x38
created by golang.org/x/crypto/ssh.newClientTransport in goroutine 20
	/go/pkg/mod/golang.org/x/crypto@v0.58.0/ssh/handshake.go:170 +0x1b4

goroutine 31 [IO wait, 9 minutes]:
internal/poll.runtime_pollWait(0x7f0000000100, 0x72)
	/usr/local/go/src/runtime/netpoll.go:351 +0x85
io.ReadAtLeast({0x1046c4000, 0xc000400100}, {0xc000410100, 0x5, 0x5}, 0x5)
	/usr/local/go/src/io/io.go:335 +0x90
golang.org/x/crypto/ssh.(*handshakeTransport).readLoop(0xc000420100)
	/go/pkg/mod/golang.org/x/crypto@v0.58.0/ssh/handshake.go:238 +0x38
created by golang.org/x/crypto/ssh.newClientTransport in goroutine 21
	/go/pkg/mod/golang.org/x/crypto@v0.58.0/ssh/handshake.go:170 +0x1b4

goroutine 32 [IO wait, 9 minutes]:
internal/poll.runtime_pollWait(0x7f0000000200, 0x72)
	/usr/local/go/src/runtime/netpoll.go:351 +0x85
io.ReadAtLeast({0x1046c4000, 0xc000400200}, {0xc000410200, 0x5, 0x5}, 0x5)
	/usr/local/go/src/io/io.go:335 +0x90
golang.org/x/crypto/ssh.(*handshakeTransport).readLoop(0xc000420200)
	/go/pkg/mod/golang.org/x/crypto@v0.58.0/ssh/handshake.go:238 +0x38
created by golang.org/x/crypto/ssh.newClientTransport in goroutine 21
	/go/pkg/mod/golang.org/x/crypto@v0.58.0/ssh/handshake.go:170 +0x1b4
`

var focus = goroutines.Options{Focus: []string{"github.com/flanksource/"}}

var _ = Describe("Summarize", func() {
	runExecJob := goroutines.Bucket{
		Count: 2, State: "chan receive", WaitMin: 7, WaitMax: 9, Focused: true,
		Frames:    []goroutines.Frame{{Func: "github.com/flanksource/gavel/remote/runner.runExecJob", File: "runner/runjob.go", Line: 212}},
		CreatedBy: "github.com/flanksource/clicky/task.(*Group).Start",
	}
	capture := goroutines.Bucket{
		Count: 1, State: "running", Focused: true,
		Frames: []goroutines.Frame{
			{Func: "runtime/pprof.writeGoroutineStacks", File: "pprof/pprof.go", Line: 761},
			{Func: "github.com/flanksource/gavel/cmd/gavel.(*runDiagnosticsReporter).Capture", File: "gavel/run_diagnostics.go", Line: 96},
		},
	}
	sshReadLoop := goroutines.Bucket{
		Count: 3, State: "IO wait", WaitMin: 9, WaitMax: 9,
		Frames: []goroutines.Frame{
			{Func: "io.ReadAtLeast", File: "io/io.go", Line: 335},
			{Func: "golang.org/x/crypto/ssh.(*handshakeTransport).readLoop", File: "ssh/handshake.go", Line: 238},
		},
		CreatedBy: "golang.org/x/crypto/ssh.newClientTransport",
	}

	It("collapses goroutines sharing a stack into one bucket, running first, and counts library-only stacks rather than showing them", func() {
		summary, err := goroutines.Summarize(dump, focus)
		Expect(err).NotTo(HaveOccurred())
		Expect(summary).To(Equal(goroutines.Summary{
			Goroutines: 6,
			Shown:      []goroutines.Bucket{capture, runExecJob},
			Hidden:     []goroutines.Bucket{sshReadLoop},
		}))
	})

	It("shows every stack when no code is in focus", func() {
		summary, err := goroutines.Summarize(dump, goroutines.Options{})
		Expect(err).NotTo(HaveOccurred())
		Expect(summary.Shown).To(HaveLen(3))
		Expect(summary.Hidden).To(BeEmpty())
	})

	It("reads the dump a test binary prints with GOTRACEBACK=system, its header and frame addresses dropped", func() {
		const verbose = `goroutine 0 gp=0x10da31920 m=0 mp=0x10da37b20 [idle]:
runtime.mstart()
	/usr/local/go/src/runtime/asm_arm64.s:319 +0x54 fp=0x16f2416e0 sp=0x16f2416d0 pc=0x100c4b374

goroutine 7 gp=0x24466cb4e1e0 m=nil [chan receive, 1 minutes]:
runtime.gopark(0x100c4dfb0?, 0x24466fe9f858?, 0xa2?, 0xd4?, 0x24466cefe008?)
	/usr/local/go/src/runtime/proc.go:474 +0xb8 fp=0x24466e3cd810 sp=0x24466e3cd7f0 pc=0x100c453f8
github.com/flanksource/gavel/remote/runner.runExecJob(0x24466f518488)
	/src/gavel/remote/runner/runjob.go:212 +0x45 fp=0x24466e3cd9a0 sp=0x24466e3cd8c0 pc=0x100d0000

r0      0x104
`
		summary, err := goroutines.Summarize(verbose, focus)
		Expect(err).NotTo(HaveOccurred())
		Expect(summary.Goroutines).To(Equal(2))
		Expect(summary.Shown).To(HaveExactElements(SatisfyAll(
			HaveField("State", "chan receive"), HaveField("WaitMax", 1),
			HaveField("Frames", []goroutines.Frame{{Func: "github.com/flanksource/gavel/remote/runner.runExecJob", File: "runner/runjob.go", Line: 212}}),
		)))
	})

	It("refuses a dump that holds no goroutine", func() {
		_, err := goroutines.Summarize("goroutine fake-stack\n", focus)
		Expect(err).To(MatchError(ContainSubstring("holds no goroutine")))
	})

	It("writes each shown stack once with its count and wait, and one line for the hidden ones", func() {
		summary, err := goroutines.Summarize(dump, focus)
		Expect(err).NotTo(HaveOccurred())
		var out bytes.Buffer
		summary.Write(&out)
		Expect(out.String()).To(Equal(`goroutines: 6 in 3 stacks; 3 parked in library code (1 stack) not shown
  1× running
      runtime/pprof.writeGoroutineStacks  pprof/pprof.go:761
      github.com/flanksource/gavel/cmd/gavel.(*runDiagnosticsReporter).Capture  gavel/run_diagnostics.go:96
  2× chan receive, 7-9 minutes  created by github.com/flanksource/clicky/task.(*Group).Start
      github.com/flanksource/gavel/remote/runner.runExecJob  runner/runjob.go:212
`))
	})

	It("reads every dump of an output, however much other output is between them, and returns that output", func() {
		one := "goroutine 7 [select]:\nexample.com/acme.run()\n\t/src/acme/run.go:12 +0x1d\n\n"
		between := strings.Repeat("ordinary output\n", 10_000)
		summary, err := goroutines.Summarize(one+between+one+"FAIL\n", goroutines.Options{})
		Expect(err).NotTo(HaveOccurred())
		Expect(summary.Goroutines).To(Equal(2))
		Expect(summary.Rest).To(Equal(between + "FAIL\n"))
	})

	It("cuts a deep stack to its innermost frames", func() {
		summary := goroutines.Summary{Goroutines: 1, Shown: []goroutines.Bucket{{Count: 1, State: "select", Focused: true, Frames: []goroutines.Frame{
			{Func: "a.one", File: "a/a.go", Line: 1}, {Func: "a.two", File: "a/a.go", Line: 2}, {Func: "a.three", File: "a/a.go", Line: 3},
		}}}}
		var out bytes.Buffer
		summary.WriteFrames(&out, 2)
		Expect(out.String()).To(Equal(`goroutines: 1 in 1 stack
  1× select
      a.one  a/a.go:1
      a.two  a/a.go:2
      … 1 more frame
`))
	})

	It("keeps only the stacks that are new or changed count since an earlier capture, whatever their waits", func() {
		first, err := goroutines.Summarize(dump, focus)
		Expect(err).NotTo(HaveOccurred())
		later := first
		later.Shown = append([]goroutines.Bucket(nil), first.Shown...)
		later.Shown[1].WaitMax = 12
		Expect(later.Since(first, "the timeout capture").Shown).To(BeEmpty())

		later.Shown[1].Count = 3
		since := later.Since(first, "the timeout capture")
		Expect(since.Shown).To(HaveExactElements(HaveField("Count", 3)))
		var out bytes.Buffer
		since.Write(&out)
		Expect(out.String()).To(Equal(`goroutines: 6 in 3 stacks; 3 parked in library code (1 stack) not shown; 1 stack unchanged since the timeout capture not shown
  3× chan receive, 7-12 minutes  created by github.com/flanksource/clicky/task.(*Group).Start
      github.com/flanksource/gavel/remote/runner.runExecJob  runner/runjob.go:212
`))
	})
})
