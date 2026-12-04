package remote

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/pem"
	"errors"
	"net"
	"os"
	"path/filepath"
	"runtime"

	"github.com/flanksource/gavel/internal/safefs"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

// newAgentKey is an ed25519 key as ssh-agent holds it.
func newAgentKey() agent.AddedKey {
	_, private, err := ed25519.GenerateKey(rand.Reader)
	Expect(err).NotTo(HaveOccurred())
	return agent.AddedKey{PrivateKey: private}
}

// serveAgent serves keys on a fresh unix socket named by SSH_AUTH_SOCK.
func serveAgent(keys ...agent.AddedKey) {
	keyring := agent.NewKeyring()
	for _, key := range keys {
		Expect(keyring.Add(key)).To(Succeed())
	}
	// A short directory: a unix socket path is limited to ~104 bytes on darwin.
	dir, err := os.MkdirTemp("", "agent")
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(func() error { return safefs.SafeRemove(dir, safefs.RemoveContext{AllowedRoot: os.TempDir()}) })
	sock := filepath.Join(dir, "sock")
	listener, err := net.Listen("unix", sock)
	Expect(err).NotTo(HaveOccurred())
	DeferCleanup(listener.Close)
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go agent.ServeAgent(keyring, conn) //nolint:errcheck // the test agent ends with its connection
		}
	}()
	GinkgoT().Setenv("SSH_AUTH_SOCK", sock)
}

// writeEncryptedIdentity writes key as a passphrase-protected OpenSSH private key file.
func writeEncryptedIdentity(key agent.AddedKey) string {
	block, err := ssh.MarshalPrivateKeyWithPassphrase(key.PrivateKey, "me@laptop", []byte("correct horse"))
	Expect(err).NotTo(HaveOccurred())
	path := filepath.Join(GinkgoT().TempDir(), "id_ed25519")
	Expect(os.WriteFile(path, pem.EncodeToMemory(block), 0o600)).To(Succeed())
	return path
}

// authenticatesAs runs an in-process ssh handshake whose server accepts only want's public key.
func authenticatesAs(auth ssh.AuthMethod, want agent.AddedKey) error {
	wantKey, err := ssh.NewPublicKey(want.PrivateKey.(ed25519.PrivateKey).Public())
	Expect(err).NotTo(HaveOccurred())
	hostKey, err := ssh.NewSignerFromKey(newAgentKey().PrivateKey)
	Expect(err).NotTo(HaveOccurred())
	server := &ssh.ServerConfig{PublicKeyCallback: func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
		if string(key.Marshal()) != string(wantKey.Marshal()) {
			return nil, errors.New("not the identity's key")
		}
		return &ssh.Permissions{}, nil
	}}
	server.AddHostKey(hostKey)
	// A loopback socket, not net.Pipe: both ssh sides write their version banner before reading.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	Expect(err).NotTo(HaveOccurred())
	defer listener.Close()
	go func() {
		serverConn, err := listener.Accept()
		if err != nil {
			return
		}
		defer serverConn.Close()
		ssh.NewServerConn(serverConn, server) //nolint:errcheck // the client side reports the outcome
	}()
	clientConn, err := net.Dial("tcp", listener.Addr().String())
	Expect(err).NotTo(HaveOccurred())
	defer clientConn.Close()
	conn, _, _, err := ssh.NewClientConn(clientConn, "runner", &ssh.ClientConfig{User: "me", Auth: []ssh.AuthMethod{auth}, HostKeyCallback: ssh.InsecureIgnoreHostKey()})
	if err == nil {
		conn.Close()
	}
	return err
}

var _ = Describe("authMethod", func() {
	It("signs with the ssh-agent key matching a passphrase-protected identity", func() {
		decoy, identity := newAgentKey(), newAgentKey()
		serveAgent(decoy, identity)
		path := writeEncryptedIdentity(identity)

		auth, closeAuth, err := authMethod(path)
		Expect(err).NotTo(HaveOccurred())
		DeferCleanup(closeAuth)
		Expect(authenticatesAs(auth, identity)).To(Succeed())
	})

	It("names ssh-add when a passphrase-protected identity is not in ssh-agent", func() {
		serveAgent(newAgentKey())
		path := writeEncryptedIdentity(newAgentKey())

		_, _, err := authMethod(path)
		load := "ssh-add " + path
		if runtime.GOOS == "darwin" {
			load = "ssh-add --apple-use-keychain " + path
		}
		Expect(err).To(MatchError("identity " + path + " is passphrase-protected and not loaded in ssh-agent: run " + load))
	})
})
