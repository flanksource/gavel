package verify

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sync"
)

var homeConfigMu sync.Mutex

// UpsertHomeRunner adds or replaces remote.runners.<name> in ~/.gavel.yaml.
// Only that entry's lines change: every other key, comment and blank line
// stays byte-for-byte. The result must parse as a gavel config holding
// exactly r under name before it atomically replaces the file.
func UpsertHomeRunner(name string, r RemoteRunner) error {
	if name == "" {
		return errors.New("upsert home runner: name is required")
	}
	if _, _, _, err := r.Parse(); err != nil {
		return err
	}
	return editHomeConfig(
		func(data []byte) ([]byte, error) { return upsertYAMLEntry(data, runnerPath(name), r) },
		func(cfg GavelConfig) error {
			if got, ok := cfg.Remote.Runners[name]; !ok || !reflect.DeepEqual(got, r) {
				return fmt.Errorf("remote runner %q reads back as %+v, want %+v", name, got, r)
			}
			return nil
		})
}

// RemoveHomeRunner deletes remote.runners.<name> from ~/.gavel.yaml, along
// with remote.runners and remote when they would be left empty. Everything
// else stays byte-for-byte. A runner that is not configured is an error.
func RemoveHomeRunner(name string) error {
	return editHomeConfig(
		func(data []byte) ([]byte, error) { return removeYAMLEntry(data, runnerPath(name)) },
		func(cfg GavelConfig) error {
			if _, ok := cfg.Remote.Runners[name]; ok {
				return fmt.Errorf("remote runner %q is still configured after removal", name)
			}
			return nil
		})
}

// HomeRunner reads remote.runners.<name> from ~/.gavel.yaml alone, without
// the repository's config; a missing file or runner is reported as not found.
func HomeRunner(name string) (RemoteRunner, bool, error) {
	path, err := homeGavelConfigPath()
	if err != nil {
		return RemoteRunner{}, false, err
	}
	data, _, err := readForEdit(path)
	if err != nil || data == nil {
		return RemoteRunner{}, false, err
	}
	cfg, err := parseGavelConfig(path, data)
	if err != nil {
		return RemoteRunner{}, false, err
	}
	runner, ok := cfg.Remote.Runners[name]
	return runner, ok, nil
}

func runnerPath(name string) []string { return []string{"remote", "runners", name} }

func homeGavelConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find the home directory for %s: %w", GavelConfigFileName, err)
	}
	return filepath.Join(home, GavelConfigFileName), nil
}

// editHomeConfig applies edit to ~/.gavel.yaml's bytes (empty when the file
// is missing), validates the result with the config loader's parser plus
// check, and only then writes it atomically.
func editHomeConfig(edit func([]byte) ([]byte, error), check func(GavelConfig) error) error {
	homeConfigMu.Lock()
	defer homeConfigMu.Unlock()
	path, err := homeGavelConfigPath()
	if err != nil {
		return err
	}
	data, mode, err := readForEdit(path)
	if err != nil {
		return err
	}
	edited, err := edit(data)
	if err != nil {
		return fmt.Errorf("edit %s: %w", path, err)
	}
	cfg, err := parseGavelConfig(path, edited)
	if err != nil {
		return fmt.Errorf("edited %s does not validate, left unchanged: %w", path, err)
	}
	if err := check(cfg); err != nil {
		return fmt.Errorf("edited %s left unchanged: %w", path, err)
	}
	return writeFileAtomic(path, edited, mode)
}

func readForEdit(path string) ([]byte, fs.FileMode, error) {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, 0o600, nil
	}
	if err != nil {
		return nil, 0, fmt.Errorf("stat %s: %w", path, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, fmt.Errorf("read %s: %w", path, err)
	}
	return data, info.Mode().Perm(), nil
}

func writeFileAtomic(path string, data []byte, mode fs.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file beside %s: %w", path, err)
	}
	defer os.Remove(tmp.Name()) //nolint:errcheck // gone after a successful rename
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write %s: %w", tmp.Name(), err)
	}
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod %s: %w", tmp.Name(), err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync %s: %w", tmp.Name(), err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close %s: %w", tmp.Name(), err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("replace %s: %w", path, err)
	}
	return nil
}
