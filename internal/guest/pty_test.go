package guest

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"testing"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("guest terminal", func() {
	It("cancels an incomplete initial frame", func() {
		in, w := io.Pipe()
		defer w.Close()
		defer in.Close()
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan error, 1)
		go func() { _, err := Terminal(ctx, "/bin/bash", in, io.Discard); done <- err }()
		cancel()
		Eventually(done).Should(Receive(MatchError(context.Canceled)))
	})
	DescribeTable("interrupts a read while a descendant holds the terminal open", func(invalid bool) {
		dir := GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", dir)
		in, w := io.Pipe()
		defer in.Close()
		defer w.Close()
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		done := make(chan error, 1)
		go func() { _, err := Terminal(ctx, "/bin/bash", in, io.Discard); done <- err }()
		enc := json.NewEncoder(w)
		Expect(enc.Encode(frame{Width: 80, Height: 24})).To(Succeed())
		Expect(enc.Encode(frame{Width: 90, Height: 30})).To(Succeed())
		Expect(enc.Encode(frame{Data: []byte("(trap '' HUP; touch \"$HOME/ready\"; sleep 4) &\n")})).To(Succeed())
		Eventually(func() error { _, err := os.Stat(dir + "/ready"); return err }, 5*time.Second).Should(Succeed())
		if invalid {
			Expect(enc.Encode(frame{Signal: "invalid"})).To(Succeed())
			Eventually(done, time.Second).Should(Receive(MatchError(ContainSubstring("unsupported terminal signal"))))
		} else {
			cancel()
			Eventually(done, time.Second).Should(Receive(MatchError(context.Canceled)))
		}
	}, Entry("on cancellation", false), Entry("on malformed input", true))
	It("launches an interactive Bash with the requested size, resizes it with a frame over 64 KiB and returns its status", func() {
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
			for _, event := range []any{frame{Width: 80, Height: 24}, map[string]any{"Width": 123, "Height": 37, "padding": make([]byte, 65536)}, frame{Data: []byte("stty size\nexit 37\n")}} {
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

func TestGuest(t *testing.T) { RegisterFailHandler(Fail); RunSpecs(t, "Guest terminal") }
