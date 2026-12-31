package github

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/flanksource/gavel/github/activity"
	"github.com/flanksource/gavel/github/resource"
	"github.com/google/uuid"
)

const maxRemoteDiffBytes = 256 * 1024

type DiffPayload struct {
	Diff      string `json:"diff"`
	Truncated bool   `json:"truncated,omitempty"`
	Binary    bool   `json:"binary,omitempty"`
}

type restPRFile struct {
	Filename         string  `json:"filename"`
	PreviousFilename string  `json:"previous_filename"`
	Status           string  `json:"status"`
	Additions        int     `json:"additions"`
	Deletions        int     `json:"deletions"`
	Patch            *string `json:"patch"`
}

// FetchCommitDiff returns the unified diff for a single commit in opts.Repo.
func FetchCommitDiff(opts Options, sha string) (DiffPayload, error) {
	sha = strings.TrimSpace(sha)
	if sha == "" {
		return DiffPayload{}, fmt.Errorf("commit sha is required")
	}
	token, err := opts.token()
	if err != nil {
		return DiffPayload{}, err
	}
	repo, err := opts.resolveRepo()
	if err != nil {
		return DiffPayload{}, err
	}
	repoPath, err := repoAPIPath(repo)
	if err != nil {
		return DiffPayload{}, err
	}

	path := fmt.Sprintf("/repos/%s/commits/%s", repoPath, url.PathEscape(sha))
	req := resource.Request{Name: "commit-diffs", Scope: opts.readScope(token), ID: repoPath + ":" + sha, TTL: commitTTL(sha)}
	return resource.Read(opts.context(), req, func(ctx resource.LoadContext) (DiffPayload, error) {
		body, err := restGet(ctx, token, path, "application/vnd.github.diff")
		if err != nil {
			return DiffPayload{}, err
		}
		return truncateRemoteDiff(string(body), false), nil
	})
}

type PRFilePatchRequest struct {
	Number   int
	Filename string
	BaseSHA  string
	HeadSHA  string
}

const (
	mutablePatchTTL    = 5 * time.Second
	revisionPatchTTL   = time.Hour
	patchGenerationTTL = 2 * revisionPatchTTL
)

// FetchPRFilePatch returns the text patch for one file in a pull request.
func FetchPRFilePatch(opts Options, patch PRFilePatchRequest) (DiffPayload, error) {
	patch.Filename = strings.TrimSpace(patch.Filename)
	if patch.Number <= 0 {
		return DiffPayload{}, fmt.Errorf("pull request number must be positive")
	}
	if patch.Filename == "" {
		return DiffPayload{}, fmt.Errorf("file path is required")
	}
	token, err := opts.token()
	if err != nil {
		return DiffPayload{}, err
	}
	repo, err := opts.resolveRepo()
	if err != nil {
		return DiffPayload{}, err
	}
	repoPath, err := repoAPIPath(repo)
	if err != nil {
		return DiffPayload{}, err
	}

	generationRequest := prPatchGeneration(opts, token, repoPath, patch.Number)
	generation, _, err := resource.Peek[string](opts.context(), generationRequest)
	if err != nil {
		return DiffPayload{}, err
	}
	revision := ""
	ttl := mutablePatchTTL
	if fullSHA.MatchString(patch.BaseSHA) && fullSHA.MatchString(patch.HeadSHA) {
		revision = strings.ToLower(patch.BaseSHA + ":" + patch.HeadSHA)
		ttl = revisionPatchTTL
	}
	key := fmt.Sprintf("%s:%q:%q:%s", generationRequest.ID, generation, revision, patch.Filename)
	request := resource.Request{Name: "pull-request-file-patches", Scope: generationRequest.Scope, ID: key, TTL: ttl}
	path := fmt.Sprintf("/repos/%s/pulls/%d", repoPath, patch.Number)
	return resource.Read(opts.context(), request, func(ctx resource.LoadContext) (DiffPayload, error) {
		result, err := readPRFilePatch(ctx, token, path, patch)
		if err != nil || revision == "" {
			return result, err
		}
		if err := validatePRPatchRevision(ctx, token, repo, patch.Number, revision); err != nil {
			return DiffPayload{}, err
		}
		return result, nil
	})
}

