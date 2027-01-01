package runner

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/captain/pkg/substrate/substratetest"
	"github.com/flanksource/gavel/remote/runnerapi"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Substrate runner", func() {
	It("resolves a named Captain backend without starting an environment", func(ctx SpecContext) {
		home := GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
		cfg := verify.RemoteRunner{Substrate: &verify.SubstrateRunner{Backend: "dev"}}
		_, err := Open(ctx, "builder", cfg, Options{})
		Expect(err).To(MatchError(ContainSubstring("Captain substrate backend")))
		config := "sandbox:\n  backends:\n    dev: {kind: substrate, envAPI: env.example:443, control: api.example:443, template: builder}\n"
		Expect(os.WriteFile(filepath.Join(home, ".captain.yaml"), []byte(config), 0600)).To(Succeed())
		driver, err := Open(ctx, "builder", cfg, Options{})
		Expect(err).NotTo(HaveOccurred())
		Expect(driver.Name()).To(Equal("builder"))
	})

	It("reuses a Captain environment, streams process IO and deletes it on stop", func(ctx SpecContext) {
		home := GinkgoT().TempDir()
		GinkgoT().Setenv("HOME", home)
		opts := substratetest.Start(GinkgoTB()).Options()
		config := fmt.Sprintf("sandbox:\n  backends:\n    dev:\n      kind: substrate\n      envAPI: %s\n      control: %s\n      template: builder\n", opts.EnvAPI, opts.Control)
		Expect(os.WriteFile(filepath.Join(home, ".captain.yaml"), []byte(config), 0600)).To(Succeed())
		driver, err := Open(ctx, "builder", verify.RemoteRunner{Substrate: &verify.SubstrateRunner{Backend: "dev"}}, Options{})
		Expect(err).NotTo(HaveOccurred())
		state, err := driver.Ensure(ctx)
		Expect(err).NotTo(HaveOccurred())
		Expect(state.State).To(Equal(StateRunning))
		Expect(driver.Ensure(ctx)).To(Equal(state))
		var out, stderr bytes.Buffer
		exit, err := driver.Exec(ctx, runnerapi.ExecRequest{
			Argv:  []string{"sh", "-c", "cat; echo diagnostic >&2; exit 7"},
			Stdin: strings.NewReader("payload"), Stdout: &out, Stderr: &stderr,
		})
		Expect(err).NotTo(HaveOccurred())
		Expect([]any{exit, out.String(), stderr.String()}).To(Equal([]any{7, "payload", "diagnostic\n"}))
		Expect(driver.Stop(ctx)).To(Succeed())
		Expect(driver.Status(ctx)).To(HaveField("State", StateAbsent))
	})
})
