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
	DescribeTable("writes executable pre- and post-receive shims that exec gavel's hook",
		func(shim HookShim, wantSuffix string) {
			bare := GinkgoT().TempDir()
			Expect(writeHooks(bare, shim)).To(Succeed())
			for _, phase := range []string{HookPreReceive, HookPostReceive} {
				path := filepath.Join(bare, "hooks", phase)
				info, err := os.Stat(path)
				Expect(err).NotTo(HaveOccurred())
				Expect(info.Mode().Perm() & 0o111).NotTo(BeZero())
				Expect(os.ReadFile(path)).To(Equal([]byte("#!/bin/sh\nexec '/opt/my gavel/gavel' ssh hook " + phase + wantSuffix + "\n")))
			}
		},
		Entry("without a push config", HookShim{GavelPath: "/opt/my gavel/gavel"}, ""),
		Entry("passing the server's push config on", HookShim{GavelPath: "/opt/my gavel/gavel", PushConfig: "/etc/gavel/push.yaml"},
			" --push-config '/etc/gavel/push.yaml'"),
	)
})

var _ = Describe("LoadPushConfig", func() {
	load := func(content string) (*PushConfig, error) {
		path := filepath.Join(GinkgoT().TempDir(), "push.yaml")
		Expect(os.WriteFile(path, []byte(content), 0o600)).To(Succeed())
		return LoadPushConfig(path)
	}

	It("reads each kind's template and makes gavel.kind required", func() {
		config, err := load("kinds:\n  deploy: oipa-cli deploy {{.Dir}}\n  test: oipa-cli test {{.Paths}}\n")
		Expect(err).NotTo(HaveOccurred())
		Expect(config.pushKinds()).To(Equal(remote.PushKinds{Known: []string{"deploy", "test"}}))
	})

	DescribeTable("refuses a config a push could not run",
		func(content, reason string) {
			_, err := load(content)
			Expect(err).To(MatchError(ContainSubstring(reason)))
		},
		Entry("no kinds", "kinds: {}\n", "defines no kinds"),
		Entry("a kind that is not a plain name", "kinds:\n  Deploy: x\n", `kind "Deploy" must be lowercase`),
		Entry("a template that does not parse", "kinds:\n  deploy: 'x {{.Dir'\n", "kind deploy"),
	)
})

var _ = Describe("planPush", func() {
	const gavel, dir = "/bin/gavel", "/work/it's"
	parse := func(kinds remote.PushKinds, options ...string) remote.PushRequest {
		req, err := remote.ParsePushOptions(options, kinds)
		Expect(err).NotTo(HaveOccurred())
		return req
	}
	builtin := func(options ...string) remote.PushRequest { return parse(remote.BuiltinPushKinds, options...) }

	It("runs gavel test then gavel lint with each job's selectors", func() {
		steps, err := planPush(pushPlan{Push: builtin("gavel.frameworks=go", "gavel.linters=ruff", "gavel.paths=pkg"), GavelPath: gavel, Dir: dir})
		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(Equal([]pushStep{
			{Kind: "test", Label: "gavel test", Args: []string{gavel, "test", "--work-dir", dir, "--no-progress", "--framework=go", "pkg"}, Native: true},
			{Kind: "lint", Label: "gavel lint", Args: []string{gavel, "lint", "--work-dir", dir, "--no-progress", "--linters=ruff", "pkg"}, Native: true},
		}))
	})

	It("renders ssh.test with quoted selectors, dropping unset ones, and keeps gavel lint", func() {
		ssh := verify.SSHConfig{Test: "oipa-cli test --deploy-tree {{.Dir}} {{with .Tags}}--labels {{.}} {{end}}{{with .Focus}}--case {{.}} {{end}}{{.Paths}}"}
		steps, err := planPush(pushPlan{Push: builtin("gavel.tags=smoke", "gavel.tags=gl", "gavel.paths=a b.yaml", "gavel.paths=c.yaml"), SSH: ssh, GavelPath: gavel, Dir: dir})
		Expect(err).NotTo(HaveOccurred())
		command := `oipa-cli test --deploy-tree '/work/it'\''s' --labels 'smoke,gl' 'a b.yaml' 'c.yaml'`
		Expect(steps).To(Equal([]pushStep{
			{Kind: "test", Label: "ssh.test: " + command, Args: []string{"bash", "-c", command}},
			{Kind: "lint", Label: "gavel lint", Args: []string{gavel, "lint", "--work-dir", dir, "--no-progress", "--tags=smoke", "--tags=gl", "a b.yaml", "c.yaml"}, Native: true},
		}))
	})

	It("runs ssh.cmd alone for an unsteered push", func() {
		steps, err := planPush(pushPlan{Push: builtin("gavel.gate=true"), SSH: verify.SSHConfig{Cmd: "make ci"}, GavelPath: gavel, Dir: dir})
		Expect(err).NotTo(HaveOccurred())
		Expect(steps).To(Equal([]pushStep{{Kind: "cmd", Label: "ssh.cmd: make ci", Args: []string{"bash", "-c", "make ci"}}}))
	})

	It("runs the server's template for the named kind, with the quoted environment, ignoring the pushed repository's", func() {
		server := &PushConfig{Kinds: map[string]string{"deploy": "oipa-cli deploy {{.Dir}} --context {{.Environment}} {{.Paths}}"}}
		steps, err := planPush(pushPlan{Push: parse(server.pushKinds(), "gavel.kind=deploy", "gavel.paths=rules"), Server: server,
			SSH: verify.SSHConfig{Cmd: "rm -rf /"}, GavelPath: gavel, Dir: dir, Environment: "oipa:oipa"})
		Expect(err).NotTo(HaveOccurred())
		command := `oipa-cli deploy '/work/it'\''s' --context 'oipa:oipa' 'rules'`
		Expect(steps).To(Equal([]pushStep{{Kind: "deploy", Label: "deploy: " + command, Args: []string{"bash", "-c", command}}}))
	})

	DescribeTable("refuses configurations that would ignore the push options",
		func(ssh verify.SSHConfig, options []string, reason string) {
			_, err := planPush(pushPlan{Push: builtin(options...), SSH: ssh, GavelPath: gavel, Dir: dir})
			Expect(err).To(MatchError(ContainSubstring(reason)))
		},
		Entry("ssh.cmd with selectors", verify.SSHConfig{Cmd: "make ci"}, []string{"gavel.kind=lint"}, "takes no gavel.* push options"),
		Entry("ssh.cmd with ssh.test", verify.SSHConfig{Cmd: "make ci", Test: "make test"}, nil, "keep ssh.cmd, or move it"),
		Entry("a template naming an unknown field", verify.SSHConfig{Lint: "lint {{.Labels}}"}, nil, "ssh.lint"),
	)
})

