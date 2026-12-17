// An agent run's transcripts: its agent's transcript files come to serve as they grow, and serve
// keeps them under its data directory and ingests them into Captain's store.
package ui

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/captain/pkg/monitor"
	"github.com/flanksource/gavel/platform"
	"github.com/flanksource/gavel/sandbox"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TranscriptsDir is where serve keeps the transcripts agent runs upload, under dataDir.
func TranscriptsDir(dataDir string) string {
	return filepath.Join(dataDir, "transcripts")
}

// TranscriptRefusedError is a transcript that isn't one: an unknown source, a name outside the
// run's transcripts, or a file that isn't a transcript.
type TranscriptRefusedError struct{ Reason string }

func (e *TranscriptRefusedError) Error() string { return e.Reason }

// RunTranscripts keeps agent runs' transcripts under serve's data directory and ingests them into
// Captain's store.
type RunTranscripts struct {
	DB      *gorm.DB
	DataDir string
}

// Keep stores run's transcript file of source (claude, codex, or api for the transcript captain
// writes on this host of an API-mode run) at
// <data dir>/transcripts/<org>/<run>/<source>/<name>, replacing an earlier copy of it, ingests it,
// records the run, its organization and user as the session's owner, and returns the models the
// session's calls went to.
func (t RunTranscripts) Keep(ctx context.Context, run sandbox.RunRecord, source, name string, data io.Reader) ([]string, error) {
	// The source names a directory, so it becomes one of the fixed names rather than the caller's
	// own string.
	switch source {
	case "claude":
		source = "claude"
	case "codex":
		source = "codex"
	case "api":
		source = "api"
	default:
		return nil, &TranscriptRefusedError{Reason: fmt.Sprintf("transcript source %q is not claude, codex or api", source)}
	}
	// No ".." at all, even one that cleans away: the name is joined under the run's directory.
	if name == "" || filepath.IsAbs(name) || strings.Contains(name, "..") || filepath.Ext(name) != ".jsonl" {
		return nil, &TranscriptRefusedError{Reason: fmt.Sprintf("transcript name %q must be a relative .jsonl path inside the run's transcripts", name)}
	}
	clean := filepath.Clean(name)
	path := filepath.Join(TranscriptsDir(t.DataDir), run.Org.String(), run.ID.String(), source, clean)
	if err := writeFileAtomically(path, data); err != nil {
		return nil, fmt.Errorf("store transcript %s: %w", clean, err)
	}
	captain, err := captaindb.Use(t.DB)
	if err != nil {
		return nil, fmt.Errorf("open Captain's store: %w", err)
	}
	input, err := monitor.BuildIngestInput(ctx, captain, captaindb.LocalHostID(), source, path)
	if err != nil {
		return nil, &TranscriptRefusedError{Reason: fmt.Sprintf("read transcript %s of run %s: %v", clean, run.ID, err)}
	}
	session, err := captain.IngestTranscript(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("ingest transcript %s: %w", clean, err)
	}
	ids := []any{session.ID}
	if session.RootSessionID != nil {
		ids = append(ids, *session.RootSessionID)
	}
	for _, id := range ids {
		if err := t.DB.WithContext(ctx).Exec(`INSERT INTO session_owners (session_id, org_id, user_id, run_id) VALUES (?, ?, ?, ?)
			ON CONFLICT (session_id) DO NOTHING`, id, run.Org, run.User, run.ID).Error; err != nil {
			return nil, fmt.Errorf("record the owner of a session: %w", err)
		}
	}
	// Recounted here rather than at the next rollup pass, so the run's budgets see its calls at
	// once, and so a call a replay pruned, which leaves Captain's change feed nothing to read, is
	// taken off.
	turns, err := sessionTurns(ctx, t.DB, session.ID)
	if err != nil {
		return nil, fmt.Errorf("read the turns of transcript %s: %w", clean, err)
	}
	if err := (platform.Store{DB: t.DB}).RecountTurns(ctx, turns); err != nil {
		return nil, fmt.Errorf("count transcript %s's model calls towards the organization's usage: %w", clean, err)
	}
	models := []string{}
	if err := t.DB.WithContext(ctx).Raw(`SELECT DISTINCT calls.model FROM captain_model_calls calls
		JOIN captain_turns turns ON turns.id = calls.turn_id WHERE turns.session_id = ? AND calls.model <> '' ORDER BY calls.model`,
		session.ID).Scan(&models).Error; err != nil {
		return nil, fmt.Errorf("read the models transcript %s called: %w", clean, err)
	}
	return models, nil
}

// sessionTurns are the IDs of session's turns.
func sessionTurns(ctx context.Context, db *gorm.DB, session uuid.UUID) ([]uuid.UUID, error) {
	rows, err := db.WithContext(ctx).Raw(`SELECT id FROM captain_turns WHERE session_id = ?`, session).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var turns []uuid.UUID
	for rows.Next() {
		var turn uuid.UUID
		if err := rows.Scan(&turn); err != nil {
			return nil, err
		}
		turns = append(turns, turn)
	}
	return turns, rows.Err()
}

// writeFileAtomically replaces path with what r holds, so a reader never sees half an upload.
func writeFileAtomically(path string, r io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if _, err := io.Copy(file, r); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
