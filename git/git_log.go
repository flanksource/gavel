package git

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/flanksource/clicky"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/models"
)

// commitLogPrettyFormat is the shared `git log --pretty` format that
// ParseGitLogOutput expects: RS-delimited records of US-delimited fields
// (hash, author, committer, subject, body) plus unfolded trailer key/value
// lists. Trailer extraction here is what populates Commit.Trailers, including
// custom trailers like Gavel-Issue-Id.
const commitLogPrettyFormat = "--pretty=format:%x1e%H%x1f%an%x1f%ae%x1f%aI%x1f%cn%x1f%ce%x1f%cI%x1f%s%x1f%b%x1f%(trailers:unfold,separator=%x1d,keyonly)%x1f%(trailers:unfold,separator=%x1d,valueonly)%x00"

// CommitRangeOptions selects the commits CommitsInRange reads.
type CommitRangeOptions struct {
	// Spec is a revision or range, e.g. "origin/main..HEAD" or "HEAD".
	Spec string
	// Max caps the commits read, newest first; 0 reads them all.
	Max int
}

// CommitsInRange returns the commits of opts.Spec for the repository at path,
// newest-first, with trailers parsed into Commit.Trailers. Patches are not
// included — callers that only need metadata (subject/body/trailers) avoid
// reading large diffs.
func CommitsInRange(path string, opts CommitRangeOptions) (models.Commits, error) {
	if strings.TrimSpace(opts.Spec) == "" || strings.HasPrefix(opts.Spec, "-") {
		return nil, fmt.Errorf("git log: invalid revision %q", opts.Spec)
	}
	if opts.Max < 0 {
		return nil, fmt.Errorf("git log %s: max %d must not be negative", opts.Spec, opts.Max)
	}
	args := []string{"log", "--date=iso-strict", commitLogPrettyFormat}
	if opts.Max > 0 {
		args = append(args, fmt.Sprintf("--max-count=%d", opts.Max))
	}
	cmd := exec.Command("git", append(args, "--end-of-options", opts.Spec, "--")...)
	cmd.Dir = path
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("git log %s: %w\nOutput: %s", opts.Spec, err, string(output))
	}
	return ParseGitLogOutput(output)
}

func GetCommitHistory(filter HistoryOptions) (models.Commits, error) {
	if filter.Path == "" {
		wd, _ := os.Getwd()
		filter.Path = wd
		logger.Debugf("GetCommitHistory: path not set, using current directory: %s", filter.Path)
	}

	// Parse Args into typed fields (CommitShas, CommitRanges, FilePaths)
	if err := filter.ParseArgs(); err != nil {
		return nil, err
	}

	clicky.Infof("git log %s", filter.Pretty().ANSI())

	// Detect repository name once for all commits
	repoName := getRepositoryName(filter.Path)
	start := time.Now()

	var allCommits []models.Commit

	// Mode 1: Specific commits provided
	if len(filter.CommitShas) > 0 {
		for _, sha := range filter.CommitShas {
			commit, err := getCommitBySHA(filter.Path, sha, filter.FilePaths)
			if err != nil {
				return nil, fmt.Errorf("invalid commit %s: %w", sha, err)
			}
			allCommits = append(allCommits, commit)
		}
	}

	// Mode 2: Commit ranges provided
	for _, rng := range filter.CommitRanges {
		rangeCommits, err := getCommitsByRange(filter.Path, rng, filter.FilePaths)
		if err != nil {
			return nil, fmt.Errorf("invalid range %s: %w", rng, err)
		}
		allCommits = append(allCommits, rangeCommits...)
	}

	// Mode 3: Use git log with filters (existing behavior)
	if len(filter.CommitShas) == 0 && len(filter.CommitRanges) == 0 {
		hasFilters := !filter.Since.IsZero() || !filter.Until.IsZero() || len(filter.Author) > 0 || filter.Message != ""

		args := []string{
			"log",
			"--date=iso-strict",
			commitLogPrettyFormat,
		}

		if hasFilters {
			args = append(args, "--all")
		} else if hasRef(filter.Path, "origin/main") {
			args = append(args, "origin/main..HEAD")
		} else {
			args = append(args, "--all")
		}

		// Apply date filters
		if !filter.Since.IsZero() {
			args = append(args, fmt.Sprintf("--since=%s", filter.Since.Format(time.RFC3339)))
		}
		if !filter.Until.IsZero() {
			args = append(args, fmt.Sprintf("--until=%s", filter.Until.Format(time.RFC3339)))
		}

		// Only include patch data when ShowPatch is true
		if filter.ShowPatch {
			args = append(args, "-p")
		}

		// Add path filters if provided
		if len(filter.FilePaths) > 0 {
			args = append(args, "--")
			args = append(args, filter.FilePaths...)
		}

		logger.Tracef("git %s", strings.Join(args, " "))

		// Execute git command
		cmd := exec.Command("git", args...)
		cmd.Dir = filter.Path
		output, err := cmd.CombinedOutput()
		if err != nil {
			clicky.Errorf("git command failed: %v\nOutput: %s", err, string(output))
			return nil, fmt.Errorf("failed to execute git log: %w\nOutput: %s", err, string(output))
		}

		// Parse git output
		commits, err := ParseGitLogOutput(output)
		if err != nil {
			logger.Errorf("GetCommitHistory: failed to parse git output: %v", err)
			return nil, fmt.Errorf("failed to parse git log output: %w", err)
		}
		allCommits = append(allCommits, commits...)
	}

	if logger.V(3).Enabled() {
		logger.Tracef("%s", clicky.MustFormat(allCommits, clicky.FormatOptions{Pretty: true}))
	}

	// Apply additional filters that aren't handled by git CLI
	var commits []models.Commit
	for _, commit := range allCommits {
		if filter.Matches(commit) {
			commit.Repository = repoName
			commits = append(commits, commit)
		}
	}

	if len(commits) == 0 {
		return nil, fmt.Errorf("no commits match the specified criteria")
	}

	clicky.Infof("git log retrieved %d commits (%d after filtering) in %v for repository %s", len(allCommits), len(commits), time.Since(start), repoName)

	return commits, nil
}

