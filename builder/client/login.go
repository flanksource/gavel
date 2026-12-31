package client

import (
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/ssh"
)

// NonceSize is the length of a Challenge's nonce, before its unpadded base64url encoding.
const NonceSize = 32

// LoginProof is what both signatures of a login are about. Host is the key that the side building the text
// trusts: a client must take it from its own known_hosts, never from the server's answer.
type LoginProof struct {
	Host, Key ssh.PublicKey
	Nonce     string
	Expires   time.Time
}

// HostText is what the builder's host key signs in a Challenge, so a client behind an Ingress, which sees
// another TLS certificate, still knows which builder it reached. Its first line differs from LoginText's, so
// neither signature can stand for the other.
func (p LoginProof) HostText() ([]byte, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	return fmt.Appendf(nil, "gavel-proxy builder API v1: challenge\nhost %s\nkey %s\nnonce %s\nexpires %s\n",
		ssh.FingerprintSHA256(p.Host), ssh.FingerprintSHA256(p.Key), p.Nonce, p.Expires.UTC().Format(time.RFC3339)), nil
}

// LoginText is what the user's SSH key signs in a Login. It names the API and the builder, so the signature
// opens neither an SSH session nor another builder.
func (p LoginProof) LoginText() ([]byte, error) {
	if err := p.validate(); err != nil {
		return nil, err
	}
	return fmt.Appendf(nil, "gavel-proxy builder API v1: login\nhost %s\nkey %s\nnonce %s\n",
		ssh.FingerprintSHA256(p.Host), ssh.FingerprintSHA256(p.Key), p.Nonce), nil
}

func (p LoginProof) validate() error {
	if p.Host == nil || p.Key == nil {
		return errors.New("a login needs the builder's host key and the user's key")
	}
	if nonce, err := base64.RawURLEncoding.DecodeString(p.Nonce); err != nil || len(nonce) != NonceSize {
		return fmt.Errorf("invalid login nonce %.80q", p.Nonce)
	}
	return nil
}
