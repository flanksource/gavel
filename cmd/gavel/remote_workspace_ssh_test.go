package main

import (
	"strings"

	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = It("keeps explicit hosted workspace names case sensitive through 128 characters", func(ctx SpecContext) {
	cfg := verify.SSHRunner{URL: "ssh://ws@builder.example.com:2222/acme/app"}
	for _, name := range []string{"FeatureA", strings.Repeat("A", 128)} {
		req, err := workspaceRequest(ctx, cfg, remoteExecRequest{verb: "shell", workspace: name})
		Expect(err).NotTo(HaveOccurred())
		Expect(req.Name).To(Equal(name))
	}
	_, err := workspaceRequest(ctx, cfg, remoteExecRequest{verb: "shell", workspace: "../private"})
	Expect(err).To(HaveOccurred())
})
