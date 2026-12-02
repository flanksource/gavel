package status

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	rpchttp "github.com/flanksource/clicky/rpc/http"
	"github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/internal/linecounts"
	"github.com/flanksource/gavel/verify"
)

// gitCommand is git run in workDir with opts' global options before args and
// its extra environment.
func gitCommand(ctx context.Context, workDir string, opts Options, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", append(append(make([]string, 0, len(opts.GitConfig)+len(args)), opts.GitConfig...), args...)...)
	cmd.Dir = workDir
	if len(opts.GitEnv) > 0 {
		cmd.Env = append(os.Environ(), opts.GitEnv...)
	}
	return cmd
}

func runGitStatus(ctx context.Context, workDir string, opts Options) ([]byte, error) {
	stopGit := rpchttp.Track(ctx, "git")
	defer stopGit()
	cmd := gitCommand(ctx, workDir, opts, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git status: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

func currentBranch(ctx context.Context, workDir string, opts Options) (string, error) {
	stopGit := rpchttp.Track(ctx, "git")
	defer stopGit()
	out, err := gitCommand(ctx, workDir, opts, "rev-parse", "--abbrev-ref", "HEAD").Output()
	if err != nil {
		// No HEAD yet (fresh repo) or other transient state — report blank.
		return "", nil
	}
	name := strings.TrimSpace(string(out))
	if name == "HEAD" {
		return "(detached)", nil
	}
	return name, nil
}

// parseStatusPorcelain decodes `git status --porcelain=v1 -z` output. Each
// record is: 2 status bytes, 1 space, path, NUL terminator. For R/C entries
// the record is followed by another NUL-terminated path containing the
// original (pre-rename) name, per git's v1 porcelain format.
func parseStatusPorcelain(raw []byte) ([]FileStatus, error) {
	records := splitNullDelimited(raw)
	var files []FileStatus
	for i := 0; i < len(records); i++ {
		rec := records[i]
		if len(rec) < 3 {
			continue
		}
		stagedByte, workByte := rec[0], rec[1]
		payload := string(rec[3:])

		fs := FileStatus{
			Path:       payload,
			StagedKind: mapKindByte(stagedByte),
			WorkKind:   mapKindByte(workByte),
			State:      deriveState(stagedByte, workByte),
		}
		if fs.State == StateConflict {
			fs.ConflictReason = ConflictReasonUnmerged
		}

		if stagedByte == 'R' || stagedByte == 'C' || workByte == 'R' || workByte == 'C' {
			if i+1 >= len(records) {
				return nil, fmt.Errorf("rename record missing original path: %q", rec)
			}
			i++
			fs.PreviousPath = string(records[i])
		}

		files = append(files, fs)
	}
	return files, nil
}

// filterGavelCache drops .gavel/ entries from the status display since they
// are managed by gavel itself and would show up as untracked otherwise.
func filterGavelCache(files []FileStatus) []FileStatus {
	out := files[:0]
	for _, f := range files {
		if strings.HasPrefix(f.Path, ".gavel/") || f.Path == ".gavel" {
			continue
		}
		out = append(out, f)
	}
	return out
}

// filterByFolder keeps only files at or under prefix (slash-separated, relative
// to workDir). An empty prefix is a no-op. Prefix "." is treated as empty so
// callers can pass cwd-relative paths through filepath.Rel without a special case.
func filterByFolder(files []FileStatus, prefix string) []FileStatus {
	prefix = strings.Trim(filepath.ToSlash(prefix), "/")
	if prefix == "" || prefix == "." {
		return files
	}
	out := files[:0]
	for _, f := range files {
		if f.Path == prefix || strings.HasPrefix(f.Path, prefix+"/") {
			out = append(out, f)
		}
	}
	return out
}

// filterGitIgnored drops files matching the repo's .gitignore, so force-tracked
// but ignored bundles (e.g. testrunner/ui/dist/testui.js) don't surface as
// modifications. Staged files are kept regardless: what status shows then
// matches what `gavel commit` will commit, and a manually `git add`-ed ignored
// file stays visible. A !-negation in Git's ignore rules re-includes a path.
func filterGitIgnored(ctx context.Context, files []FileStatus, workDir string) ([]FileStatus, error) {
	paths := make([]git.VisibilityPath, len(files))
	for i, f := range files {
		// git status reports an untracked directory as "dir/"; visibility takes
		// the clean path and the directory flag instead.
		trimmed := strings.TrimSuffix(f.Path, "/")
		paths[i] = git.VisibilityPath{Path: trimmed, Directory: trimmed != f.Path}
	}
	visibility, err := git.CheckVisibility(ctx, git.VisibilityOptions{Directory: workDir, Paths: paths, IgnoreIndex: true})
	if err != nil {
		return nil, fmt.Errorf("check ignored project files: %w", err)
	}
	out := files[:0]
	for i, f := range files {
		if visibility[i].Visible || f.State == StateStaged || f.State == StateBoth || f.State == StateConflict {
			out = append(out, f)
		}
	}
	return out, nil
}

func filterCommitIgnored(files []FileStatus, cfg verify.CommitConfig) ([]FileStatus, error) {
	paths := make([]string, len(files))
	for i, file := range files {
		paths[i] = file.Path
	}
	matches, err := verify.MatchCommitIgnoreFiles(paths, cfg.GitIgnore, cfg.Allow)
	if err != nil {
		return nil, fmt.Errorf("evaluate .gavel.yaml commit.gitignore: %w", err)
	}
	ignored := make(map[string]struct{}, len(matches))
	for _, match := range matches {
		ignored[match.File] = struct{}{}
	}
	out := files[:0]
	for _, file := range files {
		_, blocked := ignored[file.Path]
		if !blocked || file.State == StateStaged || file.State == StateBoth || file.State == StateConflict {
			out = append(out, file)
		}
	}
	return out, nil
}

func splitNullDelimited(raw []byte) []string {
	if len(raw) == 0 {
		return nil
	}
	s := string(raw)
	s = strings.TrimRight(s, "\x00")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\x00")
}

func mapKindByte(b byte) ChangeKind {
	switch b {
	case 'M':
		return KindModified
	case 'A':
		return KindAdded
	case 'D':
		return KindDeleted
	case 'R':
		return KindRenamed
	case 'C':
		return KindCopied
	case 'T':
		return KindTypeChange
	case '?':
		return KindUntracked
	case ' ':
		return KindUnknown
	case 'U':
		return KindModified
	default:
		return KindUnknown
	}
}

func deriveState(stagedByte, workByte byte) FileState {
	switch {
	case stagedByte == '?' && workByte == '?':
		return StateUntracked
	case isConflictPair(stagedByte, workByte):
		return StateConflict
	case stagedByte != ' ' && workByte != ' ':
		return StateBoth
	case stagedByte != ' ':
		return StateStaged
	default:
		return StateUnstaged
	}
}

// isConflictPair returns true for the unmerged-path combinations git uses in
// porcelain output: any pair with a 'U', plus the special cases AA and DD.
func isConflictPair(staged, work byte) bool {
	if staged == 'U' || work == 'U' {
		return true
	}
	if staged == 'A' && work == 'A' {
		return true
	}
	if staged == 'D' && work == 'D' {
		return true
	}
	return false
}

// enrichWithLineCounts fills in Adds/Dels for each FileStatus by combining
// staged and unstaged numstat output, and by counting untracked text directly.
// Binary files and non-SLOC assets retain their status without line counts.
func enrichWithLineCounts(ctx context.Context, workDir string, opts Options, files []FileStatus) error {
	staged, err := numstat(ctx, workDir, opts, true)
	if err != nil {
		return err
	}
	unstaged, err := numstat(ctx, workDir, opts, false)
	if err != nil {
		return err
	}

	for i := range files {
		f := &files[i]
		key := f.Path
		if !linecounts.Supported(key) || staged[key].binary || unstaged[key].binary {
			continue
		}
		if s, ok := staged[key]; ok {
			f.Adds += s.adds
			f.Dels += s.dels
		}
		if u, ok := unstaged[key]; ok {
			f.Adds += u.adds
			f.Dels += u.dels
		}
		if f.State == StateUntracked && f.Adds == 0 && f.Dels == 0 {
			stopFile := rpchttp.Track(ctx, "file")
			f.Adds, err = countFileLines(filepath.Join(workDir, f.Path))
			stopFile()
			if err != nil {
				return err
			}
		}
	}
	return nil
}

type numstatEntry struct {
	adds   int
	dels   int
	binary bool
}

func numstat(ctx context.Context, workDir string, opts Options, cached bool) (map[string]numstatEntry, error) {
	args := []string{"diff", "--numstat", "-z", "--find-renames"}
	if cached {
		args = append(args, "--cached")
	}
	stopGit := rpchttp.Track(ctx, "git")
	defer stopGit()
	cmd := gitCommand(ctx, workDir, opts, args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git diff --numstat (cached=%v): %w: %s", cached, err, strings.TrimSpace(stderr.String()))
	}

	result := map[string]numstatEntry{}
	records := splitNullDelimited(out)
	for i := 0; i < len(records); i++ {
		rec := records[i]
		if rec == "" {
			continue
		}
		fields := strings.Split(rec, "\t")
		if len(fields) < 3 {
			continue
		}
		adds, dels := parseNumstatCount(fields[0]), parseNumstatCount(fields[1])
		path := fields[2]
		if path == "" && i+2 < len(records) {
			// Rename entry: "adds\tdels\t" then two NUL-separated paths.
			i++
			i++
			path = records[i]
		}
		result[path] = numstatEntry{adds: adds, dels: dels, binary: fields[0] == "-" || fields[1] == "-"}
	}
	return result, nil
}

func parseNumstatCount(s string) int {
	if s == "-" {
		return 0
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0
		}
		n = n*10 + int(r-'0')
	}
	return n
}

func countFileLines(path string) (int, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return 0, fmt.Errorf("stat untracked file %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return 0, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, fmt.Errorf("read untracked file %s: %w", path, err)
	}
	if len(data) == 0 || bytes.IndexByte(data, 0) >= 0 {
		return 0, nil
	}
	n := bytes.Count(data, []byte{'\n'})
	if data[len(data)-1] != '\n' {
		n++
	}
	return n, nil
}

// enrichWithModTime stats each file's working-tree path and records the
// resulting mtime on FileStatus.ModifiedAt. Best-effort: stat failures (file
// is deleted, broken symlink, permission error) leave ModifiedAt zero.
func enrichWithModTime(workDir string, files []FileStatus) {
	for i := range files {
		f := &files[i]
		if f.WorkKind == KindDeleted || f.StagedKind == KindDeleted {
			continue
		}
		info, err := os.Stat(filepath.Join(workDir, f.Path))
		if err != nil {
			continue
		}
		f.ModifiedAt = info.ModTime()
	}
}

// Conflict-marker scanning constants.
const (
	conflictMaxFileBytes  = 1 << 20 // 1 MiB; bigger files are skipped (binary or generated)
	conflictBinarySniffer = 8192    // bytes inspected for NUL byte to skip binaries
	conflictMaxLineBytes  = 1 << 20 // 1 MiB single-line cap for the scanner
)

// enrichWithConflictMarkers promotes any file whose working-tree content
// contains unresolved git conflict markers to StateConflict, even when git's
// porcelain output no longer flags the file as unmerged. This catches the
// "git add of a partially-resolved file" case where the staged content still
// has <<<<<<< / ======= / >>>>>>> lines.
//
// Best-effort: I/O errors, binary files, and oversized files are silently
// skipped so a single unreadable file never breaks the whole status command.
func enrichWithConflictMarkers(workDir string, files []FileStatus) {
	for i := range files {
		f := &files[i]
		if f.State == StateConflict {
			continue
		}
		if f.WorkKind == KindDeleted || f.StagedKind == KindDeleted {
			continue
		}
		if fileHasConflictMarkers(filepath.Join(workDir, f.Path)) {
			f.State = StateConflict
			f.ConflictReason = ConflictReasonMarker
		}
	}
}

// fileHasConflictMarkers returns true iff the file at absPath contains all
// three of the standard merge-conflict markers — a line starting with
// "<<<<<<< ", a line that is exactly "=======", and a line starting with
// ">>>>>>> ". Requiring all three together avoids false positives on
// Markdown rule lines or code that happens to contain `=======` alone.
func fileHasConflictMarkers(absPath string) bool {
	info, err := os.Stat(absPath)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 || info.Size() > conflictMaxFileBytes {
		return false
	}

	file, err := os.Open(absPath)
	if err != nil {
		return false
	}
	defer file.Close()

	if isLikelyBinary(file) {
		return false
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return false
	}

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), conflictMaxLineBytes)

	var hasStart, hasMid, hasEnd bool
	for scanner.Scan() {
		line := scanner.Bytes()
		switch {
		case !hasStart && bytes.HasPrefix(line, []byte("<<<<<<< ")):
			hasStart = true
		case !hasMid && (bytes.Equal(line, []byte("=======")) || bytes.HasPrefix(line, []byte("======= "))):
			hasMid = true
		case !hasEnd && bytes.HasPrefix(line, []byte(">>>>>>> ")):
			hasEnd = true
		}
		if hasStart && hasMid && hasEnd {
			return true
		}
	}
	return false
}