func ParseGitLogOutput(output []byte) ([]models.Commit, error) {
	if len(output) == 0 {
		return nil, nil
	}

	const (
		RS  = "\x1e" // Record separator (between commits)
		US  = "\x1f" // Unit separator (between fields)
		GS  = "\x1d" // Group separator (between trailer keys/values)
		NUL = "\x00" // Null (between header and patch)
	)

	commitRecords := strings.Split(string(output), RS)
	var commits []models.Commit

	for _, record := range commitRecords {
		if strings.TrimSpace(record) == "" {
			continue
		}

		// Split header from patch
		parts := strings.SplitN(record, NUL, 2)
		headerStr := parts[0]
		patchStr := ""
		if len(parts) > 1 {
			patchStr = parts[1]
		}

		// Parse header fields
		fields := strings.Split(headerStr, US)
		if len(fields) < 11 {
			logger.Tracef("skipping malformed commit record with %d fields (expected 11)", len(fields))
			continue
		}

		// Parse dates
		authorDate, err := time.Parse(time.RFC3339, fields[3])
		if err != nil {
			logger.Tracef("failed to parse author date '%s': %v", fields[3], err)
			authorDate = time.Time{}
		}

		committerDate, err := time.Parse(time.RFC3339, fields[6])
		if err != nil {
			logger.Tracef("failed to parse committer date '%s': %v", fields[6], err)
			committerDate = time.Time{}
		}

		// Parse trailers
		trailerKeys := strings.Split(fields[9], GS)
		trailerValues := strings.Split(fields[10], GS)
		trailers := make(map[string]string)
		for i := 0; i < len(trailerKeys) && i < len(trailerValues); i++ {
			key := strings.TrimSpace(trailerKeys[i])
			value := strings.TrimSpace(trailerValues[i])
			if key == "" {
				continue
			}
			// Concatenate duplicate keys with comma
			if existing, ok := trailers[key]; ok {
				trailers[key] = existing + ", " + value
			} else {
				trailers[key] = value
			}
		}

		// Build commit message for parsing
		message := fields[7] // subject
		if fields[8] != "" { // body
			message += "\n" + fields[8]
		}

		// Use NewCommit to parse conventional commit format, tags, references
		commit := NewCommit(message)
		commit.Hash = fields[0]
		commit.Author = models.Author{
			Name:  fields[1],
			Email: fields[2],
			Date:  authorDate,
		}
		commit.Committer = models.Author{
			Name:  fields[4],
			Email: fields[5],
			Date:  committerDate,
		}
		commit.Patch = patchStr

		// Merge trailers from git with those parsed from body
		for k, v := range trailers {
			if existing, ok := commit.Trailers[k]; ok {
				commit.Trailers[k] = existing + ", " + v
			} else {
				commit.Trailers[k] = v
			}
		}

		commits = append(commits, commit)
	}

	return commits, nil
}

// getCommitBySHA fetches a single commit by SHA using git show
func getCommitBySHA(repoPath, sha string, pathFilters []string) (models.Commit, error) {
	args := []string{
		"show",
		"--date=iso-strict",
		commitLogPrettyFormat,
		"-p",
		sha,
	}

	// Add path filters if provided
	if len(pathFilters) > 0 {
		args = append(args, "--")
		args = append(args, pathFilters...)
	}

	cmd := exec.Command("git", args...)
	cmd.Dir = repoPath
	output, err := cmd.CombinedOutput()
	if err != nil {
		return models.Commit{}, fmt.Errorf("failed to get commit %s: %w", sha, err)
	}

	commits, err := ParseGitLogOutput(output)
	if err != nil || len(commits) == 0 {
		return models.Commit{}, fmt.Errorf("failed to parse commit %s: %w", sha, err)
	}

	return commits[0], nil
}

// getCommitsByRange fetches commits in a range using git log
func getCommitsByRange(repoPath, commitRange string, pathFilters []string) ([]models.Commit, error) {
	args := []string{
		"log",
		"--date=iso-strict",
		commitLogPrettyFormat,
		"-p",
		commitRange,
	}

	// Add path filters if provided
	if len(pathFilters) > 0 {
		args = append(args, "--")
		args = append(args, pathFilters...)
	}

	cmd := exec.Command("git", args...)
	cmd.Dir = repoPath
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("failed to get commits for range %s: %w", commitRange, err)
	}

	commits, err := ParseGitLogOutput(output)
	if err != nil {
		return nil, fmt.Errorf("failed to parse commits for range %s: %w", commitRange, err)
	}

	return commits, nil
}

func hasRef(repoPath, ref string) bool {
	cmd := exec.Command("git", "rev-parse", "--verify", "--quiet", ref)
	cmd.Dir = repoPath
	return cmd.Run() == nil
}
