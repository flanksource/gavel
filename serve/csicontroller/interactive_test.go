package csicontroller

import (
	"github.com/flanksource/gavel/sandbox"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = It("never publishes interactive caches even at the default branch", func() {
	Expect(PublishStores(sandbox.WorkspaceSpec{Interactive: true, Ref: "main"}, "main")).To(BeEmpty())
})
