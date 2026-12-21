package slots

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gofrs/flock"
)

const (
	daemonBackoffBase = 30 * time.Second
	daemonBackoffMax  = 30 * time.Minute
)

// DaemonBackoff persists across short-lived gavel-go-tool processes, so a
// broken probe costs one attempt per window instead of one per compile.
type DaemonBackoff struct {
	Failures int       `json:"failures"`
	Until    time.Time `json:"until"`
	Error    string    `json:"error"`
}

func daemonBackoffPath(cache string) string {
	return filepath.Join(cache, "slots", "daemon-backoff.json")
}

func readDaemonBackoff(cache string) (DaemonBackoff, error) {
	var backoff DaemonBackoff
	data, err := os.ReadFile(daemonBackoffPath(cache))
	if errors.Is(err, os.ErrNotExist) {
		return backoff, nil
	}
	if err != nil {
		return backoff, err
	}
	if err := json.Unmarshal(data, &backoff); err != nil {
		return backoff, fmt.Errorf("decode %s: %w", daemonBackoffPath(cache), err)
	}
	return backoff, nil
}

// recordDaemonFailure doubles the window, unless another process already
// opened one.
func recordDaemonFailure(cache, reason string, now time.Time) (err error) {
	path := daemonBackoffPath(cache)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	lock := flock.New(path + ".lock")
	if err := lock.Lock(); err != nil {
		return fmt.Errorf("lock slots daemon backoff: %w", err)
	}
	defer func() { err = errors.Join(err, lock.Close()) }()
	backoff, err := readDaemonBackoff(cache)
	if err != nil || backoff.Until.After(now) {
		return err
	}
	backoff.Failures++
	backoff.Until = now.Add(daemonBackoffDelay(backoff.Failures))
	backoff.Error = reason
	return writeJSONFile(path, backoff)
}

func daemonBackoffDelay(failures int) time.Duration {
	delay := daemonBackoffBase
	for i := 1; i < failures && delay < daemonBackoffMax; i++ {
		delay *= 2
	}
	return min(delay, daemonBackoffMax)
}

func clearDaemonBackoff(cache string) error {
	if err := os.Remove(daemonBackoffPath(cache)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// writeJSONFile replaces path atomically, so concurrent readers never see a
// partial document.
func writeJSONFile(path string, value any) (err error) {
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+"-*")
	if err != nil {
		return err
	}
	defer func() {
		if removeErr := os.Remove(f.Name()); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			err = errors.Join(err, removeErr)
		}
	}()
	if err := errors.Join(json.NewEncoder(f).Encode(value), f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
