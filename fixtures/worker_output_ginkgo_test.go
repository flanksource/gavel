package fixtures

import (
	"bytes"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("remote output relay", func() {
	It("continues forwarding both streams after four MiB and bounds each event", func() {
		var stdout, stderr bytes.Buffer
		largest := 0
		relay := newOutputRelay(func(event workerEvent) error {
			largest = max(largest, len(event.Chunk))
			if event.Stream == outputStderr {
				stderr.Write(event.Chunk)
			} else {
				stdout.Write(event.Chunk)
			}
			return nil
		}, "load")
		body := strings.Repeat("a", 4<<20)
		relay.write(false, []byte(body))
		relay.write(true, []byte("still working"))
		relay.write(false, []byte("finished"))
		Expect(relay.close()).To(Succeed())
		Expect(stderr.String()).To(Equal("still working"))
		Expect(stdout.Len()).To(Equal(len(body) + len("finished")))
		Expect(stdout.String()).To(HaveSuffix("finished"))
		Expect(largest).To(BeNumerically("<=", outputRelayBatch))
	})
})
