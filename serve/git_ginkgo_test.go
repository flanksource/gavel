package serve

import (
	"path/filepath"
	"sync"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("ensureBareRepo", func() {
	It("initializes one bare repository once when concurrent first pushes race for it", func() {
		const pushes = 8
		path := filepath.Join(GinkgoT().TempDir(), "acme.git")
		errs := make([]error, pushes)
		var wg sync.WaitGroup
		for i := range pushes {
			wg.Add(1)
			go func() {
				defer wg.Done()
				errs[i] = ensureBareRepo(path)
			}()
		}
		wg.Wait()
		Expect(errs).To(HaveEach(BeNil()))
		Expect(filepath.Join(path, "HEAD")).To(BeARegularFile())
	})
})
