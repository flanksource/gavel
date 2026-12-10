package verify

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

var configEditMu sync.Mutex

// HomeConfigPath is ~/.gavel.yaml.
func HomeConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find the home directory for %s: %w", GavelConfigFileName, err)
	}
	return filepath.Join(home, GavelConfigFileName), nil
}

// upsertConfigEntry sets the YAML entry at entry (e.g. remote.runners.<name>)
// in the gavel config at path to value. Only that entry's lines change: every
// other key, comment and blank line stays byte-for-byte. The result must parse
// as a gavel config holding exactly value at entry, read back through get,
// before it atomically replaces the file.
func upsertConfigEntry[T any](path string, entry []string, value T, get func(GavelConfig) (T, bool)) error {
	return editConfig(path,
		func(data []byte) ([]byte, error) { return upsertYAMLEntry(data, entry, value) },
		func(cfg GavelConfig) error {
			got, ok := get(cfg)
			if !ok || !sameYAML(got, value) {
				return fmt.Errorf("%s reads back as %+v, want %+v", yamlKey(entry), got, value)
			}
			return nil
		})
}

// removeConfigEntry deletes the entry at entry from the gavel config at path,
// along with each parent it would leave empty. Everything else stays
// byte-for-byte. An entry that is not set is an error.
func removeConfigEntry(path string, entry []string, has func(GavelConfig) bool) error {
	return editConfig(path,
		func(data []byte) ([]byte, error) { return removeYAMLEntry(data, entry) },
		func(cfg GavelConfig) error {
			if has(cfg) {
				return fmt.Errorf("%s is still set after removal", yamlKey(entry))
			}
			return nil
		})
}

// readConfigFile parses the gavel config at path alone, without merging any
// other layer; found is false for a missing file.
func readConfigFile(path string) (cfg GavelConfig, found bool, err error) {
	data, _, err := readForEdit(path)
	if err != nil || data == nil {
		return GavelConfig{}, false, err
	}
	cfg, err = parseGavelConfig(path, data)
	return cfg, err == nil, err
}

func yamlKey(entry []string) string { return strings.Join(entry, ".") }

// sameYAML compares two values by their YAML encoding, so a nil and an empty
// slice or map, which encode alike, compare equal.
func sameYAML(a, b any) bool {
	encodedA, errA := yaml.Marshal(a)
	encodedB, errB := yaml.Marshal(b)
	return errA == nil && errB == nil && bytes.Equal(encodedA, encodedB)
}

// editConfig applies edit to the bytes of the gavel config at path (empty when
// the file is missing), validates the result with the config loader's parser
// plus check, and only then writes it atomically.
func editConfig(path string, edit func([]byte) ([]byte, error), check func(GavelConfig) error) error {
	configEditMu.Lock()
	defer configEditMu.Unlock()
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
