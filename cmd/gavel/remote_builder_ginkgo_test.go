package main

import (
	"context"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/builder/client"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/verify"
)

var _ = Describe("remote doctor on a gavel-proxy builder", func() {
	const url = "ssh://me@builder.example:2223"
	const save = "run gavel remote add builder me@builder.example --port 2223"

	DescribeTable("shows the builder and the command that saves what the config lacks",
		func(saved verify.SSHRunner, info *remote.RunnerInfo, want *RunnerBuilder) {
			saved.URL = url
			Expect(runnerBuilder("builder", verify.RemoteRunner{SSH: &saved}, info)).To(Equal(want))
		},
		Entry("a plain runner", verify.SSHRunner{}, &remote.RunnerInfo{}, nil),
		Entry("a runner that does not answer", verify.SSHRunner{}, nil, nil),
		Entry("not saved as a builder", verify.SSHRunner{}, &remote.RunnerInfo{Proxy: &remote.ProxyInfo{APIPort: 2224, Kubernetes: true}},
			&RunnerBuilder{Runner: "builder", Kubernetes: true, Hint: "to save that it is a gavel-proxy builder, " + save}),
		Entry("without its API", verify.SSHRunner{Proxy: true}, &remote.RunnerInfo{Proxy: &remote.ProxyInfo{APIPort: 2224}},
			&RunnerBuilder{Runner: "builder", Hint: "to save its API, " + save}),
		Entry("saved, but not answering", verify.SSHRunner{Proxy: true, API: "https://builder.example:2224"}, nil,
			&RunnerBuilder{Runner: "builder", API: "https://builder.example:2224"}),
	)

	It("is told apart from the doctor reports", func() {
		report := RemoteDoctorReport{Builders: []RunnerBuilder{{Runner: "builder", Kubernetes: true, API: "https://builder.example:2224", Hint: "to save its API, " + save}}}
		Expect(report.Pretty().String()).To(HaveSuffix("Runner builder is a gavel-proxy builder on Kubernetes, API https://builder.example:2224\n  to save its API, " + save))
	})
})

var _ = Describe("remote rm of a gavel-proxy builder", func() {
	It("refuses --uninstall before contacting it, and keeps it in the config", func() {
		path := filepath.Join(os.Getenv("HOME"), verify.GavelConfigFileName)
		Expect(verify.UpsertRunner(path, "builder", verify.RemoteRunner{SSH: &verify.SSHRunner{URL: "ssh://me@builder.invalid:2223", Proxy: true}})).To(Succeed())
		_, err := runRemoteRemove(context.Background(), RemoteRemoveOptions{Args: []string{"builder"}, SSHPort: 22, Uninstall: true})
		Expect(err).To(MatchError(ContainSubstring("runner builder is a gavel-proxy builder, whose gavel is not removed with --uninstall")))
		_, found, err := verify.ReadRunner(path, "builder")
		Expect([]any{found, err}).To(Equal([]any{true, nil}))
	})
})

var _ = Describe("remote status of a gavel-proxy builder", func() {
	DescribeTable("says what each job runs", func(job client.Job, want string) { Expect(describeBuilderJob(job)).To(Equal(want)) },
		Entry("a job", client.Job{Command: "gavel __run-job --stdio", Description: "gavel test ./remote --frameworks=ginkgo"}, "gavel test ./remote --frameworks=ginkgo"),
		Entry("a preparation", client.Job{Command: "gavel __prepare", Description: "gavel __prepare"}, "prepare the workspace of the jobs to come"),
	)
})

var _ = Describe("ssh install --strict", func() {
	It("is refused without --check", func() {
		_, err := runSSHInstall(SSHInstallOptions{Port: 2222, Host: "127.0.0.1", DataDir: GinkgoT().TempDir(), BinaryPath: "/opt/gavel", Strict: true})
		Expect(err).To(MatchError("--strict only applies with --check"))
	})
})