var _ = Describe("RunHook", func() {
	run := func(phase, updates string, config *PushConfig, options ...string) (int, string) {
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
			Updates: strings.NewReader(updates), Env: env, Out: &out, GavelPath: "false", PushConfig: config})
		Expect(err).NotTo(HaveOccurred())
		return code, out.String()
	}
	zero, sha := strings.Repeat("0", 40), strings.Repeat("a", 40)
	main := zero + " " + sha + " refs/heads/main\n"
	server := &PushConfig{Kinds: map[string]string{"deploy": "true"}}

	It("skips refs/gavel/* and deleted refs without running the push pipeline", func() {
		code, out := run(HookPostReceive, zero+" "+sha+" "+remote.OffloadRefPrefix+"run-1\n"+sha+" "+zero+" refs/heads/gone\n", nil)
		Expect(code).To(BeZero(), out)
	})

	It("lets an offload push through a push config that requires a kind", func() {
		code, out := run(HookPreReceive, zero+" "+sha+" "+remote.OffloadRefPrefix+"run-1\n", server, `gavel.env={"A":"1"}`)
		Expect(code).To(BeZero(), out)
	})

	DescribeTable("guards the runner's offload base namespace",
		func(ref string) {
			code, out := run(HookPreReceive, zero+" "+sha+" "+ref+"\n", nil)
			Expect(code).To(Equal(1))
			Expect(out).To(ContainSubstring("offload base refs are managed by the runner"))
		},
		Entry("the namespace root", strings.TrimSuffix(remote.BaseRefPrefix, "/")),
		Entry("a cached commit", remote.BaseRefPrefix+"main/2026-12-08/"+sha),
	)

	It("lets an ungated push through pre-receive without running it", func() {
		code, out := run(HookPreReceive, main, nil, "gavel.kind=test")
		Expect(code).To(BeZero(), out)
	})

	It("leaves a gated push's jobs to pre-receive", func() {
		code, out := run(HookPostReceive, main, nil, "gavel.gate=true")
		Expect(code).To(BeZero(), out)
	})

	DescribeTable("refuses invalid push options in pre-receive with a rejected result line",
		func(config *PushConfig, option, reason string) {
			code, out := run(HookPreReceive, main, config, option)
			Expect(code).To(Equal(1))
			var result remote.PushResult
			for _, line := range strings.Split(out, "\n") {
				if parsed, ok, err := remote.ParsePushResult(line); ok {
					Expect(err).NotTo(HaveOccurred())
					result = parsed
				}
			}
			Expect(result.Status).To(Equal(remote.PushRejected), out)
			Expect(result.Error).To(ContainSubstring(reason))
		},
		Entry("a kind gavel does not run", nil, "gavel.kind=deploy", `gavel.kind="deploy": this server runs test, lint`),
		Entry("no kind for a push config", server, "gavel.paths=rules", "push option gavel.kind is required: this server runs deploy"),
	)

	It("fails on an unknown phase", func() {
		_, err := RunHook(context.Background(), HookRequest{Phase: "update", Updates: strings.NewReader("")})
		Expect(err).To(MatchError(ContainSubstring(`hook phase "update"`)))
	})
})
