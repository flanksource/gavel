package entity

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/clicky/entity"
	"github.com/flanksource/gavel/pr/model"
	"github.com/flanksource/gavel/prwatch"
	"github.com/flanksource/gavel/utils"
)

// LogsOptions are `pr logs`'s options: which jobs, how long a tail, and where the full logs go.
type LogsOptions struct {
	Selector
	Actions []string `flag:"actions" help:"Filter workflow actions by MatchItem patterns over run ID, workflow ID, workflow YAML path, workflow name, job ID, and job/check name"`
	Tail    int      `flag:"tail" help:"Last N lines of each job log to return (0 returns the whole log)" default:"100"`
	Dir     string   `flag:"dir" help:"Directory the full logs are written under: absolute, or relative to the worktree's repository root" default:".gavel/pr-logs"`
}

func (LogsOptions) ClickyActionFlags() {}

// JobLog is one failed, timed out or cancelled job and where its full log was written. Missing
// marks a job whose log could not be fetched.
type JobLog struct {
	Run        string `json:"run,omitempty"`
	Name       string `json:"name"`
	Conclusion string `json:"conclusion"`
	URL        string `json:"url,omitempty"`
	LogPath    string `json:"logPath,omitempty"`
	Tail       string `json:"tail,omitempty"`
	Missing    bool   `json:"missing,omitempty"`
}

// Logs is a PR and the full logs of its failed jobs, saved to files.
type Logs struct {
	Number int      `json:"number"`
	Title  string   `json:"title,omitempty"`
	URL    string   `json:"url,omitempty"`
	Dir    string   `json:"dir,omitempty"`
	Jobs   []JobLog `json:"jobs"`
}

func (r Logs) Pretty() api.Text {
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

// logs writes the full log of each of the PR's failed, timed out and cancelled jobs to
// <dir>/<pr>/<job id>-<job name>.log and returns their paths and tails.
func (d Deps) logs(ctx context.Context, id string, opts LogsOptions) (*Logs, error) {
	if opts.Tail < 0 {
		return nil, rejected(errors.New("--tail must not be negative"))
	}
	t, err := d.resolve(ctx, id, opts.Selector)
	if err != nil {
		return nil, err
	}
	if t.RunID != 0 {
		return nil, rejected(errors.New("an Actions run or job URL names no PR; use `pr status <url> --logs` for it"))
	}
	dir, err := logsDir(ctx, t.dir, opts.Dir)
	if err != nil {
		return nil, err
	}
	// prwatch applies the same --actions selection, and the same no-match failure, as status.
	result, _, err := prwatch.Run(prwatch.WatchOptions{Context: ctx, PRNumber: t.PR, Logs: true, Actions: opts.Actions,
		FetchSnapshot: func(ctx context.Context, watch prwatch.WatchOptions) (*prwatch.PRWatchResult, error) {
			snapshot, err := t.client.Status(ctx, watch.PRNumber, model.StatusOptions{Logs: true})
			if err != nil {
				return nil, err
			}
			return &prwatch.PRWatchResult{PR: snapshot.PR, Runs: snapshot.Runs}, nil
		},
	})
	if err != nil {
		return nil, fmt.Errorf("load PR #%d's job logs: %w", t.PR, err)
	}
	if result.PR == nil {
		return nil, fmt.Errorf("load PR #%d's job logs: the provider returned no PR", t.PR)
	}
	jobs, err := writeJobLogs(dir, result.PR.Number, result.Runs, opts.Tail)
	if err != nil {
		return nil, err
	}
	return &Logs{Number: result.PR.Number, Title: result.PR.Title, URL: result.PR.URL, Dir: filepath.Join(dir, strconv.Itoa(result.PR.Number)), Jobs: jobs}, nil
}

// logsDir resolves the dir option: an absolute path as given, a relative one against the
// checkout's repository root. Only the CLI may write outside that root: a call from MCP, chat or
// HTTP is confined to the worktree it names.
func logsDir(ctx context.Context, checkout, dir string) (string, error) {
	if strings.TrimSpace(dir) == "" {
		return "", rejected(errors.New("--dir must not be empty"))
	}
	cli := entity.OperationSurfaceFromContext(ctx) == "cli"
	if filepath.IsAbs(dir) && cli {
		return dir, nil
	}
	if checkout == "" {
		return "", rejected(fmt.Errorf("--dir %q needs a worktree to resolve it in and confine it to; name the worktree", dir))
	}
	out, err := exec.Command("git", "-C", checkout, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return "", fmt.Errorf("resolve --dir %q against the repository root of %s (pass an absolute --dir outside a repository): %w", dir, checkout, err)
	}
	root := strings.TrimSpace(string(out))
	resolved := filepath.Clean(dir)
	if !filepath.IsAbs(resolved) {
		resolved = filepath.Join(root, dir)
	}
	if relative, err := filepath.Rel(root, resolved); !cli && (err != nil || !filepath.IsLocal(relative)) {
		return "", rejected(fmt.Errorf("--dir %q is outside the worktree %s; only the CLI writes logs elsewhere", dir, root))
	}
	return resolved, nil
}

// writeJobLogs writes the full log of every job in runs that needs its logs to
// <dir>/<number>/<job id>-<slug>.log, in run then job order, and returns one entry per such job
// with its last tail lines (0 keeps the whole log).
func writeJobLogs(dir string, number int, runs map[int64]*model.WorkflowRun, tail int) ([]JobLog, error) {
	prDir := filepath.Join(dir, strconv.Itoa(number))
	var jobs []JobLog
	for _, runID := range slices.Sorted(maps.Keys(runs)) {
		run := runs[runID]
		for _, job := range run.Jobs {
			if !model.NeedsJobLogs(job.Conclusion) {
				continue
			}
			entry := JobLog{Run: run.Name, Name: job.Name, Conclusion: job.Conclusion, URL: job.URL}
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

// logFileSlug is the job name as a file-name fragment; a name with no letters or digits becomes
// "job", the ID before it keeping the file unique.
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
