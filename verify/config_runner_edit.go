package verify

import (
	"fmt"
)

// UpsertRunner adds or replaces remote.runners.<name> in the gavel config at
// path, keeping every other line of the file byte-for-byte. A runner that does
// not validate is refused before the file is read.
func UpsertRunner(path, name string, r RemoteRunner) error {
	if err := ValidateRunnerName(name); err != nil {
		return err
	}
	if err := r.Validate(); err != nil {
		return fmt.Errorf("remote runner %s: %w", name, err)
	}
	return upsertConfigEntry(path, runnerPath(name), r, func(cfg GavelConfig) (RemoteRunner, bool) {
		got, ok := cfg.Remote.Runners[name]
		return got, ok
	})
}

// RemoveRunner deletes remote.runners.<name> from the gavel config at path,
// with the runners and remote keys it leaves empty. A runner that is not set
// there is an error.
func RemoveRunner(path, name string) error {
	return removeConfigEntry(path, runnerPath(name), func(cfg GavelConfig) bool {
		_, ok := cfg.Remote.Runners[name]
		return ok
	})
}

// ReadRunner reads remote.runners.<name> from the gavel config at path alone,
// without merging other layers; a missing file or runner is not found.
func ReadRunner(path, name string) (RemoteRunner, bool, error) {
	cfg, _, err := readConfigFile(path)
	if err != nil {
		return RemoteRunner{}, false, err
	}
	r, ok := cfg.Remote.Runners[name]
	return r, ok, nil
}

// RunnerYAML is the YAML block UpsertRunner writes for r into an empty file.
func RunnerYAML(name string, r RemoteRunner) (string, error) {
	data, err := upsertYAMLEntry(nil, runnerPath(name), r)
	return string(data), err
}

func runnerPath(name string) []string { return []string{"remote", "runners", name} }
