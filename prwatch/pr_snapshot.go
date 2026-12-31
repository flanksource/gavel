package prwatch

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"
	"sync"

	"github.com/flanksource/gavel/github"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/report"
	"github.com/flanksource/gavel/testrunner/parsers"
	testui "github.com/flanksource/gavel/testrunner/ui"
)

// DecodeArtifactSnapshot parses a gavel results artifact into a snapshot.
// Gavel uploads a testui.Snapshot, but the composite action's stub and older
// runs upload a report.ResultFile — which additionally accepts a bare JSON
// array of tests. Both are normalized here so every consumer of an artifact
// (the PR dashboard, `--pr` narrowing) reads the same shape.
func DecodeArtifactSnapshot(jsonBytes []byte) (testui.Snapshot, error) {
	var snap testui.Snapshot
	if err := json.Unmarshal(jsonBytes, &snap); err == nil {
		return snap, nil
	}
	var data report.ResultFile
	if err := json.Unmarshal(jsonBytes, &data); err != nil {
		return testui.Snapshot{}, fmt.Errorf("parse gavel results: %w", err)
	}
	return testui.Snapshot{
		Tests:   data.Tests,
		Lint:    data.Lint,
		Bench:   data.Bench,
		Error:   data.Error,
		LogTail: data.LogTail,
		Status:  testui.SnapshotStatus{LintRun: len(data.Lint) > 0},
	}, nil
}

type prFetcher func(github.Options, int) (*model.PRInfo, error)
type HostedResults func(string, *model.PRInfo) ([]json.RawMessage, error)

// DownloadPRSnapshot merges every gavel artifact published on a PR into a
// single snapshot, so `gavel test --pr` / `gavel lint --pr` can narrow to the
// PR's failures the same way `--failed` narrows to a local run's. Matrix shards
// upload one artifact each; their trees are concatenated because a failure in
// any shard is a failure to re-run.
func DownloadPRSnapshot(opts github.Options, prNumber int, hosted HostedResults) (*testui.Snapshot, error) {
	return hosted.downloadPRSnapshot(opts, prNumber, github.FetchPR, github.DownloadArtifact)
}

func (hosted HostedResults) downloadPRSnapshot(opts github.Options, prNumber int, fetchPR prFetcher, download artifactDownloader) (*testui.Snapshot, error) {
	pr, err := fetchPR(opts, prNumber)
	if err != nil {
		return nil, fmt.Errorf("fetch PR #%d: %w", prNumber, err)
	}

	runs, err := fetchRuns(WatchOptions{Options: opts, WholePR: true}, pr)
	if err != nil {
		return nil, err
	}
	artifacts, err := ResolveArtifacts(opts, pr, runs)
	if err != nil {
		return nil, err
	}
	var snapshots []json.RawMessage
	if hosted != nil {
		snapshots, err = hosted(opts.Repo, pr)
		if err != nil {
			return nil, err
		}
	}
	if len(artifacts) == 0 && len(snapshots) == 0 {
		return nil, fmt.Errorf("PR #%d has no gavel result artifacts for the current head", pr.Number)
	}
	merged := &testui.Snapshot{}
	if len(artifacts) > 0 {
		merged, err = mergeArtifactSnapshots(opts, artifacts, download)
		if err != nil {
			return nil, fmt.Errorf("PR #%d: %w", pr.Number, err)
		}
	}
	for _, raw := range snapshots {
		snapshot, err := DecodeArtifactSnapshot(raw)
		if err != nil {
			return nil, err
		}
		if snapshot.Error != "" {
			return nil, fmt.Errorf("hosted result: %s", snapshot.Error)
		}
		if err := appendPRSnapshot(merged, snapshot); err != nil {
			return nil, err
		}
	}
	return merged, nil
}

// MergeArtifactSnapshots downloads each artifact and concatenates their tests
// and lint into one snapshot — the unified view across a PR's matrix shards.
// An artifact without a results payload is skipped; none having one fails.
func MergeArtifactSnapshots(opts github.Options, artifacts []github.GavelArtifact) (*testui.Snapshot, error) {
	return mergeArtifactSnapshots(opts, artifacts, github.DownloadArtifact)
}

type artifactDownload struct {
	body []byte
	err  error
}

// downloadArtifacts fetches every artifact concurrently, returning each one's
// result at its index so callers merge in artifact order.
func downloadArtifacts(opts github.Options, artifacts []github.GavelArtifact, download artifactDownloader) []artifactDownload {
	const maxConcurrent = 4
	out := make([]artifactDownload, len(artifacts))
	semaphore := make(chan struct{}, maxConcurrent)
	var group sync.WaitGroup
	for i, artifact := range artifacts {
		group.Add(1)
		semaphore <- struct{}{}
		go func() {
			defer group.Done()
			defer func() { <-semaphore }()
			body, err := download(opts, artifact.ArtifactID)
			out[i] = artifactDownload{body: body, err: err}
		}()
	}
	group.Wait()
	return out
}

