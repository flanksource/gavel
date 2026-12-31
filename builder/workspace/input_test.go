package workspace

import (
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Ending a request's input", func() {
	// connect returns both ends of a connection to a builder.
	connect := func() (conn, builder *net.UnixConn) {
		Expect(os.MkdirAll(".tmp", 0o700)).To(Succeed())
		dir, err := os.MkdirTemp(".tmp", "ws-")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(os.RemoveAll, dir)
		address := &net.UnixAddr{Name: filepath.Join(dir, "control"), Net: "unix"}
		listener, err := net.ListenUnix("unix", address)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(listener.Close)
		conn, err = net.DialUnix("unix", nil, address)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(func() { _ = conn.Close() })
		builder, err = listener.AcceptUnix()
		Expect(err).NotTo(HaveOccurred())
		return conn, builder
	}

	// macOS then fails the half-close with ENOTCONN, which Linux does not.
	It("does not hide the answer of a builder that has already hung up", func(SpecContext) {
		conn, builder := connect()
		Expect(json.NewEncoder(builder).Encode(Frame{Stdout: []byte("answer"), Done: true, Code: 3})).To(Succeed())
		Expect(builder.Close()).To(Succeed())

		Expect(endInput(conn)).To(Succeed(), "a request without input")
		failures := make(chan error, 2)
		sendInput(conn, strings.NewReader(""), failures)
		Expect(failures).NotTo(Receive(), "a request whose input ends")
		var out strings.Builder
		Expect(readFrames(conn, Streams{Stdout: &out})).To(Equal(3))
		Expect(out.String()).To(Equal("answer"))
	}, SpecTimeout(3*time.Second))

	It("reports any other failure", func(SpecContext) {
		conn, builder := connect()
		DeferCleanup(func() { _ = builder.Close() })
		Expect(conn.Close()).To(Succeed())
		Expect(endInput(conn)).To(MatchError(net.ErrClosed))
	}, SpecTimeout(3*time.Second))
})
