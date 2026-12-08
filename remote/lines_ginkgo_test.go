package remote

import (
	"io"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("LineWriter", func() {
	It("emits Git progress before the next newline and recognizes split CRLF", func() {
		var lines []string
		writer := &LineWriter{Emit: func(line string) { lines = append(lines, line) }}

		_, err := io.WriteString(writer, "Writing objects: 50%\r")
		Expect(err).NotTo(HaveOccurred())
		Expect(lines).To(Equal([]string{"Writing objects: 50%"}))

		_, err = io.WriteString(writer, "Writing objects: 100%\r")
		Expect(err).NotTo(HaveOccurred())
		_, err = io.WriteString(writer, "\n\nTo builder")
		Expect(err).NotTo(HaveOccurred())
		writer.Flush()
		Expect(lines).To(Equal([]string{"Writing objects: 50%", "Writing objects: 100%", "", "To builder"}))
	})
})
