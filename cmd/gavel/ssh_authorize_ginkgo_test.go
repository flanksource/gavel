package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	gossh "golang.org/x/crypto/ssh"
)

var _ = Describe("gavel ssh authorize", func() {
	It("reports in JSON whether --check found the key and whether authorizing added it, writing only when not --check", func() {
		dir := GinkgoT().TempDir()
		public, _, err := ed25519.GenerateKey(rand.Reader)
		Expect(err).NotTo(HaveOccurred())
		key, err := gossh.NewPublicKey(public)
		Expect(err).NotTo(HaveOccurred())
		keyFile := filepath.Join(dir, "id.pub")
		Expect(os.WriteFile(keyFile, gossh.MarshalAuthorizedKey(key), 0o600)).To(Succeed())
		dataDir := filepath.Join(dir, "data")
		run := func(check bool) string {
			out, err := runSSHAuthorize(SSHAuthorizeOptions{Args: []string{keyFile}, DataDir: dataDir, Check: check})
			Expect(err).NotTo(HaveOccurred())
			data, err := json.Marshal(out)
			Expect(err).NotTo(HaveOccurred())
			return string(data)
		}
		want := func(authorized, added bool) string {
			data, err := json.Marshal(map[string]any{"path": filepath.Join(dataDir, "authorized_keys"), "fingerprint": gossh.FingerprintSHA256(key), "authorized": authorized, "added": added})
			Expect(err).NotTo(HaveOccurred())
			return string(data)
		}

		Expect(run(true)).To(MatchJSON(want(false, false)))
		Expect(dataDir).NotTo(BeADirectory())
		Expect([]string{run(false), run(false), run(true)}).To(HaveExactElements(MatchJSON(want(true, true)), MatchJSON(want(true, false)), MatchJSON(want(true, false))))
	})
})
