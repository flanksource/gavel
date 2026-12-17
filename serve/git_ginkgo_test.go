package serve

import (
	"os"
	"path/filepath"
	"sync"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("ensureBareRepo", func() {
	It("initializes one bare repository once when concurrent first pushes race for it", func() {
		const pushes = 8
		dir := GinkgoT().TempDir()
		errs := make([]error, pushes)
		var wg sync.WaitGroup
		for i := range pushes {
			wg.Add(1)
			go func() {
				defer wg.Done()
				errs[i] = ensureBareRepo(dir, "acme.git")
			}()
		}
		wg.Wait()
		Expect(errs).To(HaveEach(BeNil()))
		Expect(filepath.Join(dir, "acme.git", "HEAD")).To(BeARegularFile())
	})

	DescribeTable("refuses a repository that resolves outside its directory", func(name string, link bool) {
		parent := GinkgoT().TempDir()
		dir := filepath.Join(parent, "repos")
		Expect(os.MkdirAll(dir, 0o755)).To(Succeed())
		if link {
			Expect(os.Symlink(parent, filepath.Join(dir, "escape"))).To(Succeed())
		}
		Expect(ensureBareRepo(dir, name)).NotTo(Succeed())
		Expect(filepath.Join(parent, "outside.git")).NotTo(BeADirectory())
	},
		Entry("by ..", "../outside.git", false),
		Entry("through a symlink", "escape/outside.git", true),
	)
})
