package main

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/prwatch"
	"github.com/flanksource/gavel/utils"
)

type PRLogsOptions struct {
	Repo    string          `flag:"repo" short:"R" help:"GitHub owner/repo or hosted Azure DevOps repository URL"`
	Actions []string        `flag:"actions" help:"Filter workflow actions by MatchItem patterns over run ID, workflow ID, workflow YAML path, workflow name, job ID, and job/check name"`
	Tail    int             `flag:"tail" help:"Last N lines of each job log to print (0 prints the whole log)" default:"100"`
	Dir     string          `flag:"dir" help:"Directory the full logs are written under, relative to the repository root" default:".gavel/pr-logs"`
	Args    []string        `args:"true"`
	Context context.Context `json:"-"`
}

func (o PRLogsOptions) Help() api.Textable {
	return clicky.Text(`Save the full logs of a PR's failed, timed out and cancelled jobs to files.

With no argument it uses the current branch's PR. Accepts a PR number,
owner/repo + number, owner/repo#number, or a full PR URL, the same references
'gavel pr status' takes. Works for GitHub and hosted Azure DevOps.

Each job's full log is written to <dir>/<pr>/<job id>-<job name>.log, with
--dir relative to the repository root (default .gavel/pr-logs). The output lists
one row per job: name, conclusion, URL, the absolute log path and the last
--tail lines. Read or search the file for anything beyond the tail.

A PR with no failed jobs prints an explicit "no failed jobs" result and exits 0.

Examples:
  gavel pr logs                         # current branch's PR
  gavel pr logs 123 --tail 50           # PR #123, 50-line tails
  gavel pr logs 123 --actions 'CI / Test'   # only the matching jobs
  gavel pr logs 123 --dir /tmp/pr-logs --json`)
}

// PRJobLog is one failed, timed out or cancelled job and where its full log
// was written. Missing marks a job whose log could not be fetched.
type PRJobLog struct {
	Run        string `json:"run,omitempty"`
	Name       string `json:"name"`
	Conclusion string `json:"conclusion"`
	URL        string `json:"url,omitempty"`
	LogPath    string `json:"logPath,omitempty"`
	Tail       string `json:"tail,omitempty"`
	Missing    bool   `json:"missing,omitempty"`
}

// PRLogsResult is the command's output: the PR and its saved job logs.
type PRLogsResult struct {
	Number int        `json:"number"`
	Title  string     `json:"title,omitempty"`
	URL    string     `json:"url,omitempty"`
	Dir    string     `json:"dir,omitempty"`
	Jobs   []PRJobLog `json:"jobs"`
}

func (r PRLogsResult) Pretty() api.Text {
	text := clicky.Text(fmt.Sprintf("PR #%d", r.Number), "font-bold")
	if r.Title != "" {
		text = text.Append(" "+r.Title, "")
	}
	if len(r.Jobs) == 0 {
		return text.NewLine().Append(fmt.Sprintf("No failed, timed out or cancelled jobs on PR #%d", r.Number), "text-green-600")
	}
	for _, job := range r.Jobs {
		text = text.NewLine().NewLine().Append("✗ ", "text-red-600").Append(strings.TrimPrefix(job.Run+" / "+job.Name, " / "), "font-bold").
			Append(" ("+job.Conclusion+")", "text-red-600")
		if job.URL != "" {
			text = text.NewLine().Append("  "+job.URL, "text-blue-600")
		}
		if job.Missing {
			text = text.NewLine().Append("  log unavailable: it could not be fetched (see the warnings above)", "text-yellow-600")
			continue
		}
		text = text.NewLine().Append("  log: ", "text-gray-500").Append(job.LogPath, "text-cyan-600")
		if job.Tail != "" {
			text = text.NewLine().Append(job.Tail, "text-gray-700")
		}
	}
	return text
}

