package serve

import (
	"net"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("requirePortFree", func() {
	const host = "127.0.0.1"

	It("fails naming the port when another process listens on it and the service is not running", func() {
		held, err := net.Listen("tcp", host+":0")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(held.Close)
		port := held.Addr().(*net.TCPAddr).Port

		// CI may run the tests in a service, which would then be named.
		fakeCommands(nil)
		err = requirePortFree(InstallOptions{Host: host, Port: port, System: true}, false)
		Expect(err).To(MatchError(And(ContainSubstring("is already in use by another process"), ContainSubstring("--port"))))
	})

	It("accepts a held port while the service itself is running, since it is the holder", func() {
		held, err := net.Listen("tcp", host+":0")
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(held.Close)

		Expect(requirePortFree(InstallOptions{Host: host, Port: held.Addr().(*net.TCPAddr).Port}, true)).To(Succeed())
	})

	It("accepts a free port", func() {
		probe, err := net.Listen("tcp", host+":0")
		Expect(err).NotTo(HaveOccurred())
		port := probe.Addr().(*net.TCPAddr).Port
		Expect(probe.Close()).To(Succeed())

		Expect(requirePortFree(InstallOptions{Host: host, Port: port}, false)).To(Succeed())
	})
})
