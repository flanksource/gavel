package verify

import (
	"errors"
)

// UpsertHomeRunner adds or replaces remote.runners.<name> in ~/.gavel.yaml,
// keeping every other line of the file byte-for-byte.
func UpsertHomeRunner(name string, r RemoteRunner) error {
	if name == "" {
		return errors.New("upsert home runner: name is required")
	}
	if _, _, _, err := r.Parse(); err != nil {
		return err
	}
	path, err := HomeConfigPath()
	if err != nil {
		return err
	}
	return upsertConfigEntry(path, runnerPath(name), r, func(cfg GavelConfig) (RemoteRunner, bool) {
		got, ok := cfg.Remote.Runners[name]
		return got, ok
	})
}

// RemoveHomeRunner deletes remote.runners.<name> from ~/.gavel.yaml, along
// with remote.runners and remote when they would be left empty. Everything
// else stays byte-for-byte. A runner that is not configured is an error.
func RemoveHomeRunner(name string) error {
	path, err := HomeConfigPath()
	if err != nil {
		return err
	}
	return removeConfigEntry(path, runnerPath(name), func(cfg GavelConfig) bool {
		_, ok := cfg.Remote.Runners[name]
		return ok
	})
}

// HomeRunner reads remote.runners.<name> from ~/.gavel.yaml alone, without
// the repository's config; a missing file or runner is reported as not found.
func HomeRunner(name string) (RemoteRunner, bool, error) {
	path, err := HomeConfigPath()
	if err != nil {
		return RemoteRunner{}, false, err
	}
	cfg, _, err := readConfigFile(path)
	if err != nil {
		return RemoteRunner{}, false, err
	}
	runner, ok := cfg.Remote.Runners[name]
	return runner, ok, nil
}

func runnerPath(name string) []string { return []string{"remote", "runners", name} }