// isLikelyBinary samples the first few KB of the reader and returns true if
// it contains a NUL byte, matching git's own binary-detection heuristic. The
// reader is left at an arbitrary offset; callers should Seek back if needed.
func isLikelyBinary(r io.Reader) bool {
	buf := make([]byte, conflictBinarySniffer)
	n, err := io.ReadFull(r, buf)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return true
	}
	return bytes.IndexByte(buf[:n], 0) >= 0
}

// EnrichRepomap classifies each file's language and scopes with repomap, for
// files gathered without it (e.g. a stored status scan). Paths are relative to
// workDir; a file repomap cannot classify carries its RepomapError instead.
func EnrichRepomap(workDir string, files []FileStatus) {
	for i := range files {
		enrichWithRepomap(&files[i], workDir)
	}
}

func enrichWithRepomap(fs *FileStatus, workDir string) {
	// Untracked files usually aren't in the arch index, but repomap can still
	// classify by extension/path — try anyway, ignore empty results.
	abs := filepath.Join(workDir, fs.Path)
	fm, err := fetchFileMapFunc(abs, "")
	if err != nil {
		fs.RepomapError = err
		return
	}
	fs.FileMap = fm
}

// Counts breaks down Files by state for header rendering.
type Counts struct {
	Staged    int
	Unstaged  int
	Both      int
	Untracked int
	Conflict  int
	Adds      int
	Dels      int
}

func (r *Result) Counts() Counts {
	var c Counts
	for _, f := range r.Files {
		switch f.State {
		case StateStaged:
			c.Staged++
		case StateUnstaged:
			c.Unstaged++
		case StateBoth:
			c.Both++
		case StateUntracked:
			c.Untracked++
		case StateConflict:
			c.Conflict++
		}
		c.Adds += f.Adds
		c.Dels += f.Dels
	}
	return c
}
