package serve

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/sshkeys"
	"github.com/gliderlabs/ssh"
	gossh "golang.org/x/crypto/ssh"
)

// AuthorizedKeysFile is the allowlist's name in a runner's data dir.
const AuthorizedKeysFile = "authorized_keys"

// HostKeyFile is the host key's name in a runner's data dir.
const HostKeyFile = "ssh_host_key"

// errNoKeyPolicy is a local server started without saying which keys may connect.
var errNoKeyPolicy = errors.New("a local gavel ssh serve runs pushed code, so it needs --authorized-keys <file> " +
	"(add keys with `gavel ssh authorize <pubkey-file>`) or, for a trusted network only, --insecure-accept-any-key")

// localKeyHandler is a local server's key policy: the authorized keys file,
// re-read on every connection, or any key when insecure is set.
func localKeyHandler(path string, insecure bool) (ssh.PublicKeyHandler, error) {
	switch {
	case path != "" && insecure:
		return nil, errors.New("--authorized-keys and --insecure-accept-any-key are mutually exclusive")
	case insecure:
		logger.Warnf("--insecure-accept-any-key: any SSH key may push and run code on this runner")
		return func(ssh.Context, ssh.PublicKey) bool { return true }, nil
	case path == "":
		return nil, errNoKeyPolicy
	}
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("authorized keys: %w (create it with `gavel ssh authorize <pubkey-file>`)", err)
	}
	return func(ctx ssh.Context, key ssh.PublicKey) bool {
		return keyAuthorized(path, key, ctx.RemoteAddr().String())
	}, nil
}

func keyAuthorized(path string, key ssh.PublicKey, from string) bool {
	keys, problems, err := readAuthorizedKeys(path)
	for _, problem := range problems {
		logger.Warnf("skipping %v", problem)
	}
	if err != nil {
		logger.Warnf("rejecting %s from %s: %v", gossh.FingerprintSHA256(key), from, err)
		return false
	}
	if containsKey(keys, key) {
		return true
	}
	logger.Infof("rejecting %s from %s: not in %s", gossh.FingerprintSHA256(key), from, path)
	return false
}

// readAuthorizedKeys parses an authorized_keys file, skipping blank and '#'
// lines. A line that is not a strong key is a problem naming path:line, and
// is skipped.
func readAuthorizedKeys(path string) (keys []gossh.PublicKey, problems []error, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("read authorized keys: %w", err)
	}
	scanner := bufio.NewScanner(bytes.NewReader(data))
	for n := 1; scanner.Scan(); n++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, err := sshkeys.Parse(line)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s:%d: %w", path, n, err))
			continue
		}
		keys = append(keys, key)
	}
	if err := scanner.Err(); err != nil {
		return nil, problems, fmt.Errorf("read authorized keys %s: %w", path, err)
	}
	return keys, problems, nil
}

func containsKey(keys []gossh.PublicKey, key gossh.PublicKey) bool {
	for _, k := range keys {
		if bytes.Equal(k.Marshal(), key.Marshal()) {
			return true
		}
	}
	return false
}

// ParseAuthorizeInput reads the one public key `gavel ssh authorize` adds,
// returning it with its comment.
func ParseAuthorizeInput(data []byte) (gossh.PublicKey, string, error) {
	var lines []string
	for _, line := range strings.Split(string(data), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			lines = append(lines, line)
		}
	}
	if len(lines) != 1 {
		return nil, "", fmt.Errorf("want exactly one public key line, got %d", len(lines))
	}
	key, err := sshkeys.Parse(lines[0])
	if err != nil {
		return nil, "", err
	}
	_, comment, _, _, err := gossh.ParseAuthorizedKey([]byte(lines[0]))
	if err != nil {
		return nil, "", fmt.Errorf("parse public key comment: %w", err)
	}
	return key, comment, nil
}

// AuthorizeKey appends key to the authorized keys file at path, commented
// `gavel remote add <source> <at>`, unless the file already lists it. The
// file is created 0600 in a 0700 directory. It reports whether it appended.
func AuthorizeKey(path string, key gossh.PublicKey, source string, at time.Time) (bool, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return false, fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}
	keys, problems, err := readAuthorizedKeys(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	for _, problem := range problems {
		logger.Warnf("skipping %v", problem)
	}
	if containsKey(keys, key) {
		return false, nil
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return false, fmt.Errorf("open authorized keys: %w", err)
	}
	line := fmt.Sprintf("%s gavel remote add %s %s\n", strings.TrimSpace(string(gossh.MarshalAuthorizedKey(key))), source, at.Format(time.RFC3339))
	_, writeErr := file.WriteString(line)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return false, fmt.Errorf("write authorized keys %s: %w", path, err)
	}
	return true, nil
}

// HostPublicKey is the authorized_keys-format public key of the host key at
// path, generating the key when it is missing.
func HostPublicKey(path string) (string, error) {
	signer, err := LoadOrGenerateHostKey(path)
	if err != nil {
		return "", fmt.Errorf("host key %s: %w", path, err)
	}
	return string(gossh.MarshalAuthorizedKey(signer.PublicKey())), nil
}
