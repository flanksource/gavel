package prepare

import (
	"context"
	"io"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Preparation progress", func() {
	It("announces every distinct module step before starting work and reuses completed steps", func(ctx SpecContext) {
		root := GinkgoT().TempDir()
		writeTree(root, map[string]string{"go.mod": goMod, "child/go.mod": goMod})
		app := Target{Root: root, WorkDir: root, Category: "test", Name: "go test"}
		suite, child := app, app
		suite.Name = "ginkgo"
		child.WorkDir = filepath.Join(root, "child")
		session := NewSession(nil)
		var events []string
		session.ReportPlan = func(ctx context.Context, steps []Step, execute Execute) error {
			for _, s := range steps {
				events = append(events, "pending "+s.Project)
			}
			return execute(ctx, func(step Step, run func(io.Writer) error) error {
				events = append(events, "run "+step.Name)
				return run(GinkgoWriter)
			})
		}
		envs, err := session.EnsureAll(ctx, []Target{app, suite, child})
		Expect(err).NotTo(HaveOccurred())
		Expect(envs).To(HaveLen(3))
		_, err = session.Ensure(ctx, suite)
		Expect(err).NotTo(HaveOccurred())
		Expect(events).To(Equal([]string{"pending .", "pending child", "run toolchains .", "run toolchains child"}))
	})
})
