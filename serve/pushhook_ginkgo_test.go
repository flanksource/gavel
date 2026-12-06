package serve

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("writeHooks", func() {
	It("writes executable pre- and post-receive shims that exec gavel's hook", func() {
		bare := GinkgoT().TempDir()
		Expect(writeHooks(bare, "/opt/my gavel/gavel")).To(Succeed())
		for _, phase := range []string{HookPreReceive, HookPostReceive} {
			path := filepath.Join(bare, "hooks", phase)
			info, err := os.Stat(path)
			Expect(err).NotTo(HaveOccurred())
			Expect(info.Mode().Perm() & 0o111).NotTo(BeZero())
			Expect(os.ReadFile(path)).To(Equal([]byte("#!/bin/sh\nexec '/opt/my gavel/gavel' ssh hook " + phase + "\n")))
		}
	})
})

var _ = Describe("planPush", func() {
	const gavel, dir = "/bin/gavel", "/work/it's"
	parse := func(options ...string) remote.PushRequest {
		req, err := remote.ParsePushOptions(options)
		Expect(err).NotTo(HaveOccurred())
		return req
	}

	It("runs gavel test then gavel lint with each job's selectors", func() {
		steps, err := planPush(parse("gavel.frameworks=go", "gavel.linters=ruff", "gavel.paths=pkg"), verify.SSHConfig{}, gavel, dir)
		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(Equal([]pushStep{
			{Label: "gavel test", Args: []string{gavel, "test", "--work-dir", dir, "--no-progress", "--framework=go", "pkg"}},
			{Label: "gavel lint", Args: []string{gavel, "lint", "--work-dir", dir, "--no-progress", "--linters=ruff", "pkg"}},
		}))
	})

	It("renders ssh.test with quoted selectors, dropping unset ones, and keeps gavel lint", func() {
		ssh := verify.SSHConfig{Test: "oipa-cli test --deploy-tree {{.Dir}} {{with .Tags}}--labels {{.}} {{end}}{{with .Focus}}--case {{.}} {{end}}{{.Paths}}"}
		steps, err := planPush(parse("gavel.tags=smoke", "gavel.tags=gl", "gavel.paths=a b.yaml", "gavel.paths=c.yaml"), ssh, gavel, dir)
		Expect(err).NotTo(HaveOccurred())
		command := `oipa-cli test --deploy-tree '/work/it'\''s' --labels 'smoke,gl' 'a b.yaml' 'c.yaml'`
		Expect(steps).To(Equal([]pushStep{
			{Label: "ssh.test: " + command, Args: []string{"bash", "-c", command}},
			{Label: "gavel lint", Args: []string{gavel, "lint", "--work-dir", dir, "--no-progress", "--tags=smoke", "--tags=gl", "a b.yaml", "c.yaml"}},
		}))
	})

	It("runs ssh.cmd alone for an unsteered push", func() {
		steps, err := planPush(parse("gavel.gate=true"), verify.SSHConfig{Cmd: "make ci"}, gavel, dir)
		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(Equal([]pushStep{{Label: "ssh.cmd: make ci", Args: []string{"bash", "-c", "make ci"}}}))
	})

	DescribeTable("refuses configurations that would ignore the push options",
		func(ssh verify.SSHConfig, options []string, reason string) {
			_, err := planPush(parse(options...), ssh, gavel, dir)
			Expect(err).To(MatchError(ContainSubstring(reason)))
		},
		Entry("ssh.cmd with selectors", verify.SSHConfig{Cmd: "make ci"}, []string{"gavel.kind=lint"}, "takes no gavel.* push options"),
		Entry("ssh.cmd with ssh.test", verify.SSHConfig{Cmd: "make ci", Test: "make test"}, nil, "keep ssh.cmd, or move it"),
		Entry("a template naming an unknown field", verify.SSHConfig{Lint: "lint {{.Labels}}"}, nil, "ssh.lint"),
	)
})

var _ = Describe("RunHook", func() {
	run := func(phase, updates string, options ...string) (int, string) {
		env := []string{}
		if len(options) > 0 {
			env = append(env, "GIT_PUSH_OPTION_COUNT="+strconv.Itoa(len(options)))
			for i, option := range options {
				env = append(env, "GIT_PUSH_OPTION_"+strconv.Itoa(i)+"="+option)
			}
		}
		var out bytes.Buffer
		// No repository: a ref that reached a checkout would fail the hook.
		code, err := RunHook(context.Background(), HookRequest{Phase: phase, GitDir: filepath.Join(GinkgoT().TempDir(), "missing.git"),
			Updates: strings.NewReader(updates), Env: env, Out: &out, GavelPath: "false"})
		Expect(err).NotTo(HaveOccurred())
		return code, out.String()
	}
	zero, sha := strings.Repeat("0", 40), strings.Repeat("a", 40)

	It("skips refs/gavel/* and deleted refs without running the push pipeline", func() {
		code, out := run(HookPostReceive, zero+" "+sha+" "+remote.OffloadRefPrefix+"run-1\n"+sha+" "+zero+" refs/heads/gone\n")
		Expect(code).To(BeZero(), out)
	})

	It("lets an ungated push through pre-receive without running it", func() {
		code, out := run(HookPreReceive, zero+" "+sha+" refs/heads/main\n", "gavel.kind=test")
		Expect(code).To(BeZero(), out)
	})

	It("leaves a gated push's jobs to pre-receive", func() {
		code, out := run(HookPostReceive, zero+" "+sha+" refs/heads/main\n", "gavel.gate=true")
		Expect(code).To(BeZero(), out)
	})

	It("refuses invalid push options in pre-receive", func() {
		code, out := run(HookPreReceive, zero+" "+sha+" refs/heads/main\n", "gavel.kind=deploy")
		Expect(code).To(Equal(1))
		Expect(out).To(ContainSubstring(`gavel.kind="deploy"`))
	})

	It("fails on an unknown phase", func() {
		_, err := RunHook(context.Background(), HookRequest{Phase: "update", Updates: strings.NewReader("")})
		Expect(err).To(MatchError(ContainSubstring(`hook phase "update"`)))
	})
})
