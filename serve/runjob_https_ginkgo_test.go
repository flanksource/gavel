package serve_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/serve"
	testui "github.com/flanksource/gavel/testrunner/ui"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("runner.RunJob on an https runner", func() {
	It("executes the lint job carried by a private HTTPS push and removes only its temporary ref", func(ctx SpecContext) {
		GinkgoT().Setenv("LC_ALL", "C")
		gate := filepath.Join(GinkgoT().TempDir(), "finish")
		Expect(os.WriteFile(gate, []byte("done"), 0o600)).To(Succeed())
		GinkgoT().Setenv("GAVEL_TEST_HTTPS_CHILD", "1")
		GinkgoT().Setenv("GAVEL_TEST_HTTPS_FINISH", gate)
		tls, opts, cert := serve.HTTPSRunFixture(true)
		clientDir, sha := serve.CommittedRepo("package main\n")
		GinkgoT().Setenv("GIT_CONFIG_COUNT", "2")
		GinkgoT().Setenv("GIT_CONFIG_KEY_0", "http.sslCAInfo")
		GinkgoT().Setenv("GIT_CONFIG_VALUE_0", cert)
		GinkgoT().Setenv("GIT_CONFIG_KEY_1", "http.extraHeader")
		GinkgoT().Setenv("GIT_CONFIG_VALUE_1", "Authorization: Bearer "+serve.HTTPTestToken)
		resolver := runner.NewResolver(verify.RemoteConfig{Runners: map[string]verify.RemoteRunner{
			"builder": {HTTPS: &verify.HTTPSRunner{URL: tls.URL + "/project.git"}},
		}}, runner.Options{})
		var announced, runToken string
		var gitLog strings.Builder
		var sawProgressWhilePushing bool
		var pushResults []error
		snapshot, code, err := runner.RunJob(ctx, resolver, "builder",
			job.Job{Kind: job.KindLint, SHA: sha, Base: &job.SourceBase{SHA: sha, Main: sha}, Linters: []string{"yaml"}},
			runner.RunJobOptions{GitRoot: clientDir, Stderr: &gitLog, HTTPClient: tls.Client(),
				OnUI: func(ui runner.UI) {
					announced, runToken = ui.URL, ui.Token
					sawProgressWhilePushing = len(pushResults) == 0 && strings.Contains(gitLog.String(), "Writing objects:")
				},
				OnPushDone: func(err error) { pushResults = append(pushResults, err) },
				OnResult: func(*testui.Snapshot) error {
					Expect(pushResults).To(Equal([]error{nil}))
					return nil
				},
			})
		Expect(err).NotTo(HaveOccurred(), "%s", gitLog.String())
		Expect(code).To(BeZero(), "%s", gitLog.String())
		Expect(sawProgressWhilePushing).To(BeTrue(), "%s", gitLog.String())
		Expect(gitLog.String()).NotTo(ContainSubstring("remote: gavel-run "))
		Expect(gitLog.String()).NotTo(ContainSubstring("remote: gavel-result "))
		Expect(runToken).NotTo(BeEmpty())
		Expect(gitLog.String()).NotTo(ContainSubstring(runToken))
		Expect(announced).To(HavePrefix(tls.URL + remote.HTTPRunPrefix))
		Expect(snapshot.Metadata.Kind).To(Equal(job.KindLint))
		bareRepo := filepath.Join(opts.RepoDir, "project.git")
		refs := exec.CommandContext(ctx, "git", "--git-dir", bareRepo, "for-each-ref", "--format=%(refname)", remote.HTTPSRunRefPrefix)
		left, err := refs.Output()
		Expect(err).NotTo(HaveOccurred())
		Expect(string(left)).To(BeEmpty())
		Expect(strings.Fields(serve.GitIn(bareRepo, "for-each-ref", "--format=%(objectname)", remote.BaseRefPrefix+"main"))).To(Equal([]string{sha}))
	}, SpecTimeout(time.Minute))
})