func readPRFilePatch(ctx resource.LoadContext, token, path string, patch PRFilePatchRequest) (DiffPayload, error) {
	for page := 1; page <= 30; page++ {
		body, err := restGet(ctx, token, fmt.Sprintf("%s/files?per_page=100&page=%d", path, page), "")
		if err != nil {
			return DiffPayload{}, err
		}
		var files []restPRFile
		if err := json.Unmarshal(body, &files); err != nil {
			return DiffPayload{}, fmt.Errorf("parse pull request files: %w", err)
		}
		if files == nil {
			return DiffPayload{}, fmt.Errorf("files for pull request #%d must be an array", patch.Number)
		}
		for _, file := range files {
			if file.Filename == patch.Filename {
				diff := formatPRFilePatch(file)
				return truncateRemoteDiff(diff, diff == ""), nil
			}
		}
		if len(files) < 100 {
			break
		}
	}
	return DiffPayload{}, fmt.Errorf("file %q not found in pull request #%d", patch.Filename, patch.Number)
}

const prPatchRevisionQuery = `query($owner: String!, $repo: String!, $number: Int!) {
  repository(owner: $owner, name: $repo) {
    pullRequest(number: $number) { number headRefOid baseRef { target { oid } } }
  }
}`

func validatePRPatchRevision(ctx resource.LoadContext, token, repo string, number int, revision string) error {
	owner, name, _ := strings.Cut(repo, "/")
	body, _, err := readGraphQL(ctx, token, graphqlEndpoint(), activity.KindGraphQL, prPatchRevisionQuery, map[string]any{
		"owner": owner, "repo": name, "number": number,
	})
	if err != nil {
		return err
	}
	var result graphQLResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("parse pull request revisions: %w", err)
	}
	pr, err := result.Data.Repository.decodePullRequest()
	if err != nil {
		return err
	}
	if pr == nil || pr.Number != number || pr.BaseRef == nil || !strings.EqualFold(pr.BaseRef.Target.OID+":"+pr.HeadRefOid, revision) {
		return fmt.Errorf("pull request revisions changed while reading file patch from %s#%d", repo, number)
	}
	return nil
}

// InvalidatePRFilePatches advances the PR's generation so in-flight loads cannot revive prior patches.
func InvalidatePRFilePatches(opts Options, number int) error {
	if number <= 0 {
		return fmt.Errorf("pull request number must be positive")
	}
	token, err := opts.token()
	if err != nil {
		return err
	}
	repo, err := opts.resolveRepo()
	if err != nil {
		return err
	}
	path, err := repoAPIPath(repo)
	if err != nil {
		return err
	}
	return resource.Put(opts.context(), prPatchGeneration(opts, token, path, number), uuid.NewString())
}

func prPatchGeneration(opts Options, token, repo string, number int) resource.Request {
	return resource.Request{Name: "pull-request-patch-generations", Scope: opts.readScope(token), ID: fmt.Sprintf("%s:%d", strings.ToLower(repo), number), TTL: patchGenerationTTL}
}

func repoAPIPath(repo string) (string, error) {
	parts := strings.Split(strings.TrimSpace(repo), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", fmt.Errorf("repo must be owner/name")
	}
	return url.PathEscape(parts[0]) + "/" + url.PathEscape(parts[1]), nil
}

func formatPRFilePatch(file restPRFile) string {
	if file.Patch == nil || *file.Patch == "" {
		return ""
	}
	oldPath := file.Filename
	if file.PreviousFilename != "" {
		oldPath = file.PreviousFilename
	}
	var b strings.Builder
	fmt.Fprintf(&b, "diff --git a/%s b/%s\n", oldPath, file.Filename)
	switch strings.ToLower(file.Status) {
	case "added":
		b.WriteString("new file mode 100644\n")
	case "removed", "deleted":
		b.WriteString("deleted file mode 100644\n")
	case "renamed":
		fmt.Fprintf(&b, "rename from %s\nrename to %s\n", oldPath, file.Filename)
	}
	b.WriteString(*file.Patch)
	if !strings.HasSuffix(*file.Patch, "\n") {
		b.WriteByte('\n')
	}
	return b.String()
}

func truncateRemoteDiff(diff string, binary bool) DiffPayload {
	if len(diff) <= maxRemoteDiffBytes {
		return DiffPayload{Diff: diff, Binary: binary}
	}
	return DiffPayload{
		Diff:      truncateRemoteDiffAtLine(diff, maxRemoteDiffBytes) + "\n\n... diff truncated (showing first 256 KB) ...\n",
		Truncated: true,
		Binary:    binary,
	}
}

func truncateRemoteDiffAtLine(s string, max int) string {
	if len(s) <= max {
		return s
	}
	cut := s[:max]
	if nl := strings.LastIndexByte(cut, '\n'); nl > 0 {
		return cut[:nl]
	}
	return cut
}
