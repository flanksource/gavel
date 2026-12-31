//go:build !windows

package slots

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/internal/safefs"
)

var _ = Describe("Slots daemon protocol", func() {
	started := time.Unix(1_000, 0).UTC()
	serve := func(probe func(context.Context) (pressureSample, error), requests ...string) []daemonResponse {
		var out bytes.Buffer
		server := &daemonServer{probe: probe, started: started}
		Expect(server.serve(context.Background(), strings.NewReader(strings.Join(requests, "\n")), &out)).To(Succeed())
		var responses []daemonResponse
		decoder := json.NewDecoder(&out)
		for decoder.More() {
			var response daemonResponse
			Expect(decoder.Decode(&response)).To(Succeed())
			responses = append(responses, response)
		}
		return responses
	}

	It("answers each sample request on one connection and reports probe and protocol errors", func() {
		headroom := 0.5
		calls := 0
		probe := func(context.Context) (pressureSample, error) {
			calls++
			if calls == 2 {
				return pressureSample{}, errors.New("kern.memorystatus_vm_pressure_level: operation not permitted")
			}
			return pressureSample{Boot: "boot", SwapIn: 3, PageSize: 4096, Headroom: &headroom}, nil
		}
		responses := serve(probe,
			`{"protocol":2,"op":"sample"}`,
			`{"protocol":2,"op":"sample"}`,
			`{"protocol":1,"op":"sample"}`,
			`{"protocol":2,"op":"stop"}`,
		)
		Expect(responses).To(Equal([]daemonResponse{
			{Protocol: 2, Started: started, Requests: 1, Sample: &pressureSample{Boot: "boot", SwapIn: 3, PageSize: 4096, Headroom: &headroom}},
			{Protocol: 2, Started: started, Requests: 2, Error: "kern.memorystatus_vm_pressure_level: operation not permitted"},
			{Protocol: 2, Started: started, Requests: 3, Error: "slots daemon speaks protocol 2, the request uses 1"},
			{Protocol: 2, Started: started, Requests: 4, Error: `unknown slots daemon op "stop"`},
		}))
		Expect(calls).To(Equal(2))
	})

	It("flags a daemon from an older binary as a protocol mismatch so the client replaces it", func(ctx SpecContext) {
		client, daemon := net.Pipe()
		DeferCleanup(client.Close)
		go func() {
			defer func() { _ = daemon.Close() }()
			_ = json.NewDecoder(daemon).Decode(&daemonRequest{})
			_ = json.NewEncoder(daemon).Encode(daemonResponse{Protocol: 1, Error: "slots daemon speaks protocol 1, the request uses 2"})
		}()
		_, err := request(ctx, client)
		Expect(err).To(MatchError(errDaemonProtocol))
		Expect(err).To(MatchError(ContainSubstring("the daemon speaks protocol 1, this client 2")))
	})

	Describe("once its socket", func() {
		var (
			cache string
			ended chan error
		)
		remove := func() error { return safefs.SafeRemove(cache, safefs.RemoveContext{AllowedRoot: "/tmp"}) }
		BeforeEach(func(ctx SpecContext) {
			var err error
			// A socket's path has to be short.
			cache, err = os.MkdirTemp("/tmp", "slots")
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(remove)
			serving, stop := context.WithCancel(context.Background())
			DeferCleanup(stop)
			ended = make(chan error, 1)
			go func() { ended <- ServeDaemon(serving, DaemonOptions{Cache: cache, CheckSocket: 10 * time.Millisecond}) }()
			Eventually(func() error { _, err := os.Lstat(DaemonSocket(cache)); return err }).Should(Succeed())
			Consistently(ended, 100*time.Millisecond).ShouldNot(Receive(), "it stays while it can be reached")
		})

		It("is gone, exits, since nobody can reach it", func() {
			Expect(remove()).To(Succeed())
			Eventually(ended).Should(Receive(BeNil()))
		})

		It("is another's, exits and leaves that alone", func() {
			Expect(os.Rename(DaemonSocket(cache), DaemonSocket(cache)+".old")).To(Succeed())
			other, err := net.Listen("unix", DaemonSocket(cache))
			Expect(err).NotTo(HaveOccurred())
			DeferCleanup(other.Close)
			Eventually(ended).Should(Receive(BeNil()))
			Expect(DaemonSocket(cache)).To(BeAnExistingFile())
		})
	})

	It("rejects a malformed request", func() {
		var out bytes.Buffer
		err := (&daemonServer{}).serve(context.Background(), strings.NewReader("{"), &out)
		Expect(err).To(MatchError(ContainSubstring("decode slots daemon request")))
	})
})
