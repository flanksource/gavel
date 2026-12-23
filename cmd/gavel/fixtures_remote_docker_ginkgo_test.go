package main

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/flanksource/gavel/remote/fixturerun"
	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/verify"
)

// The docker specs run only when selected (--label-filter docker); once
// selected, a missing docker daemon fails them.
var _ = Describe("detached fixture run on a docker runner", Label("docker"), func() {
	It("keeps running after the host side is gone and is re-attached to see it finish", func(ctx SpecContext) {
		if filter := GinkgoLabelFilter(); filter == "" || !Label("docker").MatchesLabelFilter(filter) {
			Skip("docker runners run with --label-filter docker")
		}
		host, linux := buildGavel(""), buildGavel(dockerArch())
		repo := slowFixtureRepo()
		name := "gdetach-" + strings.ToLower(filepath.Base(GinkgoT().TempDir()))
		DeferCleanup(func() { _ = exec.Command("docker", "rm", "-f", runner.ResourceName(name)).Run() })
		cfg := verify.RemoteConfig{Runners: map[string]verify.RemoteRunner{name: {Docker: &verify.DockerRunner{Image: "golang:1.24"}}}}
		open := func(ctx context.Context) detachedRuns {
			resolver := runner.NewResolver(cfg, runner.Options{WorkDir: repo, Executable: host, Binary: provision.BinaryOptions{Binary: linux}})
			runs, err := resolveDetachedRuns(ctx, detachedRunner{Resolver: resolver, Name: name, Kind: verify.RunnerDocker})
			Expect(err).NotTo(HaveOccurred())
			return runs
		}

		hostCtx, killHost := context.WithCancel(ctx)
		started, err := open(hostCtx).start(hostCtx, detachedStart{Fixture: filepath.Join(repo, "slow.fixture.yaml"), Cwd: repo})
		Expect(err).NotTo(HaveOccurred())
		Expect(started.State).To(Equal(fixturerun.StateRunning))
		killHost()

		runs := open(ctx)
		records, err := runs.list(ctx)
		Expect(err).NotTo(HaveOccurred())
		attached, err := fixturerun.Select(records, "")
		Expect(err).NotTo(HaveOccurred())
		Expect(attached.ID).To(Equal(started.ID))
		forward, err := runner.ForwardUI(ctx, runs.remote, attached.Port)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(forward.Close)
		Eventually(func() (bool, error) { return fixtureUIFinished(forward.URL()) }, 3*time.Minute, time.Second).Should(BeTrue())

		var stopped fixturerun.Record
		Expect(runs.exec(ctx, runnerCommand{Argv: []string{runs.remote.GavelPath(), fixturerun.Command, "stop", "--dir", runs.recordsDir(), started.ID}}, &stopped)).To(Succeed())
		Expect(stopped.State).To(Equal(fixturerun.StateExited))
	}, SpecTimeout(15*time.Minute))
})

// fixtureUIFinished reports whether the UI at base shows a run that is no
// longer running and has tests.
func fixtureUIFinished(base string) (bool, error) {
	resp, err := http.Get(base + "/api/tests")
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	var snapshot struct {
		Status struct {
			Running bool `json:"running"`
		} `json:"status"`
		Tests []json.RawMessage `json:"tests"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&snapshot); err != nil {
		return false, err
	}
	return !snapshot.Status.Running && len(snapshot.Tests) > 0, nil
}

// slowFixtureRepo is a committed git repository, ignoring .gavel/, holding a
// fixture that runs for a few seconds.
func slowFixtureRepo() string {
	repo := GinkgoT().TempDir()
	files := map[string]string{
		".gitignore":        "/.gavel/\n",
		"slow.fixture.yaml": "kind: Fixture\nsteps:\n  - id: slow\n    exec: sh\n    args: [-c, 'sleep 10; echo finished']\n    cel: exitCode == 0\n",
	}
	for file, content := range files {
		Expect(os.WriteFile(filepath.Join(repo, file), []byte(content), 0o644)).To(Succeed())
	}
	for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.email=t@example.com", "-c", "user.name=t", "-c", "commit.gpgsign=false", "commit", "-qm", "init"}} {
		out, err := exec.Command("git", append([]string{"-C", repo}, args...)...).CombinedOutput()
		Expect(err).NotTo(HaveOccurred(), "git %v: %s", args, out)
	}
	return repo
}
