package serve

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	gossh "golang.org/x/crypto/ssh"
)

// RunnerData is a runner's data dir. A --system runner's service runs as its
// service user, so the files `gavel ssh authorize` and `gavel ssh host-key`
// write there (as root) are handed to that user.
type RunnerData struct {
	Dir string
	// Owner is the --system service user; "" leaves files to the caller.
	Owner string
	own   ownership
}

// NewRunnerData resolves the data dir and service user as `gavel ssh install`
// does for the same --data-dir, --system and --user.
func NewRunnerData(dataDir string, system bool, owner string) (RunnerData, error) {
	dir, err := runnerDataDir(dataDir, system)
	if err != nil {
		return RunnerData{}, err
	}
	if !system {
		if owner != "" {
			return RunnerData{}, errors.New("--user only applies with --system")
		}
		return RunnerData{Dir: dir}, nil
	}
	if err := ensureSystemPlatform(); err != nil {
		return RunnerData{}, err
	}
	return RunnerData{Dir: dir, Owner: cmp.Or(owner, defaultUser), own: osOwnership}, nil
}

// AuthorizeKey adds key to the runner's authorized keys (see AuthorizeKey),
// returning the file's path and whether the key was added.
func (d RunnerData) AuthorizeKey(key gossh.PublicKey, source string, at time.Time) (string, bool, error) {
	path := filepath.Join(d.Dir, AuthorizedKeysFile)
	added, err := writeOwned(d, path, func() (bool, error) { return AuthorizeKey(path, key, source, at) })
	return path, added, err
}

// KeyAuthorized reports, without writing anything, whether the runner's
// authorized keys list key; a missing file lists none.
func (d RunnerData) KeyAuthorized(key gossh.PublicKey) (string, bool, error) {
	path := filepath.Join(d.Dir, AuthorizedKeysFile)
	keys, _, err := readAuthorizedKeys(path)
	if errors.Is(err, os.ErrNotExist) {
		return path, false, nil
	}
	if err != nil {
		return "", false, err
	}
	return path, containsKey(keys, key), nil
}

// ExistingHostPublicKey is the runner's host public key, or "" when it has
// none yet; unlike HostPublicKey it never generates one.
func (d RunnerData) ExistingHostPublicKey() (string, error) {
	path := filepath.Join(d.Dir, HostKeyFile)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read host key %s: %w", path, err)
	}
	signer, err := gossh.ParsePrivateKey(data)
	if err != nil {
		return "", fmt.Errorf("host key %s: %w", path, err)
	}
	return string(gossh.MarshalAuthorizedKey(signer.PublicKey())), nil
}

// HostPublicKey is the runner's host public key, generated when missing.
func (d RunnerData) HostPublicKey() (string, error) {
	path := filepath.Join(d.Dir, HostKeyFile)
	return writeOwned(d, path, func() (string, error) { return HostPublicKey(path) })
}

// writeOwned runs write and then, for a --system runner, chowns the data dir
// and path to the service user, creating that user first when missing.
func writeOwned[T any](d RunnerData, path string, write func() (T, error)) (T, error) {
	var zero T
	if d.Owner == "" {
		return write()
	}
	uid, gid, err := d.own.ensureUser(d.Owner, d.Dir)
	if err != nil {
		return zero, err
	}
	result, err := write()
	if err != nil {
		return zero, err
	}
	if err := d.own.chownAll(uid, gid, d.Dir, path); err != nil {
		return zero, err
	}
	return result, nil
}
