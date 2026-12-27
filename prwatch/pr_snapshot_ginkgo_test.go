package prwatch

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

// stickyComment builds the PR comment gavel posts per matrix shard: a sticky id
// plus the artifact link FindGavelArtifacts scans for.
func stickyComment(id int64, stickyID string, artifactID int64) model.PRComment {
	return model.PRComment{
		IsIssueComment: true,
		Author:         "github-actions",
		ID:             id,
		Body: fmt.Sprintf("<!-- sticky-comment:%s -->\n[View full results](https://github.com/acme/widgets/actions/runs/123/artifacts/%d)",
			stickyID, artifactID),
	}
}

func prWith(comments ...model.PRComment) prFetcher {
	return func(github.Options, int) (*model.PRInfo, error) {
		return &model.PRInfo{Number: 12, Comments: comments}, nil
	}
}

var _ = Describe("PR snapshot download", func() {
	downloadPRSnapshot := HostedResults(nil).downloadPRSnapshot
	It("loads a hosted cell without an Actions artifact", func() {
		hosted := HostedResults(func(string, *model.PRInfo) ([]json.RawMessage, error) {
			return []json.RawMessage{json.RawMessage(`{"tests":[{"cell":"DB=pg","failed":true}]}`)}, nil
		})
		snap, err := hosted.downloadPRSnapshot(github.Options{}, 12, prWith(), nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(snap.Tests).To(HaveLen(1))
		Expect(snap.Tests[0].Cell).To(Equal("DB=pg"))
	})
	It("decodes standalone lint arrays without inventing test results", func() {
		payload := []byte(`[{"linter":"tsc","success":true,"violations":[{"file":"config.ts","line":7}]},{"linter":"ruff","skipped":true}]`)
		snap, err := DecodeArtifactSnapshot(payload)
		Expect(err).NotTo(HaveOccurred())
		Expect(snap.Tests).To(BeEmpty())
		Expect(snap.Status.LintRun).To(BeTrue())
		Expect(snap.Lint).To(HaveLen(2))
		Expect(snap.Lint[0].Linter).To(Equal("tsc"))
		Expect(snap.Lint[0].Violations).To(HaveLen(1))
		Expect(snap.Lint[1].Skipped).To(BeTrue())
		summary := ComputeGavelSummary(payload, github.GavelArtifact{StickyID: "gavel-lint"})
		Expect(summary.TestsTotal).To(BeZero())
		Expect(summary.LintLinters).To(Equal(1))
		Expect(summary.LintViolations).To(Equal(1))
		Expect(summary.Lint).To(Equal(snap.Lint[:1]))
	})

	DescribeTable("rejects ambiguous standalone lint arrays",
		func(payload string) {
			_, err := DecodeArtifactSnapshot([]byte(payload))
			Expect(err).To(HaveOccurred())
		},
		Entry("mixed test and lint records", `[{"linter":"tsc"},{"name":"test","passed":true}]`),
		Entry("empty linter", `[{"linter":""}]`),
		Entry("null linter", `[{"linter":null}]`),
	)

	It("merges every matrix shard's results into one snapshot", func() {
		fetch := prWith(
			stickyComment(10, "gavel-test", 1),
			stickyComment(20, "gavel-lint", 2),
		)
		download := func(_ github.Options, artifactID int64) ([]byte, error) {
			if artifactID == 1 {
				return []byte(`{"tests":[{"name":"Alpha","failed":true},{"name":"Beta","passed":true}]}`), nil
			}
			return []byte(`{"tests":[{"name":"Gamma","failed":true}],"lint":[{"linter":"tsc","violations":[{"file":"a.ts"}]}]}`), nil
		}

		snap, err := downloadPRSnapshot(github.Options{Repo: "acme/widgets"}, 12, fetch, download)

		Expect(err).NotTo(HaveOccurred())
		Expect(snap.Tests).To(HaveLen(3))
		Expect(snap.Lint).To(HaveLen(1))
		Expect(snap.Status.LintRun).To(BeTrue())
	})

	It("accepts the legacy bare-array artifact shape", func() {
		snap, err := downloadPRSnapshot(github.Options{}, 12,
			prWith(stickyComment(10, "gavel", 1)),
			func(github.Options, int64) ([]byte, error) {
				return []byte(`[{"name":"Alpha","failed":true}]`), nil
			})

		Expect(err).NotTo(HaveOccurred())
		Expect(snap.Tests).To(HaveLen(1))
		Expect(snap.Tests[0].Name).To(Equal("Alpha"))
	})

	DescribeTable("rebases matrix shard packages to the repository root before merging",
		func(gitRoot, shardWorkDir string) {
			payload, err := json.Marshal(testui.Snapshot{
				Git: &testui.SnapshotGit{Repo: "widgets", Root: gitRoot, SHA: "abc123"},
				Tests: []parsers.Test{{
					Name:        "./",
					PackagePath: "./.",
					WorkDir:     shardWorkDir,
					Failed:      true,
					Children: []parsers.Test{{
						Name:        "fails in the shard root",
						PackagePath: "./.",
						WorkDir:     shardWorkDir,
						File:        "external_entities_test.go",
						Framework:   parsers.Ginkgo,
						Failed:      true,
					}},
				}},
			})
			Expect(err).NotTo(HaveOccurred())

			snap, err := downloadPRSnapshot(github.Options{}, 12,
				prWith(stickyComment(10, "gavel-scrapers", 1)),
				func(github.Options, int64) ([]byte, error) { return payload, nil })

			Expect(err).NotTo(HaveOccurred())
			Expect(snap.Git).To(Equal(&testui.SnapshotGit{Repo: "widgets", Root: gitRoot, SHA: "abc123"}))
			Expect(snap.Tests).To(HaveLen(1))
			Expect(snap.Tests[0].PackagePath).To(Equal("./scrapers"))
			Expect(snap.Tests[0].WorkDir).To(Equal(gitRoot))
			Expect(snap.Tests[0].Children).To(HaveLen(1))
			Expect(snap.Tests[0].Children[0].PackagePath).To(Equal("./scrapers"))
			Expect(snap.Tests[0].Children[0].WorkDir).To(Equal(gitRoot))
			Expect(snap.Tests[0].Children[0].File).To(Equal("scrapers/external_entities_test.go"))
		},
		Entry("unix paths", "/home/runner/work/widgets/widgets", "/home/runner/work/widgets/widgets/scrapers"),
		Entry("windows paths", `D:\a\widgets\widgets`, `D:\a\widgets\widgets\scrapers`),
	)

	It("rejects artifact test paths outside the repository", func() {
		payload, err := json.Marshal(testui.Snapshot{
			Git: &testui.SnapshotGit{Repo: "widgets", Root: "/repo/widgets"},
			Tests: []parsers.Test{{
				Name:        "outside",
				PackagePath: "./.",
				WorkDir:     "/repo/other",
				Failed:      true,
			}},
		})
		Expect(err).NotTo(HaveOccurred())

		_, err = downloadPRSnapshot(github.Options{}, 12,
			prWith(stickyComment(10, "gavel", 1)),
			func(github.Options, int64) ([]byte, error) { return payload, nil })

		Expect(err).To(MatchError(ContainSubstring("outside git root")))
	})

	DescribeTable("keeps a test file outside the repository resolvable from the git root",
		func(file, want string) {
			const gitRoot = "/home/runner/work/widgets/widgets"
			payload, err := json.Marshal(testui.Snapshot{
				Git: &testui.SnapshotGit{Repo: "widgets", Root: gitRoot},
				Tests: []parsers.Test{{
					Name:        "testing_t_proxy.go",
					PackagePath: "./.",
					WorkDir:     gitRoot + "/query/www",
					File:        file,
					Failed:      true,
				}},
			})
			Expect(err).NotTo(HaveOccurred())

			snap, err := downloadPRSnapshot(github.Options{}, 12,
				prWith(stickyComment(10, "gavel", 1)),
				func(github.Options, int64) ([]byte, error) { return payload, nil })

			Expect(err).NotTo(HaveOccurred())
			Expect(snap.Tests[0].WorkDir).To(Equal(gitRoot))
			Expect(snap.Tests[0].PackagePath).To(Equal("./query/www"))
			Expect(snap.Tests[0].File).To(Equal(want))
		},
		Entry("relative path into the module cache",
			"../../../../../go/pkg/mod/github.com/onsi/ginkgo/v2@v2.33.1/internal/testingtproxy/testing_t_proxy.go",
			"../../../go/pkg/mod/github.com/onsi/ginkgo/v2@v2.33.1/internal/testingtproxy/testing_t_proxy.go"),
		Entry("absolute path into the module cache",
			"/home/runner/go/pkg/mod/github.com/onsi/ginkgo/v2@v2.33.1/internal/testingtproxy/testing_t_proxy.go",
			"/home/runner/go/pkg/mod/github.com/onsi/ginkgo/v2@v2.33.1/internal/testingtproxy/testing_t_proxy.go"),
	)

	It("downloads every shard concurrently and merges them in artifact order", func() {
		const shards = 3
		started := make(chan struct{}, shards)
		release := make(chan struct{})
		download := func(_ github.Options, artifactID int64) ([]byte, error) {
			started <- struct{}{}
			<-release
			return []byte(fmt.Sprintf(`{"tests":[{"name":"shard-%d","passed":true}]}`, artifactID)), nil
		}
		concurrent := make(chan bool, 1)
		go func() {
			defer close(release)
			for range shards {
				select {
				case <-started:
				case <-time.After(5 * time.Second):
					concurrent <- false
					return
				}
			}
			concurrent <- true
		}()

		snap, err := downloadPRSnapshot(github.Options{}, 12,
			prWith(stickyComment(10, "gavel-a", 1), stickyComment(20, "gavel-b", 2), stickyComment(30, "gavel-c", 3)),
			download)

		Expect(err).NotTo(HaveOccurred())
		Expect(<-concurrent).To(BeTrue(), "every download starts before any finishes")
		names := []string{}
		for _, test := range snap.Tests {
			names = append(names, test.Name)
		}
		Expect(names).To(Equal([]string{"shard-1", "shard-2", "shard-3"}))
	})

	It("merges sticky shards from different commits without claiming one SHA", func() {
		download := func(_ github.Options, artifactID int64) ([]byte, error) {
			payload, err := json.Marshal(testui.Snapshot{
				Git: &testui.SnapshotGit{
					Repo: "widgets",
					Root: fmt.Sprintf("/runner/%d/widgets", artifactID),
					SHA:  fmt.Sprintf("sha-%d", artifactID),
				},
				Tests: []parsers.Test{{
					Name:        fmt.Sprintf("shard-%d", artifactID),
					PackagePath: "./.",
					WorkDir:     fmt.Sprintf("/runner/%d/widgets", artifactID),
					Passed:      true,
				}},
			})
			return payload, err
		}

		snap, err := downloadPRSnapshot(github.Options{}, 12,
			prWith(stickyComment(10, "gavel-core", 1), stickyComment(20, "gavel-scrapers", 2)),
			download)

		Expect(err).NotTo(HaveOccurred())
		Expect(snap.Tests).To(HaveLen(2))
		Expect(snap.Git).NotTo(BeNil())
		Expect(snap.Git.Repo).To(Equal("widgets"))
		Expect(snap.Git.SHA).To(BeEmpty())
	})

	It("fails loudly when the PR published no gavel artifacts", func() {
		_, err := downloadPRSnapshot(github.Options{}, 12,
			prWith(model.PRComment{ID: 10, Body: "looks good to me"}),
			func(github.Options, int64) ([]byte, error) { return nil, errors.New("never called") })

		Expect(err).To(MatchError(ContainSubstring("PR #12 has no gavel result artifacts")))
	})

	It("fails loudly when an artifact cannot be downloaded", func() {
		_, err := downloadPRSnapshot(github.Options{}, 12,
			prWith(stickyComment(10, "gavel", 7)),
			func(github.Options, int64) ([]byte, error) { return nil, errors.New("403 forbidden") })

		Expect(err).To(MatchError(ContainSubstring("download artifact 7 (gavel)")))
		Expect(err).To(MatchError(ContainSubstring("403 forbidden")))
	})

	It("reports when every artifact is missing its results payload", func() {
		_, err := downloadPRSnapshot(github.Options{}, 12,
			prWith(stickyComment(10, "gavel", 1)),
			func(github.Options, int64) ([]byte, error) { return nil, github.ErrArtifactResultsNotFound })

		Expect(err).To(MatchError(ContainSubstring("none of the 1 gavel artifacts contained a results payload")))
	})
})
