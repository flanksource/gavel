package client

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"os"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

var (
	errNoAgent = errors.New("no SSH key to log in with: set the runner's identity, or start an SSH agent")
	errNoKeys  = errors.New("the SSH agent has no keys: load one with ssh-add, or set the runner's identity")
)

// signers are the user's keys in the order to try them. They work until release or the end of ctx.
func (o SSHOptions) signers(ctx context.Context) (keys []ssh.Signer, release func(), err error) {
	if o.Identity == "" {
		return o.agentKeys(ctx)
	}
	key, err := readIdentity(o.Identity)
	var locked *lockedIdentity
	if errors.As(err, &locked) {
		return o.unlocked(ctx, locked)
	}
	return []ssh.Signer{key}, func() {}, err
}

// unlocked is the key of an identity that has a passphrase, as the SSH agent holds it. No other key takes its place.
func (o SSHOptions) unlocked(ctx context.Context, locked *lockedIdentity) ([]ssh.Signer, func(), error) {
	keys, release, err := o.agentKeys(ctx)
	if errors.Is(err, errNoAgent) || errors.Is(err, errNoKeys) {
		return nil, nil, locked
	}
	if err != nil {
		return nil, nil, fmt.Errorf("%w (%w)", locked, err)
	}
	for _, key := range keys {
		if bytes.Equal(key.PublicKey().Marshal(), locked.public.Marshal()) {
			return []ssh.Signer{key}, release, nil
		}
	}
	release()
	return nil, nil, locked
}

func (o SSHOptions) agentKeys(ctx context.Context) (keys []ssh.Signer, release func(), err error) {
	socket := o.AgentSocket
	if socket == "" {
		socket = os.Getenv("SSH_AUTH_SOCK")
	}
	if socket == "" {
		return nil, nil, errNoAgent
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "unix", socket)
	if err != nil {
		return nil, nil, fmt.Errorf("connect to the SSH agent: %w", err)
	}
	// An agent can wait for its user, who may have to touch a key.
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	release = func() { stop(); conn.Close() }
	if keys, err = agent.NewClient(conn).Signers(); err == nil && len(keys) == 0 {
		err = errNoKeys
	}
	if err != nil {
		release()
		return nil, nil, fmt.Errorf("list the SSH agent's keys: %w", err)
	}
	return keys, release, nil
}

// lockedIdentity is a private key that only the SSH agent can use, because nobody is asked for its passphrase.
type lockedIdentity struct {
	path   string
	public ssh.PublicKey
}

func (l *lockedIdentity) Error() string {
	return fmt.Sprintf("the runner's identity %s has a passphrase, and the SSH agent does not have its key %s: load it with ssh-add %s",
		l.path, ssh.FingerprintSHA256(l.public), l.path)
}

// newLockedIdentity gets the public key from the private key's file, or from the one beside it for the older formats
// that hide it.
func newLockedIdentity(path string, public ssh.PublicKey) error {
	if public == nil {
		data, err := os.ReadFile(path + ".pub")
		if err != nil {
			return fmt.Errorf("the runner's identity %s has a passphrase, and its public key is not known: %w", path, err)
		}
		if public, _, _, _, err = ssh.ParseAuthorizedKey(data); err != nil {
			return fmt.Errorf("the runner's identity %s has a passphrase, and its public key in %s.pub is unreadable: %w", path, path, err)
		}
	}
	return &lockedIdentity{path: path, public: public}
}

func readIdentity(file string) (ssh.Signer, error) {
	path, err := home(file)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read the runner's identity: %w", err)
	}
	key, err := ssh.ParsePrivateKey(data)
	var locked *ssh.PassphraseMissingError
	if errors.As(err, &locked) {
		return nil, newLockedIdentity(path, locked.PublicKey)
	}
	if err != nil {
		return nil, fmt.Errorf("the runner's identity %s: %w", path, err)
	}
	return key, nil
}

// sign makes the signature of a login. Builders refuse RSA with SHA-1, which is what Sign would use.
func sign(key ssh.Signer, text []byte) ([]byte, error) {
	if key.PublicKey().Type() != ssh.KeyAlgoRSA {
		signature, err := key.Sign(rand.Reader, text)
		if err != nil {
			return nil, err
		}
		return ssh.Marshal(signature), nil
	}
	rsa, ok := key.(ssh.AlgorithmSigner)
	if !ok {
		return nil, errors.New("this RSA key cannot sign with SHA-2")
	}
	signature, err := rsa.SignWithAlgorithm(rand.Reader, text, ssh.KeyAlgoRSASHA512)
	if err != nil {
		return nil, err
	}
	if signature.Format != ssh.KeyAlgoRSASHA512 {
		return nil, fmt.Errorf("the SSH agent signed with %.60q, not %s", signature.Format, ssh.KeyAlgoRSASHA512)
	}
	return ssh.Marshal(signature), nil
}
