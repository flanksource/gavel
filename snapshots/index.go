package snapshots

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/flanksource/commons-db/blob"
)

// IndexName is the snapshot store key that caches each run's RunInfo, so
// ListRuns decodes a run-*.json once rather than on every listing. Run
// snapshots are immutable and can hold gigabytes of captured output.
const IndexName = "runs-index.json"

// indexVersion is bumped whenever runInfo derives a RunInfo differently, so
// summaries cached by an older gavel are recomputed rather than served.
const indexVersion = 3

type indexFile struct {
	Version int                   `json:"version"`
	Runs    map[string]indexEntry `json:"runs"`
}

// indexEntry is one run's cached summary, valid while the snapshot keeps the
// size and mtime it was summarized at.
type indexEntry struct {
	Size    int64     `json:"size"`
	ModTime time.Time `json:"modTime"`
	Info    RunInfo   `json:"info"`
}

// runIndex maps a run snapshot's key to its cached summary.
type runIndex struct {
	entries map[string]indexEntry
	dirty   bool
}

// loadIndex reads the store's index. A missing index, or one written for
// another indexVersion, starts empty; an undecodable one is an error, since it
// is only ever replaced whole by save.
func loadIndex(store blob.Store) (*runIndex, error) {
	index := &runIndex{entries: map[string]indexEntry{}}
	data, err := readKey(store, IndexName)
	if errors.Is(err, blob.ErrNotFound) {
		return index, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read run index: %w", err)
	}
	var file indexFile
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("decode run index %s: %w", IndexName, err)
	}
	if file.Version == indexVersion && file.Runs != nil {
		index.entries = file.Runs
	}
	return index, nil
}

// lookup returns the cached summary of object when it is unchanged.
func (ix *runIndex) lookup(object blob.Object, location string) (RunInfo, bool) {
	entry, ok := ix.entries[object.Key]
	if !ok || entry.Size != object.Size || !entry.ModTime.Equal(object.ModTime) {
		return RunInfo{}, false
	}
	entry.Info.Path = location
	return entry.Info, true
}

func (ix *runIndex) store(object blob.Object, info RunInfo) {
	ix.entries[object.Key] = indexEntry{Size: object.Size, ModTime: object.ModTime, Info: info}
	ix.dirty = true
}

// save replaces the store's index when a lookup missed.
func (ix *runIndex) save(store blob.Store) error {
	if !ix.dirty {
		return nil
	}
	data, err := json.Marshal(indexFile{Version: indexVersion, Runs: ix.entries})
	if err != nil {
		return fmt.Errorf("encode run index: %w", err)
	}
	if err := store.Write(context.Background(), IndexName, bytes.NewReader(data)); err != nil {
		return fmt.Errorf("write run index: %w", err)
	}
	return nil
}
