package serve

import (
	"github.com/flanksource/gavel/remote/job"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("proxyWorkspaceRequest", func() {
	ref := "refs/gavel/offload/0123456789ab-0123456789ab"
	sha := "0123456789abcdef0123456789abcdef01234567"

	It("forwards a job workspace request without links", func() {
		req, err := proxyWorkspaceRequest([]string{"job", "acme/app", ref})
		Expect(err).NotTo(HaveOccurred())
		Expect(req).To(Equal(proxyRequest{Op: "job", Repo: "acme/app", Ref: ref}))
	})

	It("forwards a job's and a sync's linked checkouts to gavel-proxy", func() {
		link := "../lib=acme/lib@" + sha
		want := []job.Link{{Path: "../lib", Repo: "acme/lib", SHA: sha}}
		jobReq, err := proxyWorkspaceRequest([]string{"job", "acme/app", ref, "--link", link})
		Expect(err).NotTo(HaveOccurred())
		syncReq, err := proxyWorkspaceRequest([]string{"sync", "acme/app", "main-0d6e40", ref, "--link", link})
		Expect(err).NotTo(HaveOccurred())
		Expect([]proxyRequest{jobReq, syncReq}).To(Equal([]proxyRequest{
			{Version: proxyLinksVersion, Op: "job", Repo: "acme/app", Ref: ref, Links: want},
			{Version: proxyLinksVersion, Op: "sync", Repo: "acme/app", Name: "main-0d6e40", Ref: ref, Links: want},
		}))
	})

	It("refuses links on an operation that checks nothing out", func() {
		_, err := proxyWorkspaceRequest([]string{"rm", "acme/app", "main-0d6e40", "--link", "../lib=acme/lib@" + sha})
		Expect(err).To(HaveOccurred())
	})
})
