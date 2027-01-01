package client

import (
	"crypto/ed25519"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"slices"
	"strings"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// hostKeys are what known_hosts has for the builder's SSH listener. Over either transport, they alone decide
// whether a server is the builder.
type hostKeys struct {
	address, files string
	keys           []ssh.PublicKey
}

func loadHostKeys(options SSHOptions, address string) (hostKeys, error) {
	files := options.KnownHosts
	if len(files) == 0 {
		files = []string{"~/.ssh/known_hosts"}
	}
	paths := make([]string, len(files))
	for i, file := range files {
		var err error
		if paths[i], err = home(file); err != nil {
			return hostKeys{}, err
		}
	}
	h := hostKeys{address: address, files: strings.Join(paths, " or ")}
	check, err := knownhosts.New(paths...)
	if err != nil {
		return h, fmt.Errorf("read the builder's host key: %w", err)
	}
	// The package only tells the keys of a host when it is asked about another one.
	other, err := ssh.NewPublicKey(make(ed25519.PublicKey, ed25519.PublicKeySize))
	if err != nil {
		return h, err
	}
	var mismatch *knownhosts.KeyError
	if err := check(address, &net.TCPAddr{}, other); !errors.As(err, &mismatch) {
		return h, fmt.Errorf("look up %s in %s: %w", address, h.files, err)
	}
	for _, known := range mismatch.Want {
		// It can also be listed as revoked.
		if check(address, &net.TCPAddr{}, known.Key) == nil {
			h.keys = append(h.keys, known.Key)
		}
	}
	if len(h.keys) == 0 {
		return h, fmt.Errorf("%w: %s has no host key for %s, add the runner again with gavel remote add", ErrHostKey, h.files, address)
	}
	return h, nil
}

func (h hostKeys) known(key ssh.PublicKey) bool {
	return slices.ContainsFunc(h.keys, func(known ssh.PublicKey) bool { return string(known.Marshal()) == string(key.Marshal()) })
}

// differs is the error for a server that is not the builder.
func (h hostKeys) differs(server, problem string) error {
	return fmt.Errorf("%w: %s %s, and %s has %s for %s. If the builder was reinstalled, remove that line and add the runner again with gavel remote add",
		ErrHostKey, server, problem, h.files, h.fingerprints(), h.address)
}

func (h hostKeys) fingerprints() string {
	names := make([]string, len(h.keys))
	for i, key := range h.keys {
		names[i] = ssh.FingerprintSHA256(key)
	}
	return strings.Join(names, ", ")
}

// callback checks the listener's key.
func (h hostKeys) callback(_ string, _ net.Addr, key ssh.PublicKey) error {
	if !h.known(key) {
		return h.differs(h.address, "has the host key "+ssh.FingerprintSHA256(key))
	}
	return nil
}

// algorithms makes a listener with several host keys use one that is known.
func (h hostKeys) algorithms() []string {
	var names []string
	for _, key := range h.keys {
		if key.Type() == ssh.KeyAlgoRSA {
			names = append(names, ssh.KeyAlgoRSASHA512, ssh.KeyAlgoRSASHA256)
			continue
		}
		names = append(names, key.Type())
	}
	return names
}

// verifyTLS accepts a certificate for the builder's own host key, and otherwise only one that is valid for host, as
// an Ingress has. The login then proves which builder is behind it.
func (h hostKeys) verifyTLS(state tls.ConnectionState, host string, roots *x509.CertPool) error {
	if len(state.PeerCertificates) == 0 {
		return h.differs(host, "sent no TLS certificate")
	}
	leaf := state.PeerCertificates[0]
	if key, err := ssh.NewPublicKey(leaf.PublicKey); err == nil && h.known(key) {
		pinned := x509.NewCertPool()
		pinned.AddCert(leaf)
		if _, err := leaf.Verify(x509.VerifyOptions{Roots: pinned}); err != nil {
			return h.differs(host, fmt.Sprintf("has an invalid pinned certificate (%v)", err))
		}
		return nil
	}
	// crypto/tls leaves the server's name empty when it is an IP address, and x509 would then check no name at all.
	if state.ServerName != "" {
		host = state.ServerName
	}
	options := x509.VerifyOptions{DNSName: host, Roots: roots, Intermediates: x509.NewCertPool()}
	for _, certificate := range state.PeerCertificates[1:] {
		options.Intermediates.AddCert(certificate)
	}
	if _, err := leaf.Verify(options); err != nil {
		return h.differs(host, fmt.Sprintf("has a certificate that is neither for the builder's host key nor a valid one (%v)", err))
	}
	return nil
}

// verifyChallenge returns the known key that signed the challenge for the user's key.
func (h hostKeys) verifyChallenge(challenge Challenge, user ssh.PublicKey) (ssh.PublicKey, error) {
	var signature ssh.Signature
	if err := ssh.Unmarshal(challenge.HostSignature, &signature); err != nil {
		return nil, h.differs(h.address, "sent a login challenge without a signature")
	}
	for _, key := range h.keys {
		text, err := LoginProof{Host: key, Key: user, Nonce: challenge.Nonce, Expires: challenge.Expires}.HostText()
		if err != nil {
			return nil, err
		}
		if key.Verify(text, &signature) == nil {
			return key, nil
		}
	}
	return nil, h.differs(h.address, "sent a login challenge that another key signed")
}
