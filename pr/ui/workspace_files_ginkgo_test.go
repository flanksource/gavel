package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func openDescriptors() int {
	entries, err := os.ReadDir("/dev/fd")
	Expect(err).NotTo(HaveOccurred())
	return len(entries)
}

var _ = Describe("workspace configuration watch", func() {
	It("holds no descriptor per entry of a watched workspace root", func() {
		const rootEntries = 200
		useProjectsFile(filepath.Join(GinkgoT().TempDir(), "projects.json"))
		root := GinkgoT().TempDir()
		for i := range rootEntries {
			Expect(os.WriteFile(filepath.Join(root, fmt.Sprintf("file-%d", i)), nil, 0o600)).To(Succeed())
		}
		ctx, cancel := context.WithCancel(context.Background())
		server := &Server{workspaceData: &workspaceData{ready: make(chan struct{}), configChanges: map[string]string{}}}
		Expect(server.startWorkspaceFiles(ctx)).To(Succeed())
		DeferCleanup(func() { cancel(); server.workspaceData.workers.Wait() })

		before := openDescriptors()
		entry := workspaceEntry{}
		entry.Options.RootPath = root
		Expect(server.workspaceData.watchWorkspaceRoots(map[string]workspaceEntry{root: entry})).To(Succeed())

		Expect(openDescriptors() - before).To(BeNumerically("<", 4))
	})
})
