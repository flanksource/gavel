package provision

import (
	"errors"

	"github.com/flanksource/gavel/verify"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Proxy registration", func() {
	const endpoint = "ssh://me@builder.lan:2223"
	It("protects the managed port and shared binary even for unmarked SSH runners", func() {
		f := newProvisionFixture(linuxSudoProbe)
		f.runner.replies["systemctl show "+systemUnit] = "ActiveState=inactive\nproxy={ path=/usr/local/bin/gavel ; argv[]=/usr/local/bin/gavel ssh serve --port 2223 ; }\n"
		runner := verify.RemoteRunner{SSH: &verify.SSHRunner{URL: endpoint}}
		_, err := f.p.Update(ctx(), UpdateOptions{ManageOptions: ManageOptions{Name: "builder", Runner: runner, SSHPort: 22}})
		Expect(err).To(MatchError(ContainSubstring("gavel-proxy install")))
		_, err = f.p.Add(ctx(), addOpts(true))
		Expect(err).To(MatchError(ContainSubstring("gavel-proxy install")))
		Expect(uploaded(f)).To(BeFalse())
	})
	It("pins the authenticated key and preserves repository, identity and job settings on adoption", func() {
		f := newProvisionFixture(linuxSudoProbe)
		existing := verify.RemoteRunner{SSH: &verify.SSHRunner{URL: endpoint + "/acme/app", Identity: "~/.ssh/work"}, Env: verify.RemoteEnv{Forward: []string{"CI"}}}
		f.store.home = map[string]verify.RemoteRunner{"builder": existing}
		o := ProxyRegistration{Name: "builder", URL: endpoint, DryRun: true, DashboardPort: 58817}
		Expect(f.p.RegisterProxy(ctx(), o)).To(Succeed())
		Expect(f.handshaker.runners).To(BeEmpty())
		Expect(f.store.upserted).To(BeEmpty())
		o.DryRun, o.HostKey = false, f.hostKey
		Expect(f.p.RegisterProxy(ctx(), o)).To(Succeed())
		got := f.store.upserted[o.Name]
		Expect(got.SSH).NotTo(BeNil())
		Expect(KnownHostCurrent(got.SSH.KnownHosts, "builder.lan", 2223, f.hostKey)).To(BeTrue())
		Expect(got).To(Equal(verify.RemoteRunner{SSH: &verify.SSHRunner{URL: endpoint + "/acme/app", Identity: "~/.ssh/work", Proxy: true, KnownHosts: got.SSH.KnownHosts, DashboardPort: 58817}, Env: existing.Env}))
		Expect(existing.SSH.Proxy).To(BeFalse())
		Expect(f.handshaker.runners).To(HaveLen(1))
		f.store.home[o.Name] = got
		Expect(f.p.RegisterProxy(ctx(), o)).To(Succeed())
		Expect(f.store.upserted[o.Name]).To(Equal(got))
		f.handshaker.info.Version = "v0.0.1"
		Expect(f.p.statusRow(ctx(), o.Name, got).Hint).To(ContainSubstring("gavel-proxy install"))
	})

	It("rejects an unrelated registration before deployment and leaves failed handshakes unregistered", func() {
		f := newProvisionFixture(linuxSudoProbe)
		f.store.home = map[string]verify.RemoteRunner{"taken": {SSH: &verify.SSHRunner{URL: "ssh://elsewhere:2223"}}}
		o := ProxyRegistration{Name: "taken", URL: endpoint, DryRun: true}
		Expect(f.p.RegisterProxy(ctx(), o)).To(MatchError(ContainSubstring("already")))
		o.Name, o.DryRun, o.HostKey = "worker", false, f.hostKey
		f.handshaker.err = errors.New("key refused")
		Expect(f.p.RegisterProxy(ctx(), o)).To(MatchError(ContainSubstring("key refused")))
		Expect(f.store.upserted).To(BeEmpty())
		Expect(f.knownHosts()).NotTo(BeAnExistingFile())
	})
})
