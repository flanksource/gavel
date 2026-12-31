package serve

import (
	"strings"

	"github.com/flanksource/gavel/builder/workspace"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("proxyWorkspaceRequest", func() {
	ref := "refs/gavel/offload/0123456789ab-0123456789ab"

	It("forwards a job workspace request without links", func() {
		req, err := proxyWorkspaceRequest([]string{"job", "acme/app", ref})
		Expect(err).NotTo(HaveOccurred())
		Expect(req).To(Equal(workspace.Request{Op: "job", Repo: "acme/app", Ref: ref}))
	})

	It("refuses a linked checkout instead of dropping it", func() {
		_, err := proxyWorkspaceRequest([]string{"job", "acme/app", ref, "--link", "../lib=acme/lib@" + strings.Repeat("a", 40)})
		Expect(err).To(MatchError(ContainSubstring(`flag "--link"`)))
	})
})
