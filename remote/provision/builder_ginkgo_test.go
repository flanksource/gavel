package provision

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/gavel/remote"
	"github.com/flanksource/gavel/remote/job"
	"github.com/flanksource/gavel/serve"
	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

const (
	builderURL = "ssh://me@builder.lan:2223"
	// builderPreflight is a host whose gavel-proxy builder listens on the runner's port.
	builderPreflight = "git=git version 2.47.0\nid=ubuntu\nsudo=yes\nActiveState=inactive\nbuilder=loaded\nportOwner=gavel-proxy-ssh.service\n"
	proxyHelp        = "Flags:\n      --update   Replace only the programs of an installed builder\n"
	proxyUpdated     = "Using linux/amd64 binaries in /opt\nInstalled on me@builder.lan\n  /usr/local/bin/gavel\n  Restarted gavel-proxy.service and gavel-proxy-ssh.service\n"
)

var _ = Describe("a gavel-proxy builder", func() {
	answer := func(proxy *remote.ProxyInfo) remote.RunnerInfo {
		return remote.RunnerInfo{Version: "v1.2.3", Protocol: job.ProtocolVersion, OS: "linux", Arch: "amd64", Proxy: proxy}
	}
	var f *provisionFixture
	var runner verify.RemoteRunner
	BeforeEach(func() {
		f = newProvisionFixture(linuxSudoProbe)
		runner = verify.RemoteRunner{SSH: &verify.SSHRunner{URL: builderURL, KnownHosts: "~/.gavel/known_hosts"}}
		f.store.home = map[string]verify.RemoteRunner{"builder": runner}
		f.runner.replies["systemctl show "+systemUnit] = builderPreflight
		f.runner.replies["--help"], f.runner.replies["-y"] = proxyHelp, proxyUpdated
	})
	localCalls := func() [][]string {
		var calls [][]string
		for _, call := range f.runner.calls {
			if call[0] == gavelProxy {
				calls = append(calls, call)
			}
		}
		return calls
	}

	Describe("updated", func() {
		var opts UpdateOptions
		BeforeEach(func() {
			opts = UpdateOptions{ManageOptions: ManageOptions{Name: "builder", Runner: runner, SSHPort: 22}}
		})
		built := func() string { return filepath.Join(f.root, ".bin", "gavel_linux_amd64") }

		DescribeTable("is recognised and handed to gavel-proxy, without gavel changing the host",
			func(proxy bool, listener *remote.ProxyInfo, wantHint string) {
				opts.Runner.SSH.Proxy, f.handshaker.info = proxy, answer(listener)
				result, err := f.p.Update(ctx(), opts)
				Expect(err).NotTo(HaveOccurred())
				Expect(localCalls()).To(Equal([][]string{
					{"gavel-proxy", "install", "--help"},
					{"gavel-proxy", "install", "--remote", "me@builder.lan", "--update", "--gavel", built(), "-y"},
				}))
				Expect(uploaded(f)).To(BeFalse())
				Expect(remoteCommands(f.runner.calls)).To(HaveEach(Or(ContainSubstring("portOwner="), ContainSubstring("uname"), Equal(statusCall))))
				Expect(states(result.Steps)).To(Equal(map[string]StepState{StepBuild: StateChanged, stepBuilder: StateChanged, stepDashboard: StateUnchanged}))
				Expect(result.Steps[1].Output).To(ContainElement("  Restarted gavel-proxy.service and gavel-proxy-ssh.service"))
				Expect([]any{result.Builder, result.Hint, f.store.upserted}).To(Equal([]any{true, wantHint, map[string]verify.RemoteRunner(nil)}))
			},
			Entry("by its unit, from a listener that does not say so", false, nil,
				"to save that it is a gavel-proxy builder, run gavel remote add builder me@builder.lan --port 2223"),
			Entry("by its listener", false, &remote.ProxyInfo{}, "to save that it is a gavel-proxy builder, run gavel remote add builder me@builder.lan --port 2223"),
			Entry("by its config", true, nil, ""),
			Entry("with an API that is not saved", true, &remote.ProxyInfo{APIPort: 2224}, "to save its API, run gavel remote add builder me@builder.lan --port 2223"),
		)

		It("returns gavel-proxy's failure", func() {
			f.runner.errs = map[string]error{"-y": errors.New("gavel-proxy install: exit status 1: the builder is busy")}
			result, err := f.p.Update(ctx(), opts)
			Expect(err).To(MatchError(ContainSubstring("update the gavel-proxy builder me@builder.lan:22: gavel-proxy install: exit status 1: the builder is busy")))
			Expect(plain(result.Pretty())).To(And(HavePrefix("Updating runner builder failed: "+builderURL+"\n"), Not(ContainSubstring("after"))))
		})

		It("reports an unchanged builder as such", func() {
			f.runner.replies["-y"] = "Installed on me@builder.lan\n  Already up to date\n"
			result, err := f.p.Update(ctx(), opts)
			Expect(err).NotTo(HaveOccurred())
			Expect(states(result.Steps)[stepBuilder]).To(Equal(StateUnchanged))
		})

		It("runs gavel-proxy's own preview in a dry run, which builds the checkout itself", func() {
			opts.DryRun, opts.SSHPort = true, 2200
			f.runner.replies["--dry-run"] = "Would install on me@builder.lan\n"
			result, err := f.p.Update(ctx(), opts)
			Expect(err).NotTo(HaveOccurred())
			Expect(localCalls()[1:]).To(Equal([][]string{
				{"gavel-proxy", "install", "--remote", "me@builder.lan", "--update", "--port", "2200", "--gavel", f.root, "--dry-run"},
			}))
			Expect(plain(result.Pretty())).To(And(ContainSubstring("Dry run of gavel remote update builder: nothing was changed."), ContainSubstring("      Would install on me@builder.lan"),
				HaveSuffix("run gavel remote add builder me@builder.lan:2200 --port 2223")))
		})

		It("leaves a release that is not downloaded out of the preview, and says so", func() {
			opts.DryRun, opts.Binary.CacheDir = true, GinkgoT().TempDir()
			f.p.WorkDir = GinkgoT().TempDir()
			result, err := f.p.Update(ctx(), opts)
			Expect(err).NotTo(HaveOccurred())
			Expect(localCalls()[1]).NotTo(ContainElement("--gavel"))
			Expect(result.Steps[1].Reason).To(Equal("gavel-proxy would update the builder, also with gavel v1.2.3, which is not downloaded yet and so not in this preview"))
		})

		DescribeTable("is refused before anything changes",
			func(arrange func(), want string) {
				arrange()
				_, err := f.p.Update(ctx(), opts)
				Expect(err).To(MatchError(want))
				Expect(f.runner.calls).NotTo(ContainElement(Or(ContainElement("-y"), Satisfy(mutating))))
			},
			Entry("on Kubernetes", func() { f.handshaker.info = answer(&remote.ProxyInfo{Kubernetes: true}) },
				"runner builder is a gavel-proxy builder on Kubernetes, whose image brings its gavel: upgrade the gavel-proxy Helm chart on its cluster instead. Nothing was changed"),
			Entry("saved as a builder, on a host without one", func() {
				opts.Runner.SSH.Proxy = true
				f.runner.replies["systemctl show "+systemUnit] = "builder=not-found\n"
			}, "runner builder is saved as a gavel-proxy builder, but me@builder.lan:22 has no gavel-proxy-ssh.service. If it runs on Kubernetes, upgrade the gavel-proxy Helm chart on its cluster instead. "+
				"If the host has a plain gavel now, run gavel remote rm builder, then add it again"),
			Entry("with flags for a plain runner", func() {
				opts.System, opts.Dependencies, opts.SSHConfig, opts.Skip = true, true, "/scratch/config", []string{StepConfig}
			}, "runner builder is a gavel-proxy builder, which does not take --dependencies, --skip, --ssh-config, --system: rerun without"),
			Entry("without gavel-proxy on this machine", func() {
				f.runner.errs = map[string]error{"--help": fmt.Errorf("gavel-proxy install --help: %w: ", &exec.Error{Name: gavelProxy, Err: exec.ErrNotFound})}
			}, "runner builder is a gavel-proxy builder, and updating it needs gavel-proxy on this machine, which has none: "+
				"install v0.0.26 or newer from https://flanksource.github.io/gavel-proxy/guides/install/. Nothing was changed"),
			Entry("with a gavel-proxy that cannot update", func() { f.runner.replies["--help"] = "Flags:\n      --replace\n" },
				"this machine's gavel-proxy is too old to update runner builder, a gavel-proxy builder: "+
					"install v0.0.26 or newer from https://flanksource.github.io/gavel-proxy/guides/install/. Nothing was changed"),
		)

		It("does not touch the host of a Kubernetes builder", func() {
			f.handshaker.info = answer(&remote.ProxyInfo{Kubernetes: true})
			_, err := f.p.Update(ctx(), opts)
			Expect(err).To(HaveOccurred())
			Expect(f.runner.calls).To(BeEmpty())
		})

		It("is not replaced by the gavel of a --system runner beside it", func() {
			opts.Runner.SSH.URL, opts.System = "ssh://me@builder.lan:2222", true
			f.runner.replies["systemctl show "+systemUnit] = "builder=loaded\n"
			_, err := f.p.Update(ctx(), opts)
			Expect(err).To(MatchError(ContainSubstring("has a gavel-proxy builder, which runs the /usr/local/bin/gavel that --system would replace")))
			Expect(uploaded(f)).To(BeFalse())
		})
	})

	Describe("added", func() {
		opts := AddOptions{Name: "builder", Target: Target{User: "me", Host: "builder.lan"}, Port: 2223}
		hostKeyCall := "sudo -n /usr/local/bin/gavel ssh host-key --check --data-dir /var/lib/gavel-proxy-ssh/.gavel"

		It("is trusted and saved with its API, and gets no gavel, key or service", func() {
			f.store.home = nil
			f.handshaker.info = answer(&remote.ProxyInfo{APIPort: 2224})
			result, err := f.p.Add(ctx(), opts)
			Expect(err).NotTo(HaveOccurred())
			commands := remoteCommands(f.runner.calls)
			Expect(commands[len(commands)-2:]).To(Equal([]string{hostKeyCall, statusCall}))
			Expect(f.runner.calls).NotTo(ContainElement(Satisfy(mutating)))
			Expect(os.ReadFile(f.knownHosts())).To(Equal([]byte("[builder.lan]:2223 " + f.hostKey + "\n")))
			want := verify.RemoteRunner{SSH: &verify.SSHRunner{URL: builderURL, Proxy: true, API: "https://builder.lan:2224",
				Identity: filepath.Join(f.home, ".ssh", "id_ed25519"), KnownHosts: f.knownHosts()}}
			Expect(f.store.upserted).To(Equal(map[string]verify.RemoteRunner{"builder": want}))
			Expect(plain(result.Pretty())).To(ContainSubstring("builder   gavel-proxy, which installs and updates its gavel, API https://builder.lan:2224"))
		})

		It("only saves what is missing when it already answers, as on Kubernetes, whose host takes no ssh", func() {
			runner.SSH.DashboardPort, runner.Env = 58817, verify.RemoteEnv{Forward: []string{"CI"}}
			f.store.home["builder"] = runner
			f.handshaker.info = answer(&remote.ProxyInfo{APIPort: 2224, Kubernetes: true})
			_, err := f.p.Add(ctx(), opts)
			Expect(err).NotTo(HaveOccurred())
			Expect(f.runner.calls).To(Equal([][]string{{"ssh", "-G", "me@builder.lan"}}))
			want := *runner.SSH
			want.Proxy, want.API = true, "https://builder.lan:2224"
			Expect(f.store.upserted).To(Equal(map[string]verify.RemoteRunner{"builder": {SSH: &want, Env: runner.Env}}))
		})

		It("keeps the API that is saved, and loses it with another host", func() {
			runner.SSH.Proxy, runner.SSH.API = true, "https://builds.example"
			f.store.home["builder"] = runner
			f.handshaker.info = answer(&remote.ProxyInfo{APIPort: 2224})
			result, err := f.p.Add(ctx(), opts)
			Expect(err).NotTo(HaveOccurred())
			Expect(states(result.Steps)).To(Equal(map[string]StepState{StepConfig: StateUnchanged}))

			f.runner.sshG = "user me\nhostname other.lan\nport 22\n"
			_, err = f.p.Add(ctx(), opts)
			Expect(err).NotTo(HaveOccurred())
			Expect(f.store.upserted["builder"].SSH.API).To(Equal("https://other.lan:2224"))
		})

		It("is not saved when it does not answer", func() {
			f.store.home, f.handshaker.err = nil, errors.New("connect builder.lan:2223: i/o timeout")
			_, err := f.p.Add(ctx(), opts)
			Expect(err).To(MatchError(ContainSubstring("i/o timeout")))
			Expect(f.store.upserted).To(BeEmpty())
		})

		It("refuses flags that install a plain runner", func() {
			refused := opts
			refused.System, refused.Binary.Version = true, "v1.2.3"
			_, err := f.p.Add(ctx(), refused)
			Expect(err).To(MatchError("runner builder is a gavel-proxy builder, which does not take --system, --version: rerun without"))
		})
	})

	DescribeTable("keeps its gavel when it is removed with --uninstall",
		func(saved bool, listener *remote.ProxyInfo) {
			runner.SSH.Proxy, f.handshaker.info = saved, answer(listener)
			remove := RemoveOptions{ManageOptions: ManageOptions{Name: "builder", Runner: runner, SSHPort: 22, System: true}, Uninstall: true}
			_, err := f.p.Remove(ctx(), remove)
			Expect(err).To(MatchError("runner builder is a gavel-proxy builder, whose gavel is not removed with --uninstall. Run gavel remote rm builder without it to only forget the runner"))
			Expect(strings.Join(remoteCommands(f.runner.calls), "\n")).NotTo(ContainSubstring("--uninstall"))
			Expect(f.store.removed).To(BeEmpty())
		},
		Entry("by its config", true, nil),
		Entry("by its listener", false, &remote.ProxyInfo{Kubernetes: true}),
		Entry("by its unit", false, nil),
	)

	DescribeTable("is shown by status, with the command that saves what is missing",
		func(saved verify.SSHRunner, info remote.RunnerInfo, wantHint, wantKind string) {
			saved.URL, f.handshaker.info = builderURL, info
			rows, err := f.p.Status(ctx(), StatusOptions{Runners: map[string]verify.RemoteRunner{"builder": {SSH: &saved}}})
			Expect(err).NotTo(HaveOccurred())
			Expect([]any{rows[0].Proxy, rows[0].API, rows[0].Hint, rows[0].kind()}).To(Equal([]any{true, saved.API, wantHint, wantKind}))
			Expect(f.store.upserted).To(BeEmpty())
		},
		Entry("not saved as one", verify.SSHRunner{}, answer(&remote.ProxyInfo{APIPort: 2224}),
			"To save that it is a gavel-proxy builder, run gavel remote add builder me@builder.lan --port 2223", "ssh (gavel-proxy)"),
		Entry("without its API", verify.SSHRunner{Proxy: true}, answer(&remote.ProxyInfo{APIPort: 2224}),
			"To save its API, run gavel remote add builder me@builder.lan --port 2223", "ssh (gavel-proxy)"),
		Entry("saved in full", verify.SSHRunner{Proxy: true, API: "https://builder.lan:2224"}, answer(&remote.ProxyInfo{APIPort: 2224}), "", "ssh (gavel-proxy)"),
		Entry("known only from its config", verify.SSHRunner{Proxy: true}, answer(nil), "", "ssh (gavel-proxy)"),
		Entry("an old one on Kubernetes", verify.SSHRunner{}, remote.RunnerInfo{Version: "v1.2.2", Protocol: job.ProtocolVersion, Proxy: &remote.ProxyInfo{Kubernetes: true}},
			"To save that it is a gavel-proxy builder, run gavel remote add builder me@builder.lan --port 2223",
			"ssh (gavel-proxy on Kubernetes)"),
	)
})

