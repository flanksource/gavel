package github

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/pr/model"
)

var artifactURLPattern = regexp.MustCompile(
	`github\.com/([^/]+/[^/]+)/actions/runs/(\d+)/artifacts/(\d+)`,
)

// ErrArtifactResultsNotFound means the artifact downloaded successfully but
// does not contain a JSON results payload. Some workflows publish an empty or
// non-results gavel artifact; callers may ignore it without reporting a
// download failure.
var ErrArtifactResultsNotFound = errors.New("no .json file found in artifact zip")

// ParseArtifactURL extracts the repo, run ID, and artifact ID from a GitHub
// Actions artifact URL like:
//
//	https://github.com/owner/repo/actions/runs/123/artifacts/456
func ParseArtifactURL(url string) (repo string, runID int64, artifactID int64, err error) {
	m := artifactURLPattern.FindStringSubmatch(url)
	if len(m) < 4 {
		return "", 0, 0, fmt.Errorf("cannot parse artifact URL: %q", url)
	}
	runID, _ = strconv.ParseInt(m[2], 10, 64)
	artifactID, _ = strconv.ParseInt(m[3], 10, 64)
	return m[1], runID, artifactID, nil
}

var artifactLinkPattern = regexp.MustCompile(
	`\[View full results\]\((https://[^)]+/actions/runs/\d+/artifacts/\d+)\)`,
)

var stickyIDPattern = regexp.MustCompile(`^<!-- sticky-comment:(gavel[^\s>]*|[^\s>]+-gavel(?:-[^\s>]*)?) -->`)

var legacyCrashEnvelopePattern = regexp.MustCompile(
	`^\{"error":"gavel exited ([0-9]+) before writing results","exit_code":([0-9]+),"log_tail":"`,
)

// GavelArtifact identifies one gavel sticky comment on a PR — typically
// one per matrix shard (e.g. gavel-test-pg15, gavel-e2e). A single PR can
// have many of these.
type GavelArtifact struct {
	StickyID    string
	RunID       int64
	ArtifactID  int64
	ArtifactURL string
	CommentID   int64
	// CreatedAt is when the run uploaded the artifact; zero for one found
	// through a sticky comment.
	CreatedAt time.Time
}

// FindGavelArtifacts scans PR comments and returns one GavelArtifact per
// distinct sticky id. When the same id appears more than once (gavel
// rewrites the sticky comment on every push), the most recent occurrence
// wins. Order is determined by first appearance in the comment list so
// the UI renders shards in a stable, source-controlled order.
func FindGavelArtifacts(comments []model.PRComment) []GavelArtifact {
	publishers := map[string]bool{"github-actions": true, "github-actions[bot]": true}
	for author := range strings.SplitSeq(os.Getenv("GAVEL_TRUSTED_ARTIFACT_PUBLISHERS"), ",") {
		if login := strings.TrimSpace(author); login != "" {
			publishers[strings.ToLower(login)] = true
		}
	}
	type slot struct {
		idx int
		art GavelArtifact
	}
	byID := make(map[string]*slot)
	order := make([]string, 0)
	for _, c := range comments {
		if !c.IsIssueComment || c.IsReviewThread || !publishers[strings.ToLower(c.Author)] {
			continue
		}
		body := c.Body
		sm := stickyIDPattern.FindStringSubmatch(body)
		if len(sm) < 2 {
			continue
		}
		stickyID := sm[1]
		am := artifactLinkPattern.FindStringSubmatch(body)
		if len(am) < 2 {
			continue
		}
		url := am[1]
		_, runID, id, err := ParseArtifactURL(url)
		if err != nil {
			continue
		}
		art := GavelArtifact{
			StickyID:    stickyID,
			RunID:       runID,
			ArtifactID:  id,
			ArtifactURL: url,
			CommentID:   c.ID,
		}
		if existing, ok := byID[stickyID]; ok {
			existing.art = art
			continue
		}
		byID[stickyID] = &slot{idx: len(order), art: art}
		order = append(order, stickyID)
	}
	out := make([]GavelArtifact, len(order))
	for i, id := range order {
		out[i] = byID[id].art
	}
	return out
}

// FindRunGavelArtifacts lists the unexpired gavel artifacts that workflow runs
// uploaded, for workflows that post no sticky comment (`comment: false`, or a
// fork's read-only token). An artifact counts when its name contains "gavel",
// which covers the action's default "gavel-results" and per-shard names. The
// result follows runIDs order; runs that could not be listed are joined into
// the error and the rest are still returned.
func FindRunGavelArtifacts(opts Options, runIDs []int64) ([]GavelArtifact, error) {
	token, err := opts.token()
	if err != nil {
		return nil, fmt.Errorf("cannot list artifacts: %w", err)
	}
	repo, err := opts.resolveRepo()
	if err != nil {
		return nil, fmt.Errorf("cannot resolve repo for artifacts: %w", err)
	}
	found := make([][]GavelArtifact, len(runIDs))
	errs := make([]error, len(runIDs))
	var lists sync.WaitGroup
	for i, runID := range runIDs {
		lists.Go(func() {
			found[i], errs[i] = listRunGavelArtifacts(opts, token, repo, runID)
		})
	}
	lists.Wait()
	return slices.Concat(found...), errors.Join(errs...)
}

