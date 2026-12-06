package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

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

	DescribeTable("recovers from a configuration stat error with unchanged stamps",
		func(catalogFailure string) {
			home := GinkgoT().TempDir()
			GinkgoT().Setenv("HOME", home)
			useProjectsFile(filepath.Join(home, "projects.json"))
			server := &Server{workspaceData: &workspaceData{ready: make(chan struct{}), listenerError: "listener error"}}
			ctx, cancel := context.WithCancel(context.Background())
			Expect(server.startWorkspaceFiles(ctx)).To(Succeed())
			DeferCleanup(func() { cancel(); server.workspaceData.workers.Wait() })
			config := filepath.Join(home, ".gavel.yaml")
			Expect(os.Symlink(config, config)).To(Succeed())
			close(server.workspaceData.ready)
			snapshotError := func() string { return server.workspaceData.snapshotCopy().Error }
			Eventually(snapshotError, 4*time.Second).Should(ContainSubstring("stat workspace configuration"))
			_, err := server.catalogProjects()
			Expect(err).To(MatchError(ContainSubstring("stat workspace configuration")))
			_, err = server.workspaceReadProvider(ctx, home)
			Expect(err).To(MatchError(ContainSubstring("stat workspace configuration")))

			Expect(os.Remove(config)).To(Succeed())
			if catalogFailure != "" {
				server.workspaceData.fail(errors.New(catalogFailure))
				Consistently(snapshotError, 2*workspaceConfigPollInterval).Should(Equal(catalogFailure))
				_, err = server.catalogProjects()
				Expect(err).To(MatchError(ContainSubstring(catalogFailure)))
				return
			}
			Eventually(snapshotError, 4*time.Second).Should(Equal("listener error"))
			_, err = server.catalogProjects()
			Expect(err).NotTo(HaveOccurred())
			_, err = server.workspaceReadProvider(ctx, home)
			Expect(err).To(MatchError(ContainSubstring("is not configured")))
		},
		Entry("and leaves the listener error visible", ""),
		Entry("and preserves a catalog error", "catalog error"),
	)
})
