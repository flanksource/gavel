//go:build unix

package fixturerun

import (
	"context"
	"os"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Supervise", func() {
	self := func(r Record) bool { return r.PID == os.Getpid() }

	It("records the UI port, stops the fixture gracefully, records its exit and removes the private dir", func() {
		dir, private := GinkgoT().TempDir(), filepath.Join(GinkgoT().TempDir(), "private")
		Expect(os.MkdirAll(private, 0o700)).To(Succeed())
		Expect(os.WriteFile(filepath.Join(private, "secret.json"), []byte("{}"), 0o600)).To(Succeed())
		ctx, stop := context.WithCancel(context.Background())
		DeferCleanup(stop)
		done := make(chan error, 1)
		go func() {
			done <- Supervise(ctx, SuperviseOptions{Dir: dir, ID: "r1", Private: private, Argv: []string{"sh", "-c",
				`trap 'echo stopping; exit 3' TERM; echo "Test UI at http://localhost:4321"; while :; do sleep 0.1; done`}})
		}()

		Eventually(func() (Record, error) { return ReadRecord(dir, "r1", self) }, 10*time.Second, 50*time.Millisecond).
			Should(And(HaveField("Port", 4321), HaveField("State", StateRunning), HaveField("PID", os.Getpid())))

		stop()
		Eventually(done, 10*time.Second).Should(Receive(BeNil()))
		record, err := ReadRecord(dir, "r1", self)
		Expect(err).NotTo(HaveOccurred())
		Expect(record.State).To(Equal(StateExited))
		Expect(record.ExitCode).To(HaveValue(Equal(3)))
		Expect(private).NotTo(BeADirectory())
		log, err := os.ReadFile(record.Log)
		Expect(err).NotTo(HaveOccurred())
		Expect(string(log)).To(And(ContainSubstring("Test UI at http://localhost:4321"), ContainSubstring("stopping")))
	})

	It("records why a fixture that exits before announcing its UI never served one", func() {
		dir := GinkgoT().TempDir()
		Expect(Supervise(context.Background(), SuperviseOptions{Dir: dir, ID: "r2", Argv: []string{"sh", "-c", "echo boom >&2; exit 2"}})).To(Succeed())
		record, err := ReadRecord(dir, "r2", self)
		Expect(err).NotTo(HaveOccurred())
		Expect(record).To(And(HaveField("State", StateExited), HaveField("Port", 0)))
		Expect(record.ExitCode).To(HaveValue(Equal(2)))
		Expect(LogTail(record.Log, 5)).To(ContainSubstring("boom"))
	})
})
