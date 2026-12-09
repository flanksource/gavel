package main

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestFingerprints(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Gavel frontend fingerprints")
}

var _ = Describe("Gavel frontend fingerprints", func() {
	It("retains the fingerprint after backend-only edits and changes it after frontend edits", func() {
		root := GinkgoT().TempDir()
		write := func(file, text string) {
			Expect(os.WriteFile(filepath.Join(root, file), []byte(text), 0o644)).To(Succeed())
		}
		hash := func() []byte {
			sum := sha256.New()
			Expect(hashInputs(sum, root)).To(Succeed())
			return sum.Sum(nil)
		}
		write("handler.go", "package ui")
		write("entry.ts", "export const label = 'one'")
		original := hash()
		write("handler.go", "package ui\nconst label = \"two\"")
		Expect(hash()).To(Equal(original))
		write("entry.ts", "export const label = 'two'")
		Expect(hash()).NotTo(Equal(original))
	})
})