func runPRLogs(opts PRLogsOptions) (any, error) {
	if opts.Tail < 0 {
		return nil, fmt.Errorf("--tail must not be negative")
	}
	ctx := prCommandContext(opts.Context)
	client, number, workDir, err := resolvePRClient(ctx, opts.Args, opts.Repo)
	if err != nil {
		return nil, err
	}
	dir, err := prLogsDir(workDir, opts.Dir)
	if err != nil {
		return nil, err
	}
	// prwatch applies the same --actions selection, and the same no-match
	// failure, as `gavel pr status --actions`.
	result, _ := prwatch.Run(prwatch.WatchOptions{Context: ctx, PRNumber: number, Logs: true, Actions: opts.Actions,
		FetchSnapshot: func(ctx context.Context, watch prwatch.WatchOptions) (*prwatch.PRWatchResult, error) {
			snapshot, err := client.Status(ctx, watch.PRNumber, model.StatusOptions{Logs: true})
			if err != nil {
				return nil, err
			}
			return &prwatch.PRWatchResult{PR: snapshot.PR, Runs: snapshot.Runs}, nil
		},
	})
	if result == nil || result.PR == nil {
		return nil, fmt.Errorf("could not load the PR's job logs (see the error above)")
	}
	jobs, err := writePRJobLogs(dir, result.PR.Number, result.Runs, opts.Tail)
	if err != nil {
		return nil, err
	}
	return &PRLogsResult{Number: result.PR.Number, Title: result.PR.Title, URL: result.PR.URL, Dir: filepath.Join(dir, strconv.Itoa(result.PR.Number)), Jobs: jobs}, nil
}

// prLogsDir resolves --dir: an absolute path as given, a relative one against
// the working directory's repository root.
func prLogsDir(workDir, dir string) (string, error) {
	if strings.TrimSpace(dir) == "" {
		return "", fmt.Errorf("--dir must not be empty")
	}
	if filepath.IsAbs(dir) {
		return dir, nil
	}
	root, err := gitRepoRoot(workDir)
	if err != nil {
		return "", fmt.Errorf("resolve --dir %q against the repository root (pass an absolute --dir outside a repository): %w", dir, err)
	}
	return filepath.Join(root, dir), nil
}

// writePRJobLogs writes the full log of every job in runs that needs its logs
// to <dir>/<number>/<job id>-<slug>.log, in run then job order, and returns
// one entry per such job with the last tail lines (0 keeps the whole log).
func writePRJobLogs(dir string, number int, runs map[int64]*model.WorkflowRun, tail int) ([]PRJobLog, error) {
	prDir := filepath.Join(dir, strconv.Itoa(number))
	var jobs []PRJobLog
	for _, runID := range slices.Sorted(maps.Keys(runs)) {
		run := runs[runID]
		for _, job := range run.Jobs {
			if !model.NeedsJobLogs(job.Conclusion) {
				continue
			}
			entry := PRJobLog{Run: run.Name, Name: job.Name, Conclusion: job.Conclusion, URL: job.URL}
			if job.Logs == "" {
				entry.Missing = true
				jobs = append(jobs, entry)
				continue
			}
			id := job.NativeID
			if job.DatabaseID != 0 {
				id = strconv.FormatInt(job.DatabaseID, 10)
			}
			if id == "" {
				return nil, fmt.Errorf("job %q in run %q has no ID to name its log file", job.Name, run.Name)
			}
			if err := utils.MkdirOutput(prDir, 0o755); err != nil {
				return nil, fmt.Errorf("create log directory %s: %w", prDir, err)
			}
			entry.LogPath = filepath.Join(prDir, id+"-"+logFileSlug(job.Name)+".log")
			if err := os.WriteFile(entry.LogPath, []byte(job.Logs), 0o644); err != nil {
				return nil, fmt.Errorf("write log for job %q: %w", job.Name, err)
			}
			entry.Tail = tailLines(job.Logs, tail)
			jobs = append(jobs, entry)
		}
	}
	return jobs, nil
}

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

// logFileSlug is the job name as a file-name fragment; a name with no letters
// or digits becomes "job", the ID before it keeping the file unique.
func logFileSlug(name string) string {
	return cmp.Or(strings.Trim(nonSlugChars.ReplaceAllString(strings.ToLower(name), "-"), "-"), "job")
}

func tailLines(logs string, n int) string {
	lines := strings.Split(strings.TrimRight(logs, "\n"), "\n")
	if n > 0 && len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

func init() {
	clicky.AddNamedCommand("logs", prCmd, PRLogsOptions{}, runPRLogs)
}
