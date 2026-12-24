package fixtures_test

import (
	"context"
	"os"
	"path/filepath"

	"github.com/flanksource/clicky/task"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/remote/runnerapi"
)

type folderBox struct{ copyRunner }

func (box folderBox) Folder(context.Context, string) (runnerapi.Runner, error) {
	return box.copyRunner, nil
}

var _ = Describe("folder sync", func() {
	It("runs in the selected folder with private inputs and downloads to that folder", func() {
		local, box := GinkgoT().TempDir(), GinkgoT().TempDir()
		file := filepath.Join(local, "test.fixture.yaml")
		Expect(os.Mkdir(filepath.Join(local, "inputs"), 0700)).To(Succeed())
		Expect(os.Mkdir(filepath.Join(local, "private"), 0700)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(local, "private", "key"), []byte("example"), 0600)).To(Succeed())
		Expect(os.WriteFile(file, []byte(`kind: Fixture
steps:
  - id: check
    kind: exec
    runsOn: box
    sync: {mode: folder, folder: inputs, private: private, down: [out]}
    script: |
      set -e
      mkdir out
      cat "$GAVEL_SYNC_PRIVATE/key" > out/result
`), 0600)).To(Succeed())
		tree, err := fixtures.ParseFixtureFile(file, fixtures.ParseOptions{})
		Expect(err).NotTo(HaveOccurred())
		results, _, err := fixtures.RunNodes(context.Background(), []*fixtures.FixtureNode{tree}, fixtures.RunOptions{WorkDir: local, Runners: oneRunner{folderBox{copyRunner{root: box}}}})
		Expect(err).NotTo(HaveOccurred())
		Expect(results).To(HaveLen(1))
		Expect(results[0].Status).To(Equal(task.StatusPASS), results[0].Error)
		Expect(os.ReadFile(filepath.Join(local, "inputs/out/result"))).To(Equal([]byte("example")))
		Expect(filepath.Join(box, "private")).NotTo(BeADirectory())
		Expect(os.ReadDir(filepath.Join(box, ".gavel", "creds"))).To(BeEmpty())
	})
})
