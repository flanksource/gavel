package admission

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	admissionregistrationv1 "k8s.io/api/admissionregistration/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

var _ = Describe("Webhook certificates", func() {
	const namespace, service = "gavel", "gavel-workspace-webhook"
	ctx := context.Background()
	start := time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
	var client *fake.Clientset
	var certs *Certificates
	var now time.Time

	BeforeEach(func() {
		now = start
		client = fake.NewClientset(&admissionregistrationv1.MutatingWebhookConfiguration{
			ObjectMeta: metav1.ObjectMeta{Name: "gavel-workspace"},
			Webhooks:   []admissionregistrationv1.MutatingWebhook{{Name: "pods.workspace.gavel.dev"}},
		})
		certs = &Certificates{Client: client, Namespace: namespace, Secret: "gavel-workspace-webhook-tls", Service: service, Webhook: "gavel-workspace"}
		certs.now = func() time.Time { return now }
	})

	caBundle := func() []byte {
		config, err := client.AdmissionregistrationV1().MutatingWebhookConfigurations().Get(ctx, "gavel-workspace", metav1.GetOptions{})
		Expect(err).NotTo(HaveOccurred())
		return config.Webhooks[0].ClientConfig.CABundle
	}
	// verified is the serving certificate, checked against the caBundle for the Service's name at now.
	verified := func() *x509.Certificate {
		served, err := certs.GetCertificate(nil)
		Expect(err).NotTo(HaveOccurred())
		leaf, err := x509.ParseCertificate(served.Certificate[0])
		Expect(err).NotTo(HaveOccurred())
		roots := x509.NewCertPool()
		Expect(roots.AppendCertsFromPEM(caBundle())).To(BeTrue())
		_, err = leaf.Verify(x509.VerifyOptions{Roots: roots, DNSName: service + "." + namespace + ".svc", CurrentTime: now})
		Expect(err).NotTo(HaveOccurred())
		return leaf
	}
	bundleSize := func() int {
		count := 0
		for block, rest := pem.Decode(caBundle()); block != nil; block, rest = pem.Decode(rest) {
			count++
		}
		return count
	}

	It("issues a certificate the patched caBundle trusts, and reuses it until it is due", func() {
		Expect(certs.Refresh(ctx)).To(Succeed())
		first := verified()
		now = start.Add(300 * 24 * time.Hour)
		Expect(certs.Refresh(ctx)).To(Succeed())
		Expect(verified().SerialNumber).To(Equal(first.SerialNumber))

		restarted := &Certificates{Client: client, Namespace: namespace, Secret: certs.Secret, Service: service, Webhook: "gavel-workspace", now: certs.now}
		Expect(restarted.Refresh(ctx)).To(Succeed())
		served, err := restarted.GetCertificate(nil)
		Expect(err).NotTo(HaveOccurred())
		Expect(served.Certificate[0]).To(Equal(first.Raw), "a restarted serve keeps the Secret's certificate")
	})

	It("renews the certificate within 30 days of expiry, and the CA within a year, keeping the old CA trusted", func() {
		Expect(certs.Refresh(ctx)).To(Succeed())
		first := verified()
		bundle := caBundle()
		now = first.NotAfter.Add(-29 * 24 * time.Hour)
		Expect(certs.Refresh(ctx)).To(Succeed())
		Expect(verified().SerialNumber).NotTo(Equal(first.SerialNumber))
		Expect(caBundle()).To(Equal(bundle), "the same CA signs the renewed certificate")

		now = start.Add(caLifetime - caRenewBefore + time.Hour)
		Expect(certs.Refresh(ctx)).To(Succeed())
		verified()
		Expect(bundleSize()).To(Equal(2), "the new CA, and the old one while it is valid")
	})

	It("fails when the webhook configuration it must patch is missing", func() {
		certs.Webhook = "missing"
		Expect(certs.Refresh(ctx)).To(MatchError(ContainSubstring("read MutatingWebhookConfiguration missing")))
	})
})
