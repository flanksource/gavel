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
	handshake := func(ctx SpecContext, transport *http.Transport, server *httptest.Server) error {
		GinkgoHelper()
		DeferCleanup(transport.CloseIdleConnections)
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
		Expect(err).NotTo(HaveOccurred())
		response, err := (&api{transport: transport}).exchange(request)
		if response != nil {
			DeferCleanup(response.Body.Close)
		}
		return err
	}

	It("rejects a direct server with another key during the transport handshake", func(ctx SpecContext) {
		server := httptest.NewTLSServer(nil)
		DeferCleanup(server.Close)
		public, _, err := ed25519.GenerateKey(nil)
		Expect(err).NotTo(HaveOccurred())
		key, err := ssh.NewPublicKey(public)
		Expect(err).NotTo(HaveOccurred())
		host := hostKeys{address: "127.0.0.1:22", keys: []ssh.PublicKey{key}}
		Expect(handshake(ctx, newTransport(APIOptions{}, host, "127.0.0.1"), server)).To(MatchError(ErrHostKey))
	})

	It("requires a trusted chain and matching name for an ingress even when its key is pinned", func(ctx SpecContext) {
		server := httptest.NewTLSServer(nil)
		DeferCleanup(server.Close)
		key, err := ssh.NewPublicKey(server.Certificate().PublicKey)
		Expect(err).NotTo(HaveOccurred())
		host := hostKeys{address: "127.0.0.1:22", keys: []ssh.PublicKey{key}}
		ingress := func(name string, roots *x509.CertPool) error {
			transport := newTransport(APIOptions{Roots: roots}, host, name)
			transport.TLSClientConfig.ServerName = name
			return handshake(ctx, transport, server)
		}
		Expect(ingress("127.0.0.1", nil)).To(Succeed())
		Expect(ingress("ingress.example", nil)).To(MatchError(ErrHostKey))
		roots := x509.NewCertPool()
		Expect(ingress("127.0.0.1", roots)).To(MatchError(ErrHostKey))
		roots.AddCert(server.Certificate())
		Expect(ingress("127.0.0.1", roots)).To(Succeed())
		Expect(ingress("192.0.2.1", roots)).To(MatchError(ErrHostKey))
	})

	It("rejects an expired certificate even for a known host key", func() {
		public, private, err := ed25519.GenerateKey(nil)
		Expect(err).NotTo(HaveOccurred())
		key, err := ssh.NewPublicKey(public)
		Expect(err).NotTo(HaveOccurred())
		host := hostKeys{address: "builder.example:22", keys: []ssh.PublicKey{key}}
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
