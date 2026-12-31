package workspace_test

import (
	"io"

	"github.com/flanksource/gavel/builder/workspace"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("A command's input", func() {
	It("lets go of the first line once it was read, and ends after the last one", func() {
		released := 0
		in := workspace.NewInput([]byte("first"), func() { released++ })
		part := make([]byte, 5)
		Expect(io.ReadFull(in, part)).To(Equal(5))
		Expect(released).To(BeZero(), "the end of the line is still there")
		Expect(io.ReadFull(in, part[:1])).To(Equal(1))
		Expect(released).To(Equal(1))
		Expect(in.Finish([]byte("last"))).To(BeTrue())
		Expect(in.Finish(nil)).To(BeFalse())
		Expect(io.ReadAll(in)).To(Equal([]byte("last\n")))
		in.Discard()
		Expect(released).To(Equal(1))
	})

	It("lets go of what nobody read, and wakes whoever still waits for more", func() {
		released := make(chan struct{})
		in := workspace.NewInput([]byte("first"), func() { close(released) })
		in.Discard()
		Expect(released).To(BeClosed())
		Expect(io.ReadAll(in)).To(BeEmpty())

		waiting := workspace.NewInput(nil, func() {})
		ended := make(chan error, 1)
		go func() { _, err := waiting.Read(make([]byte, 1)); ended <- err }()
		waiting.Discard()
		Eventually(ended).Should(Receive(MatchError(io.EOF)))
	})
})
