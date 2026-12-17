package runner

import (
	"context"
	"io"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/verify"
)

var _ = Describe("Kubernetes runner binary", func() {
	const image = "ghcr.io/acme/runner:1"

	var resolver *Resolver
	var target *Remote
	var commands [][]string

	BeforeEach(func() {
		dir := GinkgoT().TempDir()
		executable := filepath.Join(dir, "gavel")
		Expect(os.WriteFile(executable, nil, 0o700)).To(Succeed())
		resolver = NewResolver(verify.RemoteConfig{}, Options{
			WorkDir: dir, Executable: executable,
			Binary: provision.BinaryOptions{LocalVersion: "v0.0.54-1187-g36c9e58e8"},
		})
		target = &Remote{cfg: verify.RemoteRunner{Kubernetes: &verify.KubernetesRunner{Image: image}},
			transport: Transport{Runner: "gavel-runner"}}
		commands = nil
	})

	DescribeTable("checks the image's fixture worker against the minimum release",
		func(output, failure string) {
			target.transport.Exec = execFunc(func(_ context.Context, req runnerapi.ExecRequest) (int, error) {
				commands = append(commands, req.Argv)
				_, err := io.WriteString(req.Stdout, output)
				return 0, err
			})
			err := resolver.ForFixtures().prepareGavel(context.Background(), target)
			if failure == "" {
				Expect(err).NotTo(HaveOccurred())
				Expect(target.GavelPath()).To(Equal("gavel"))
			} else {
				Expect(err).To(MatchError(ContainSubstring(failure)))
				Expect(target.GavelPath()).To(BeEmpty())
			}
			Expect(commands).To(Equal([][]string{{"gavel", "version"}}))
		},
		Entry("minimum", "gavel v0.0.187", ""),
		Entry("newer than minimum with a development client", "gavel v0.0.208 (commit: 18d5779f, built: today)\n", ""),
		Entry("newer major", "gavel v1.0.0", ""),
		Entry("older", "gavel v0.0.99", "gavel remote update gavel-runner"),
		Entry("pre-release below minimum", "gavel v0.0.187-rc.1", "v0.0.187 or later"),
		Entry("invalid version", "gavel dev", "invalid"),
		Entry("empty response", "", "invalid"),
	)

	It("reports a failed probe without attempting to upload a binary", func() {
		target.transport.Exec = execFunc(func(_ context.Context, req runnerapi.ExecRequest) (int, error) {
			commands = append(commands, req.Argv)
			return 127, nil
		})
		err := resolver.ForFixtures().prepareGavel(context.Background(), target)
		Expect(err).To(MatchError(ContainSubstring("gavel version exited 127")))
		Expect(commands).To(Equal([][]string{{"gavel", "version"}}))
	})

	It("uses the binary from the runner image without running a version probe", func() {
		target.transport.Exec = execFunc(func(_ context.Context, req runnerapi.ExecRequest) (int, error) {
			commands = append(commands, req.Argv)
			return 127, nil
		})
		Expect(resolver.prepareGavel(context.Background(), target)).To(Succeed())
		Expect(target.GavelPath()).To(Equal("gavel"))
		Expect(commands).To(BeEmpty())
	})
})
