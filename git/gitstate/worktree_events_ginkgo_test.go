package gitstate

import (
	"os"
	"path/filepath"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("worktree root movement", func() {
	It("reports each observed transition while the old stream is retained", func() {
		parent := GinkgoT().TempDir()
		tracker := &Tracker{}
		for _, name := range []string{"first", "second"} {
			path := filepath.Join(parent, name)
			Expect(os.Mkdir(path, 0o755)).To(Succeed())
			info, err := os.Stat(path)
			Expect(err).NotTo(HaveOccurred())
			tracker.watched = append(tracker.watched, watchedRoot{worktree: path, resolved: path, info: info})
		}
		first, second := tracker.watched[0].resolved, tracker.watched[1].resolved
		firstMoved := fileEvent{path: first, rootChanged: true}
		secondMoved := fileEvent{path: second, rootChanged: true}
		away := filepath.Join(parent, "away")

		Expect(tracker.movedRoots()).To(BeEmpty())
		Expect(os.Rename(first, away)).To(Succeed())
		Expect(tracker.movedRoots()).To(Equal([]fileEvent{firstMoved}))
		Expect(os.Rename(second, filepath.Join(parent, "second-away"))).To(Succeed())
		Expect(tracker.movedRoots()).To(Equal([]fileEvent{secondMoved}))
		Expect(tracker.movedRoots()).To(BeEmpty())

		Expect(os.Rename(away, first)).To(Succeed())
		Expect(tracker.movedRoots()).To(Equal([]fileEvent{firstMoved}))
		Expect(os.Rename(first, away)).To(Succeed())
		Expect(os.Mkdir(first, 0o755)).To(Succeed())
		Expect(tracker.movedRoots()).To(Equal([]fileEvent{firstMoved}))
		Expect(tracker.movedRoots()).To(BeEmpty())
	})
})
