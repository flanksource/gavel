package runner

import (
	"context"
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