var _ = Describe("status of a builder's jobs", func() {
	DescribeTable("asks the builder over its API, or over ssh when that lets us in",
		func(saved verify.SSHRunner, handshake, builder error, wantSlots string, wantHealth Health, wantText string) {
			f := newProvisionFixture(linuxSudoProbe)
			saved.URL, f.handshaker.info, f.handshaker.err = builderURL, remote.RunnerInfo{Version: "v1.2.3", Protocol: job.ProtocolVersion, Proxy: &remote.ProxyInfo{}}, handshake
			rows, err := f.p.Status(ctx(), StatusOptions{Runners: map[string]verify.RemoteRunner{"builder": {SSH: &saved}},
				Builder: func(context.Context, string) (BuilderReading, error) {
					return BuilderReading{Slots: BuilderSlots{Used: 2, Limit: 2, Queued: 1}, Jobs: []BuilderJob{{ID: "job7", State: JobRunning, Description: "gavel lint", Created: time.Now()}}}, builder
				}})
			Expect(err).NotTo(HaveOccurred())
			Expect([]any{rows[0].Slots.String(), rows[0].Health()}).To(Equal([]any{wantSlots, wantHealth}))
			Expect(plain(rows.Pretty())).To(ContainSubstring(wantText))
		},
		Entry("over ssh", verify.SSHRunner{}, nil, nil, "2 of 2", Health{HealthOK, "Online"}, "running    job7  gavel lint  0s"),
		Entry("over its API, though ssh does not answer", verify.SSHRunner{Proxy: true, API: "https://builder.lan:2224"}, errors.New("connection refused"), nil, "2 of 2", Health{HealthWarning, "Online, but not over ssh"}, "Connection refused"),
		Entry("not when ssh does not answer and it has no API", verify.SSHRunner{Proxy: true}, errors.New("connection refused"), nil, "", Health{HealthError, "Unreachable"}, "Check that its host is on and that this machine can reach it"),
		Entry("and says why it cannot tell", verify.SSHRunner{Proxy: true}, nil, errors.New("access denied"), "", Health{HealthWarning, "Online, job slots unknown"}, "Access denied"),
	)
})

var _ = Describe("ParsePreflight", func() {
	It("reads who listens on the port and whether a builder is installed", func() {
		pre, err := ParsePreflight(builderPreflight)
		Expect(err).NotTo(HaveOccurred())
		Expect(pre).To(Equal(Preflight{Git: "git version 2.47.0", OSID: "ubuntu", CanSudo: true, PortOwner: serve.BuilderUnitName, BuilderInstalled: true}))
	})

	It("runs in a plain sh", func() {
		Expect(exec.Command("sh", "-n", "-c", preflightScript(2223)).Run()).To(Succeed())
	})
})
