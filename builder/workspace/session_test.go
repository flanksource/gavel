package workspace_test

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/gavel/builder/workspace"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("The version a request needs", func() {
	DescribeTable("is the oldest that has its fields", func(req workspace.Request, want int) {
		Expect(req.RequiredVersion()).To(Equal(want))
	},
		Entry("a plain job", workspace.Request{Op: "job"}, 2),
		Entry("a job with links", workspace.Request{Op: "job", Links: []workspace.Link{{Path: "../lib"}}}, 2),
		Entry("a session", workspace.Request{Op: "job", Session: true}, 3),
		Entry("a fork", workspace.Request{Op: "exec", Fork: true}, 3),
		Entry("a request that does not queue", workspace.Request{Op: "job", NoWait: true}, 3),
		Entry("a stateless push", workspace.Request{Op: "receive", GitHTTP: workspace.GitAdvertise}, 3),
		Entry("the capacity", workspace.Request{Op: "capacity"}, 3),
	)
})

var _ = Describe("The session client", func() {
	var (
		listener *net.UnixListener
		client   workspace.Client
	)
	BeforeEach(func() {
		Expect(os.MkdirAll(".tmp", 0o700)).To(Succeed())
		dir, err := os.MkdirTemp(".tmp", "ws-")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(os.RemoveAll, dir)
		client = workspace.Client{Socket: filepath.Join(dir, "control"), Fingerprint: "fingerprint"}
		listener, err = net.ListenUnix("unix", &net.UnixAddr{Name: client.Socket, Net: "unix"})
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { _ = listener.Close() })
	})
	answer := func(frames ...workspace.Frame) <-chan workspace.Request {
		got := make(chan workspace.Request, 1)
		go func() {
			defer GinkgoRecover()
			conn, err := listener.AcceptUnix()
			Expect(err).NotTo(HaveOccurred())
			defer conn.Close()
			line, err := bufio.NewReader(conn).ReadBytes('\n')
			Expect(err).NotTo(HaveOccurred())
			var req workspace.Request
			Expect(json.Unmarshal(line, &req)).To(Succeed())
			got <- req
			for _, frame := range frames {
				Expect(json.NewEncoder(conn).Encode(frame)).To(Succeed())
			}
		}()
		return got
	}

	It("names the job a fork runs as before the command ends", func(ctx SpecContext) {
		got := answer(workspace.Frame{Job: "0123"}, workspace.Frame{Done: true, Code: 2})
		var job string
		code, err := client.Exec(ctx, workspace.ExecRequest{Repo: "acme/app", ID: "session", Argv: []string{"build"}, Fork: true, NoWait: true,
			Streams: workspace.Streams{OnJob: func(id string) { job = id }}})
		Expect(err).NotTo(HaveOccurred())
		Expect(code).To(Equal(2))
		Expect(job).To(Equal("0123"))
		Expect(<-got).To(Equal(workspace.Request{Version: 3, Op: "exec", Fingerprint: "fingerprint", Repo: "acme/app", ID: "session",
			Argv: []string{"build"}, Fork: true, NoWait: true}))
	}, SpecTimeout(3*time.Second))

	It("follows a command in the session itself, which needs version 3", func(ctx SpecContext) {
		got := answer(workspace.Frame{Job: "0123"}, workspace.Frame{Stderr: []byte("Waiting")}, workspace.Frame{State: workspace.StatePreparing},
			workspace.Frame{State: workspace.StateRunning}, workspace.Frame{Done: true})
		var seen []string
		follow := func(event string) { seen = append(seen, event) }
		_, err := client.Exec(ctx, workspace.ExecRequest{Repo: "acme/app", ID: "session", Argv: []string{"build"}, Streams: workspace.Streams{OnJob: follow, OnState: follow}})
		Expect(err).NotTo(HaveOccurred())
		Expect(seen).To(Equal([]string{"0123", "preparing", "running"}))
		Expect((<-got).Version).To(Equal(3))
	}, SpecTimeout(3*time.Second))

	It("works for a caller that knows neither jobs nor states", func(ctx SpecContext) {
		got := answer(workspace.Frame{Job: "0123"}, workspace.Frame{State: workspace.StateRunning}, workspace.Frame{Stdout: []byte("built")}, workspace.Frame{Done: true, Code: 3})
		var out strings.Builder
		code, err := client.Exec(ctx, workspace.ExecRequest{Repo: "acme/app", ID: "lease", Argv: []string{"build"}, Streams: workspace.Streams{Stdout: &out}})
		Expect(err).NotTo(HaveOccurred())
		Expect(code).To(Equal(3))
		Expect(out.String()).To(Equal("built"))
		Expect((<-got).Version).To(Equal(2))
	}, SpecTimeout(3*time.Second))

	It("tells bad input and a time limit from a failure", func(ctx SpecContext) {
		for reason, want := range map[string]error{workspace.ReasonInvalid: workspace.ErrInvalid, workspace.ReasonTimeout: workspace.ErrTimeout} {
			answer(workspace.Frame{Done: true, Code: 1, Error: "details", Reason: reason})
			_, err := client.Exec(ctx, workspace.ExecRequest{Repo: "acme/app", ID: "session", Argv: []string{"build"}})
			Expect(err).To(And(MatchError(want), MatchError(ContainSubstring("details"))))
		}
	}, SpecTimeout(3*time.Second))

	DescribeTable("tells why a command has no status, in the broker's own words", func(ctx SpecContext, reason string, is, isNot error) {
		answer(workspace.Frame{Done: true, Code: 1, Error: "the command cannot be started: no gavel", Reason: reason})
		_, err := client.Exec(ctx, workspace.ExecRequest{Repo: "acme/app", ID: "session", Argv: []string{"gavel"}})
		Expect(err).To(And(MatchError("the command cannot be started: no gavel"), MatchError(is), Not(MatchError(isNot))))
		Expect(workspace.ReasonOf(err)).To(Equal(reason))
	},
		Entry("if it cannot be started", workspace.ReasonBadCommand, workspace.ErrBadCommand, workspace.ErrInternal),
		Entry("if the builder failed", workspace.ReasonInternal, workspace.ErrInternal, workspace.ErrInvalid),
	)

	DescribeTable("tells a broker that does not know the protocol from a failure, in the broker's own words", func(ctx SpecContext, reason, message string) {
		answer(workspace.Frame{Done: true, Code: 1, Error: message, Reason: reason})
		_, err := client.Capacity(ctx, "acme/app")
		Expect(err).To(And(MatchError(workspace.ErrOutdated), MatchError(message)))
	},
		Entry("before version 3", "", "unsupported workspace protocol version"),
		Entry("before a version after 3", workspace.ReasonInvalid, "unsupported workspace protocol version 4"),
		Entry("without an operation", workspace.ReasonInvalid, "unknown workspace operation"),
		Entry("that has the reason", workspace.ReasonOutdated, "links are too new"),
	)

	It("tells a full builder from a failure", func(ctx SpecContext) {
		answer(workspace.Frame{Done: true, Code: 1, Error: "all 2 job slots are in use", Reason: workspace.ReasonBusy})
		_, err := client.Exec(ctx, workspace.ExecRequest{Repo: "acme/app", ID: "session", Argv: []string{"build"}, Fork: true, NoWait: true})
		Expect(err).To(MatchError(workspace.ErrBusy))
		Expect(err).To(MatchError(ContainSubstring("all 2 job slots are in use")))
	}, SpecTimeout(3*time.Second))

	It("tells a builder that is away, or leaves, from one that fails", func(ctx SpecContext) {
		build := workspace.ExecRequest{Repo: "acme/app", ID: "session", Argv: []string{"build"}}
		answer(workspace.Frame{Stdout: []byte("half")}, workspace.Frame{})
		_, err := client.Exec(ctx, build)
		Expect(err).To(And(MatchError(workspace.ErrUnavailable), MatchError(io.EOF)))

		answer(workspace.Frame{Done: true, Code: 1, Error: "disk full"})
		_, err = client.Exec(ctx, build)
		Expect(err).To(And(MatchError("disk full"), Not(MatchError(workspace.ErrUnavailable))))

		Expect(listener.Close()).To(Succeed())
		_, err = client.Exec(ctx, build)
		Expect(err).To(MatchError(workspace.ErrUnavailable))
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		_, err = client.Exec(canceled, build)
		Expect(err).To(And(MatchError(context.Canceled), Not(MatchError(workspace.ErrUnavailable))))
	}, SpecTimeout(3*time.Second))

	It("tells a workspace that is gone from a failure", func(ctx SpecContext) {
		answer(workspace.Frame{Done: true, Code: 1, Error: "the session expired", Reason: workspace.ReasonGone})
		Expect(client.Renew(ctx, workspace.Lease{Repo: "acme/app", ID: "session"})).To(MatchError(workspace.ErrGone))
	}, SpecTimeout(3*time.Second))

	It("reads the capacity", func(ctx SpecContext) {
		want := workspace.Capacity{Org: "acme", Protocol: 3, Slots: workspace.Slots{Limit: 4, Used: 1, Queued: 2},
			CPUs: 8, MemoryBytes: 12 << 30, OS: "linux", Arch: "amd64", Bases: []string{"abc"}}
		data, err := json.Marshal(want)
		Expect(err).NotTo(HaveOccurred())
		got := answer(workspace.Frame{Stdout: data}, workspace.Frame{Done: true})
		Expect(client.Capacity(ctx, "acme/app")).To(Equal(want))
		Expect(<-got).To(Equal(workspace.Request{Version: 3, Op: "capacity", Fingerprint: "fingerprint", Repo: "acme/app"}))
	}, SpecTimeout(3*time.Second))
})

var _ = DescribeTable("Slots.Free never goes below zero", func(slots workspace.Slots, want int) {
	Expect(slots.Free()).To(Equal(want))
},
	Entry("free", workspace.Slots{Limit: 4, Used: 1}, 3),
	Entry("queued requests come first", workspace.Slots{Limit: 4, Used: 1, Queued: 2}, 1),
	Entry("a lowered limit", workspace.Slots{Limit: 1, Used: 3}, 0),
)
