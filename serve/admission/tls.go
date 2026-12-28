package admission

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"slices"
	"sync/atomic"
	"time"

	"github.com/flanksource/commons/logger"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

const (
	caLifetime      = 10 * 365 * 24 * time.Hour
	caRenewBefore   = 365 * 24 * time.Hour
	certLifetime    = 365 * 24 * time.Hour
	certRenewBefore = 30 * 24 * time.Hour
	// rotateEvery is how often a running serve checks whether its certificate needs renewing.
	rotateEvery = 12 * time.Hour

	secretCA, secretCAKey, secretCert, secretKey = "ca.crt", "ca.key", "tls.crt", "tls.key"
)

// Certificates keeps the webhook's serving certificate in a Secret, signed by a CA the Secret
// also holds, renews either before it expires, and keeps the MutatingWebhookConfiguration's
// caBundle trusting the CA, so the webhook needs no cert-manager.
type Certificates struct {
	Client kubernetes.Interface
	// Namespace and Secret hold the CA and serving certificate.
	Namespace, Secret string
	// Service is the webhook's Service in Namespace, which the certificate names.
	Service string
	// Webhook is the MutatingWebhookConfiguration whose caBundle trusts the CA.
	Webhook string

	current atomic.Pointer[tls.Certificate]
	now     func() time.Time
}

// Start loads or issues the certificate, patches the caBundle, and renews both every
// rotateEvery until ctx ends.
func (c *Certificates) Start(ctx context.Context) error {
	if c.Client == nil || c.Namespace == "" || c.Secret == "" || c.Service == "" || c.Webhook == "" {
		return errors.New("webhook certificates need a client, namespace, secret, service and webhook configuration")
	}
	if err := c.Refresh(ctx); err != nil {
		return err
	}
	go func() {
		t := time.NewTicker(rotateEvery)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if err := c.Refresh(ctx); err != nil && ctx.Err() == nil {
					logger.Warnf("renew the workspace webhook's certificate: %v", err)
				}
			}
		}
	}()
	return nil
}

// GetCertificate serves the current certificate, for tls.Config.
func (c *Certificates) GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	if cert := c.current.Load(); cert != nil {
		return cert, nil
	}
	return nil, errors.New("the workspace webhook has no certificate yet")
}

// Refresh renews what is due in the Secret, serves its certificate and patches the caBundle.
func (c *Certificates) Refresh(ctx context.Context) error {
	data, err := c.ensureSecret(ctx)
	if err != nil {
		return err
	}
	cert, err := tls.X509KeyPair(data[secretCert], data[secretKey])
	if err != nil {
		return fmt.Errorf("load the workspace webhook certificate from %s/%s: %w", c.Namespace, c.Secret, err)
	}
	c.current.Store(&cert)
	return c.patchCABundle(ctx, data[secretCA])
}

func (c *Certificates) clock() time.Time {
	if c.now != nil {
		return c.now()
	}
	return time.Now()
}

// ensureSecret returns the Secret's data, created or renewed as needed. A replica that loses a
// race to write it uses the winner's.
func (c *Certificates) ensureSecret(ctx context.Context) (map[string][]byte, error) {
	secrets := c.Client.CoreV1().Secrets(c.Namespace)
	secret, err := secrets.Get(ctx, c.Secret, metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		data, err := c.renew(nil)
		if err != nil {
			return nil, err
		}
		secret = &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: c.Secret, Namespace: c.Namespace}, Type: corev1.SecretTypeOpaque, Data: data}
		if _, err = secrets.Create(ctx, secret, metav1.CreateOptions{}); apierrors.IsAlreadyExists(err) {
			return c.reread(ctx)
		}
		if err != nil {
			return nil, fmt.Errorf("create secret %s/%s: %w", c.Namespace, c.Secret, err)
		}
		return data, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read secret %s/%s: %w", c.Namespace, c.Secret, err)
	}
	data, err := c.renew(secret.Data)
	if err != nil || bytes.Equal(data[secretCert], secret.Data[secretCert]) {
		return data, err
	}
	secret.Data = data
	if _, err = secrets.Update(ctx, secret, metav1.UpdateOptions{}); apierrors.IsConflict(err) {
		return c.reread(ctx)
	}
	if err != nil {
		return nil, fmt.Errorf("update secret %s/%s: %w", c.Namespace, c.Secret, err)
	}
	logger.Infof("renewed the workspace webhook certificate in %s/%s", c.Namespace, c.Secret)
	return data, nil
}

func (c *Certificates) reread(ctx context.Context) (map[string][]byte, error) {
	secret, err := c.Client.CoreV1().Secrets(c.Namespace).Get(ctx, c.Secret, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("read secret %s/%s another replica wrote: %w", c.Namespace, c.Secret, err)
	}
	return secret.Data, nil
}

