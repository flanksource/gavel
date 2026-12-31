package verify_test

import (
	"bytes"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"gopkg.in/yaml.v3"

	_ "github.com/flanksource/gavel/fixtures/kinds/dbconn"
	"github.com/flanksource/gavel/verify"
)

var _ = Describe("connections of a hook", func() {
	var dir string

	BeforeEach(func() {
		GinkgoT().Setenv("XDG_CONFIG_HOME", GinkgoT().TempDir())
		GinkgoT().Setenv(verify.PushedCommitEnv, "")
		dir = GinkgoT().TempDir()
		Expect(os.MkdirAll(filepath.Join(dir, ".connections"), 0o700)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(dir, ".connections", "lab.yaml"), []byte("apiVersion: mission-control.flanksource.com/v1\nkind: Connection\nmetadata: {name: lab}\n"+
			"spec: {type: postgres, url: {value: 'postgres://db.example:5432/app'}, username: {value: ada}, password: {value: hunter2}}\n"), 0o600)).To(Succeed())
	})

	run := func(hook string) (string, error) {
		GinkgoHelper()
		var step verify.HookStep
		Expect(yaml.Unmarshal([]byte(hook), &step)).To(Succeed())
		var out bytes.Buffer
		err := verify.RunHookStep(dir, "seed", step, &out)
		return out.String(), err
	}

	It("sets their variables for the hook, resolved from its project", func() {
		out, err := run(`{run: 'echo "$PGUSER $TOKEN"', connections: [lab, {connection: lab, env: {TOKEN: password}}]}`)
		Expect(err).NotTo(HaveOccurred())
		Expect(out).To(Equal("ada hunter2\n"))
	})

	It("runs nothing when one cannot be had", func() {
		out, err := run(`{run: 'echo ran', connections: [missing]}`)
		Expect(err).To(MatchError(And(ContainSubstring(`hook "seed"`), ContainSubstring("missing"))))
		Expect(out).To(BeEmpty())
	})

	It("needs to be told how long a temporary credential lasts", func() {
		_, err := run(`{run: 'echo ran', connections: [{connection: lab, access: temporary}]}`)
		Expect(err).To(MatchError(ContainSubstring("set ttl")))
	})

	It("refuses them to a run for a pushed branch, and still runs a hook without any", func() {
		GinkgoT().Setenv(verify.PushedCommitEnv, "0123abc")
		out, err := run(`{run: 'echo ran', connections: [lab]}`)
		Expect(err).To(MatchError(ContainSubstring("pushed branch")))
		Expect(out).To(BeEmpty())
		out, err = run(`{run: 'echo ran'}`)
		Expect(err).NotTo(HaveOccurred())
		Expect(out).To(Equal("ran\n"))
	})
})
