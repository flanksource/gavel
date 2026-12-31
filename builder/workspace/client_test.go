package workspace_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/flanksource/gavel/builder/workspace"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestWorkspace(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Workspace client")
}

var _ = Describe("The Unix workspace client", func() {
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
		DeferCleanup(listener.Close)
	})

	It("sends a versioned request followed by raw input and decodes frames until completion", func(ctx SpecContext) {
		input := "raw\x00stdin\n"
		go func() {
			defer GinkgoRecover()
			conn, err := listener.AcceptUnix()
			Expect(err).NotTo(HaveOccurred())
			defer conn.Close()
			reader := bufio.NewReader(conn)
			line, err := reader.ReadBytes('\n')
			Expect(err).NotTo(HaveOccurred())
			var req workspace.Request
			Expect(json.Unmarshal(line, &req)).To(Succeed())
			Expect(req).To(Equal(workspace.Request{
				Version: workspace.ProtocolVersion, Op: "exec", Fingerprint: client.Fingerprint, ID: "job-one", Argv: []string{"build"},
			}))
			raw, err := io.ReadAll(reader)
			Expect(err).NotTo(HaveOccurred())
			Expect(string(raw)).To(Equal(input))
			encoder := json.NewEncoder(conn)
			Expect(encoder.Encode(workspace.Frame{Stdout: []byte("first\x00"), Stderr: []byte("diagnostic\n")})).To(Succeed())
			Expect(encoder.Encode(workspace.Frame{Stdout: []byte("second\n"), Done: true, Code: 3})).To(Succeed())
		}()
		var stdout, stderr bytes.Buffer
		code, err := client.Do(ctx, workspace.Request{Op: "exec", ID: "job-one", Argv: []string{"build"}}, workspace.Streams{
			Stdin: strings.NewReader(input), Stdout: &stdout, Stderr: &stderr,
		})
		Expect(err).NotTo(HaveOccurred())
		Expect(code).To(Equal(3))
		Expect(stdout.String()).To(Equal("first\x00second\n"))
		Expect(stderr.String()).To(Equal("diagnostic\n"))
	}, SpecTimeout(3*time.Second))

	It("rejects EOF before a completion frame", func(ctx SpecContext) {
		go func() {
			defer GinkgoRecover()
			conn, err := listener.AcceptUnix()
			Expect(err).NotTo(HaveOccurred())
			defer conn.Close()
			_, err = io.Copy(io.Discard, conn)
			Expect(err).NotTo(HaveOccurred())
			Expect(json.NewEncoder(conn).Encode(workspace.Frame{Stdout: []byte("partial")})).To(Succeed())
		}()
		_, err := client.Do(ctx, workspace.Request{Op: "status"}, workspace.Streams{})
		Expect(err).To(MatchError(ContainSubstring("completion frame")))
	}, SpecTimeout(3*time.Second))

	It("returns when a remote command completes without reading interactive input", func(ctx SpecContext) {
		go func() {
			defer GinkgoRecover()
			conn, err := listener.AcceptUnix()
			Expect(err).NotTo(HaveOccurred())
			defer conn.Close()
			_, err = bufio.NewReader(conn).ReadBytes('\n')
			Expect(err).NotTo(HaveOccurred())
			Expect(json.NewEncoder(conn).Encode(workspace.Frame{Done: true})).To(Succeed())
		}()
		input, writer := io.Pipe()
		DeferCleanup(input.Close)
		DeferCleanup(writer.Close)
		_, err := client.Do(ctx, workspace.Request{Op: "exec"}, workspace.Streams{Stdin: input})
		Expect(err).NotTo(HaveOccurred())
	}, SpecTimeout(3*time.Second))

	It("honors cancellation after connecting", func(ctx SpecContext) {
		canceled, cancel := context.WithCancel(ctx)
		defer cancel()
		go func() {
			defer GinkgoRecover()
			conn, err := listener.AcceptUnix()
			Expect(err).NotTo(HaveOccurred())
			defer conn.Close()
			_, err = io.Copy(io.Discard, conn)
			Expect(err).NotTo(HaveOccurred())
			cancel()
		}()
		_, err := client.Do(canceled, workspace.Request{Op: "status"}, workspace.Streams{})
		Expect(err).To(MatchError(context.Canceled))
	}, SpecTimeout(3*time.Second))
})
