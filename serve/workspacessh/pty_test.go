package workspacessh

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("guest terminal", func() {
	It("launches an interactive Bash with the requested size, resizes it and returns its status", func() {
		GinkgoT().Setenv("HOME", GinkgoT().TempDir())
		GinkgoT().Setenv("TERM", "dumb")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		in, w := io.Pipe()
		defer in.Close()
		defer w.Close()
		enc := json.NewEncoder(w)
		var out bytes.Buffer
		done := make(chan error, 1)
		go func() {
			for _, event := range []frame{{Width: 80, Height: 24}, {Width: 123, Height: 37}, {Data: []byte("stty size\nexit 37\n")}} {
				if err := enc.Encode(event); err != nil {
					done <- err
					return
				}
			}
			done <- nil
		}()
		code, err := Terminal(ctx, "/bin/bash", in, &out)
		Expect(err).NotTo(HaveOccurred())
		Expect(code).To(Equal(37), out.String())
		Expect(out.String()).To(ContainSubstring("37 123"))
		Expect(<-done).To(Succeed())
	})
})
