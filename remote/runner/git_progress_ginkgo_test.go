package runner

import (
	"context"
	"io"
	"strings"

	"github.com/flanksource/gavel/remote/runnerapi"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("fixture git push output", func() {
	It("streams git stderr on successful workspace pushes", func() {
		var stderr strings.Builder
		ctx := runnerapi.WithToolOutput(context.Background(), func(isErr bool, p []byte) {
			if isErr {
				stderr.Write(p)
			}
		})
		local, _ := linkedCheckouts()
		ws, err := containerGitRemote(GinkgoT().TempDir()).Stable(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(ws.SyncUp(ctx, local, nil)).To(Succeed())
		Expect(stderr.String()).To(ContainSubstring("Writing objects:"))
	})
})

type observedPushes struct {
	plan, pushed, output []string
}

func (o *observedPushes) Plan(repos []string) { o.plan = repos }

func (o *observedPushes) Push(repo string, run func(io.Writer) error) error {
	Expect(o.plan).To(Equal([]string{"acme/app", "lib"}))
	o.pushed = append(o.pushed, repo)
	var output strings.Builder
	err := run(&output)
	o.output = append(o.output, output.String())
	return err
}

var _ = DescribeTable("Git sync progress", func(stable, ssh bool) {
	observer := &observedPushes{}
	ctx := WithGitProgress(context.Background(), observer)
	local, _ := linkedCheckouts()
	if stable {
		ws, err := containerGitRemote(GinkgoT().TempDir()).Stable(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(ws.SyncUp(ctx, local, nil)).To(Succeed())
		Expect(ws.SyncUp(ctx, local, nil)).To(Succeed())
	} else {
		var r JobRunner
		if ssh {
			git(local, "remote", "add", "origin", "https://example.com/acme/app.git")
			var err error
			r, err = newSSHServe().resolver(local, sshTestVersion).JobRunner(ctx, "builder")
			Expect(err).NotTo(HaveOccurred())
		} else {
			r = containerGitRemote(GinkgoT().TempDir())
		}
		ws, err := r.Job(ctx, local)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(ws.Release, ctx)
	}
	Expect(observer.pushed).To(Equal([]string{"acme/app", "lib"}))
	Expect(observer.output).To(HaveEach(ContainSubstring("Writing objects:")))
},
	Entry("stable workspace", true, false),
	Entry("isolated job", false, false),
	Entry("SSH job", false, true),
)