// renew returns data with a CA and serving certificate valid well past now: data itself when
// nothing is due. A renewed CA's bundle keeps the old CA while it is valid, so callers holding
// the old bundle still trust the new certificate's predecessor.
func (c *Certificates) renew(data map[string][]byte) (map[string][]byte, error) {
	now := c.clock()
	ca, caKey, err := parseKeyPair(data[secretCA], data[secretCAKey])
	bundle := data[secretCA]
	if err != nil || now.Add(caRenewBefore).After(ca.NotAfter) {
		if ca, caKey, err = issue(now, caLifetime, nil, nil, c.Service); err != nil {
			return nil, err
		}
		bundle = append(encodeCert(ca), stillValid(data[secretCA], now)...)
		data = map[string][]byte{secretCA: bundle, secretCAKey: encodeKey(caKey)}
	}
	cert, _, err := parseKeyPair(data[secretCert], data[secretKey])
	if err == nil && now.Add(certRenewBefore).Before(cert.NotAfter) && cert.CheckSignatureFrom(ca) == nil && slices.Equal(cert.DNSNames, c.dnsNames()) {
		return data, nil
	}
	cert, key, err := issue(now, certLifetime, ca, caKey, c.dnsNames()...)
	if err != nil {
		return nil, err
	}
	return map[string][]byte{secretCA: bundle, secretCAKey: data[secretCAKey], secretCert: encodeCert(cert), secretKey: encodeKey(key)}, nil
}

func (c *Certificates) dnsNames() []string {
	svc := c.Service + "." + c.Namespace + ".svc"
	return []string{svc, svc + ".cluster.local"}
}

// patchCABundle sets every webhook of the configuration to trust bundle.
func (c *Certificates) patchCABundle(ctx context.Context, bundle []byte) error {
	configs := c.Client.AdmissionregistrationV1().MutatingWebhookConfigurations()
	config, err := configs.Get(ctx, c.Webhook, metav1.GetOptions{})
	if err != nil {
		return fmt.Errorf("read MutatingWebhookConfiguration %s: %w", c.Webhook, err)
	}
	if len(config.Webhooks) == 0 {
		return fmt.Errorf("MutatingWebhookConfiguration %s has no webhooks to trust the CA", c.Webhook)
	}
	changed := false
	for i := range config.Webhooks {
		if !bytes.Equal(config.Webhooks[i].ClientConfig.CABundle, bundle) {
			config.Webhooks[i].ClientConfig.CABundle, changed = bundle, true
		}
	}
	if !changed {
		return nil
	}
	if _, err := configs.Update(ctx, config, metav1.UpdateOptions{}); err != nil {
		return fmt.Errorf("set the caBundle of MutatingWebhookConfiguration %s: %w", c.Webhook, err)
	}
	return nil
}

// issue creates a certificate valid from now for lifetime: a self-signed CA without a parent,
// else a serving certificate for names signed by parent.
func issue(now time.Time, lifetime time.Duration, parent *x509.Certificate, parentKey *ecdsa.PrivateKey, names ...string) (*x509.Certificate, *ecdsa.PrivateKey, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 127))
	if err != nil {
		return nil, nil, err
	}
	template := &x509.Certificate{
		SerialNumber: serial, NotBefore: now.Add(-time.Minute), NotAfter: now.Add(lifetime),
		Subject: pkix.Name{CommonName: names[0]}, KeyUsage: x509.KeyUsageDigitalSignature,
	}
	if parent == nil {
		template.Subject.CommonName = "gavel workspace webhook CA"
		template.IsCA, template.BasicConstraintsValid = true, true
		template.KeyUsage |= x509.KeyUsageCertSign
		parent, parentKey = template, key
	} else {
		template.DNSNames, template.ExtKeyUsage = names, []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}
	}
	der, err := x509.CreateCertificate(rand.Reader, template, parent, &key.PublicKey, parentKey)
	if err != nil {
		return nil, nil, fmt.Errorf("issue the workspace webhook certificate: %w", err)
	}
	cert, err := x509.ParseCertificate(der)
	return cert, key, err
}

// parseKeyPair reads the first certificate of certPEM and its EC key.
func parseKeyPair(certPEM, keyPEM []byte) (*x509.Certificate, *ecdsa.PrivateKey, error) {
	certBlock, _ := pem.Decode(certPEM)
	keyBlock, _ := pem.Decode(keyPEM)
	if certBlock == nil || keyBlock == nil {
		return nil, nil, errors.New("missing certificate or key")
	}
	cert, err := x509.ParseCertificate(certBlock.Bytes)
	if err != nil {
		return nil, nil, err
	}
	key, err := x509.ParseECPrivateKey(keyBlock.Bytes)
	return cert, key, err
}

// stillValid is the certificates of bundle that are valid at now.
func stillValid(bundle []byte, now time.Time) []byte {
	var kept []byte
	for block, rest := pem.Decode(bundle); block != nil; block, rest = pem.Decode(rest) {
		if cert, err := x509.ParseCertificate(block.Bytes); err == nil && now.Before(cert.NotAfter) {
			kept = append(kept, pem.EncodeToMemory(block)...)
		}
	}
	return kept
}

func encodeCert(cert *x509.Certificate) []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw})
}

func encodeKey(key *ecdsa.PrivateKey) []byte {
	der, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		panic(fmt.Sprintf("marshal a freshly generated P-256 key: %v", err))
	}
	return pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der})
}
