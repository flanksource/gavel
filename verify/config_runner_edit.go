package verify

import (
	"fmt"
)

// UpsertTarget adds or replaces remote.targets.<name> in the gavel config at
// path, keeping every other line of the file byte-for-byte. A target that does
// not validate is refused before the file is read.
func UpsertTarget(path, name string, t RemoteTarget) error {
	if err := ValidateTargetName(name); err != nil {
		return err
	}
	if err := t.Validate(); err != nil {
		return fmt.Errorf("remote target %s: %w", name, err)
	}
	return upsertConfigEntry(path, targetPath(name), t, func(cfg GavelConfig) (RemoteTarget, bool) {
		got, ok := cfg.Remote.Targets[name]
		return got, ok
	})
}

// RemoveTarget deletes remote.targets.<name> from the gavel config at path,
// with the targets and remote keys it leaves empty. A target that is not set
// there is an error.
func RemoveTarget(path, name string) error {
	return removeConfigEntry(path, targetPath(name), func(cfg GavelConfig) bool {
		_, ok := cfg.Remote.Targets[name]
		return ok
	})
}

// ReadTarget reads remote.targets.<name> from the gavel config at path alone,
// without merging other layers; a missing file or target is not found.
func ReadTarget(path, name string) (RemoteTarget, bool, error) {
	cfg, _, err := readConfigFile(path)
	if err != nil {
		return RemoteTarget{}, false, err
	}
	t, ok := cfg.Remote.Targets[name]
	return t, ok, nil
}

// TargetYAML is the YAML block UpsertTarget writes for t into an empty file.
func TargetYAML(name string, t RemoteTarget) (string, error) {
	data, err := upsertYAMLEntry(nil, targetPath(name), t)
	return string(data), err
}

func targetPath(name string) []string { return []string{"remote", "targets", name} }
