package client

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"math/big"
	"net/http"
	"net/http/httptest"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	"golang.org/x/crypto/ssh"
)

var _ = Describe("builder TLS verification", func() {
	It("rejects an untrusted server during the transport handshake", func(ctx SpecContext) {
		server := httptest.NewTLSServer(nil)
		DeferCleanup(server.Close)
		transport := newTransport(APIOptions{Roots: x509.NewCertPool()}, hostKeys{}, "127.0.0.1")
		DeferCleanup(transport.CloseIdleConnections)
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
		Expect(err).NotTo(HaveOccurred())
		response, err := transport.RoundTrip(request)
		if response != nil {
			DeferCleanup(response.Body.Close)
		}
		Expect(err).To(MatchError(ErrHostKey))
	})

	It("requires a trusted chain and matching name for an ingress without the pinned key", func() {
		server := httptest.NewTLSServer(nil)
		DeferCleanup(server.Close)
		state := tls.ConnectionState{PeerCertificates: []*x509.Certificate{server.Certificate()}}
		roots := x509.NewCertPool()
		ingress := func(name string) error {
			return newTransport(APIOptions{Roots: roots}, hostKeys{}, name).TLSClientConfig.VerifyConnection(state)
		}
		Expect(ingress("127.0.0.1")).To(MatchError(ErrHostKey))
		roots.AddCert(server.Certificate())
		Expect(ingress("127.0.0.1")).To(Succeed())
		Expect(ingress("192.0.2.1")).To(MatchError(ErrHostKey))
	})

	It("rejects an expired certificate even for a known host key", func() {
		public, private, err := ed25519.GenerateKey(nil)
		Expect(err).NotTo(HaveOccurred())
		key, err := ssh.NewPublicKey(public)
		Expect(err).NotTo(HaveOccurred())
		host := hostKeys{keys: []ssh.PublicKey{key}}
		config := newTransport(APIOptions{}, host, "builder.example").TLSClientConfig
		verify := func(expires time.Time) error {
			template := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-2 * time.Hour), NotAfter: expires}
			der, err := x509.CreateCertificate(rand.Reader, template, template, public, private)
			Expect(err).NotTo(HaveOccurred())
			leaf, err := x509.ParseCertificate(der)
			Expect(err).NotTo(HaveOccurred())
			return config.VerifyConnection(tls.ConnectionState{PeerCertificates: []*x509.Certificate{leaf}})
		}
		Expect(verify(time.Now().Add(-time.Hour))).To(MatchError(ErrHostKey))
		Expect(verify(time.Now().Add(time.Hour))).To(Succeed())
	})
})