func listRunGavelArtifacts(opts Options, token, repo string, runID int64) ([]GavelArtifact, error) {
	path := fmt.Sprintf("/repos/%s/actions/runs/%d/artifacts?per_page=100", repo, runID)
	result, err := cachedGet(opts.context(), opts.cacheStore(), token, path, cachedGetOptions{})
	if err != nil {
		return nil, fmt.Errorf("list artifacts of run %d: %w", runID, err)
	}
	var list struct {
		Artifacts []struct {
			ID        int64     `json:"id"`
			Name      string    `json:"name"`
			Expired   bool      `json:"expired"`
			CreatedAt time.Time `json:"created_at"`
		} `json:"artifacts"`
	}
	if err := json.Unmarshal(result.Body, &list); err != nil {
		return nil, fmt.Errorf("parse artifacts of run %d: %w", runID, err)
	}
	var out []GavelArtifact
	for _, a := range list.Artifacts {
		if a.Expired || !strings.Contains(strings.ToLower(a.Name), "gavel") {
			continue
		}
		out = append(out, GavelArtifact{
			StickyID:    a.Name,
			RunID:       runID,
			ArtifactID:  a.ID,
			ArtifactURL: fmt.Sprintf("https://github.com/%s/actions/runs/%d/artifacts/%d", repo, runID, a.ID),
			CreatedAt:   a.CreatedAt,
		})
	}
	return out, nil
}

// DownloadArtifact downloads a GitHub Actions artifact ZIP and extracts
// gavel-results.json from it. The opts.Repo field must be set to the
// owner/repo that owns the artifact. An artifact never changes once uploaded,
// so a cached zip is served without asking GitHub again.
func DownloadArtifact(opts Options, artifactID int64) ([]byte, error) {
	token, err := opts.token()
	if err != nil {
		return nil, fmt.Errorf("cannot download artifact: %w", err)
	}
	repo, err := opts.resolveRepo()
	if err != nil {
		return nil, fmt.Errorf("cannot resolve repo for artifact: %w", err)
	}

	path := fmt.Sprintf("/repos/%s/actions/artifacts/%d/zip", repo, artifactID)
	result, err := cachedGet(opts.context(), opts.cacheStore(), token, path, cachedGetOptions{Immutable: true})
	if err != nil {
		return nil, fmt.Errorf("download artifact %d: %w", artifactID, err)
	}

	return extractJSONFromZip(result.Body)
}

// VerifyRun checks the artifact's provider identity independently of the link in a comment.
func (a GavelArtifact) VerifyRun(opts Options, head string) error {
	token, err := opts.token()
	if err != nil {
		return err
	}
	repo, err := opts.resolveRepo()
	if err != nil {
		return err
	}
	path := fmt.Sprintf("/repos/%s/actions/artifacts/%d", repo, a.ArtifactID)
	response, err := cachedGet(opts.context(), opts.cacheStore(), token, path, cachedGetOptions{Immutable: true})
	if err != nil {
		return err
	}
	var artifact struct {
		ID  int64 `json:"id"`
		Run struct {
			ID   int64  `json:"id"`
			Head string `json:"head_sha"`
		} `json:"workflow_run"`
	}
	if err := json.Unmarshal(response.Body, &artifact); err != nil {
		return fmt.Errorf("decode artifact %d metadata: %w", a.ArtifactID, err)
	}
	if artifact.ID != a.ArtifactID || artifact.Run.ID != a.RunID || head == "" || artifact.Run.Head != head {
		return fmt.Errorf("artifact %d belongs to run %d at %s, expected run %d at %s for artifact %d", artifact.ID, artifact.Run.ID, artifact.Run.Head, a.RunID, head, a.ArtifactID)
	}
	return nil
}

func extractJSONFromZip(data []byte) ([]byte, error) {
	r, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("open artifact zip: %w", err)
	}
	var resultJSON, log []byte
	logFound := false
	for _, f := range r.File {
		isResult := resultJSON == nil && strings.HasSuffix(f.Name, ".json")
		isLog := path.Base(f.Name) == "gavel.log"
		if !isResult && !isLog {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			logger.Warnf("skip zip entry %s: %v", f.Name, err)
			continue
		}
		defer rc.Close()
		content, err := io.ReadAll(io.LimitReader(rc, 50<<20)) // 50 MB cap
		if err != nil {
			return nil, fmt.Errorf("read zip entry %s: %w", f.Name, err)
		}
		if isResult {
			resultJSON = content
		}
		if isLog {
			log = content
			logFound = true
		}
	}
	if resultJSON == nil {
		return nil, ErrArtifactResultsNotFound
	}
	return repairLegacyCrashEnvelope(resultJSON, log, logFound)
}

func repairLegacyCrashEnvelope(resultJSON, log []byte, logFound bool) ([]byte, error) {
	if json.Valid(resultJSON) || !logFound || !bytes.HasSuffix(bytes.TrimSpace(resultJSON), []byte(`"}`)) {
		return resultJSON, nil
	}
	match := legacyCrashEnvelopePattern.FindSubmatch(resultJSON)
	if len(match) != 3 || !bytes.Equal(match[1], match[2]) {
		return resultJSON, nil
	}
	exitCode, err := strconv.Atoi(string(match[1]))
	if err != nil {
		return resultJSON, nil
	}
	repaired, err := json.Marshal(struct {
		Error    string `json:"error"`
		ExitCode int    `json:"exit_code"`
		LogTail  string `json:"log_tail"`
	}{
		Error:    fmt.Sprintf("gavel exited %d before writing results", exitCode),
		ExitCode: exitCode,
		LogTail:  tailString(string(log), 200),
	})
	if err != nil {
		return nil, fmt.Errorf("rebuild legacy crash envelope: %w", err)
	}
	return repaired, nil
}