func mergeArtifactSnapshots(opts github.Options, artifacts []github.GavelArtifact, download artifactDownloader) (*testui.Snapshot, error) {
	merged := &testui.Snapshot{}
	found := 0
	downloads := downloadArtifacts(opts, artifacts, download)
	for i, artifact := range artifacts {
		jsonBytes, err := downloads[i].body, downloads[i].err
		if errors.Is(err, github.ErrArtifactResultsNotFound) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("download artifact %d (%s): %w", artifact.ArtifactID, artifact.StickyID, err)
		}
		snap, err := DecodeArtifactSnapshot(jsonBytes)
		if err != nil {
			return nil, fmt.Errorf("artifact %d (%s): %w", artifact.ArtifactID, artifact.StickyID, err)
		}
		if err := appendPRSnapshot(merged, snap); err != nil {
			return nil, fmt.Errorf("artifact %d (%s): %w", artifact.ArtifactID, artifact.StickyID, err)
		}
		found++
	}
	if found == 0 {
		return nil, fmt.Errorf("none of the %d gavel artifacts contained a results payload", len(artifacts))
	}
	return merged, nil
}

func appendPRSnapshot(merged *testui.Snapshot, snap testui.Snapshot) error {
	if err := normalizeArtifactSnapshot(&snap); err != nil {
		return err
	}
	if err := mergeSnapshotGit(merged, snap.Git); err != nil {
		return err
	}
	merged.Tests = append(merged.Tests, snap.Tests...)
	merged.Lint = append(merged.Lint, snap.Lint...)
	merged.Status.LintRun = merged.Status.LintRun || len(snap.Lint) > 0
	return nil
}

func normalizeArtifactSnapshot(snapshot *testui.Snapshot) error {
	if snapshot.Git == nil || strings.TrimSpace(snapshot.Git.Root) == "" {
		return nil
	}
	return normalizeArtifactTests(snapshot.Tests, snapshot.Git.Root)
}

func normalizeArtifactTests(tests []parsers.Test, gitRoot string) error {
	for i := range tests {
		test := &tests[i]
		workDir := test.WorkDir
		if workDir != "" {
			if test.PackagePath != "" {
				packagePath, err := artifactRelativePath(gitRoot, workDir, test.PackagePath, false)
				if err != nil {
					return fmt.Errorf("normalize package for test %q: %w", test.Name, err)
				}
				test.PackagePath = "./" + packagePath
			}
			if test.File != "" {
				file, err := artifactRelativePath(gitRoot, workDir, test.File, true)
				if err != nil {
					return fmt.Errorf("normalize file for test %q: %w", test.Name, err)
				}
				test.File = file
			}
			test.WorkDir = gitRoot
		}
		if err := normalizeArtifactTests(test.Children, gitRoot); err != nil {
			return err
		}
	}
	return nil
}

// artifactRelativePath rewrites value, relative to workDir, as a path relative
// to gitRoot. A package lies in the repository, but a test's file can lie
// outside it — a frame in the Go module cache. With outsideRoot such a path
// stays absolute, or relative with a leading ../, resolving to the same file
// from gitRoot.
func artifactRelativePath(gitRoot, workDir, value string, outsideRoot bool) (string, error) {
	root := portableArtifactPath(gitRoot)
	if !portableArtifactPathIsAbs(root) {
		return "", fmt.Errorf("git root %q is not absolute", gitRoot)
	}
	workDir = portableArtifactPath(workDir)
	workDirRel, err := portableArtifactPathRel(root, workDir)
	if err != nil {
		return "", err
	}

	value = portableArtifactPath(value)
	if portableArtifactPathIsAbs(value) {
		if outsideRoot && !portableArtifactPathWithin(root, value) {
			return value, nil
		}
		return portableArtifactPathRel(root, value)
	}
	relative := path.Clean(path.Join(workDirRel, value))
	if !outsideRoot && (relative == ".." || strings.HasPrefix(relative, "../")) {
		return "", fmt.Errorf("path %q escapes git root %q", value, gitRoot)
	}
	return relative, nil
}

func portableArtifactPath(value string) string {
	return path.Clean(strings.ReplaceAll(strings.TrimSpace(value), `\`, "/"))
}

func portableArtifactPathIsAbs(value string) bool {
	return strings.HasPrefix(value, "/") || (len(value) >= 3 && value[1] == ':' && value[2] == '/')
}

func portableArtifactPathWithin(root, value string) bool {
	return value == root || strings.HasPrefix(value, strings.TrimSuffix(root, "/")+"/")
}

func portableArtifactPathRel(root, value string) (string, error) {
	if value == root {
		return ".", nil
	}
	if portableArtifactPathWithin(root, value) {
		return strings.TrimPrefix(value, strings.TrimSuffix(root, "/")+"/"), nil
	}
	return "", fmt.Errorf("path %q is outside git root %q", value, root)
}

func mergeSnapshotGit(merged *testui.Snapshot, git *testui.SnapshotGit) error {
	if git == nil {
		return nil
	}
	if merged.Git == nil {
		gitCopy := *git
		merged.Git = &gitCopy
		return nil
	}
	if merged.Git.Repo != "" && git.Repo != "" && merged.Git.Repo != git.Repo {
		return fmt.Errorf("artifacts reference different repositories: %q and %q", merged.Git.Repo, git.Repo)
	}
	if merged.Git.SHA != "" && git.SHA != "" && merged.Git.SHA != git.SHA {
		merged.Git.SHA = ""
	}
	return nil
}
