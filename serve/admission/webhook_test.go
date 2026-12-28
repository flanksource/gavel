package admission

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gstruct"
	admissionv1 "k8s.io/api/admission/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
)

type fakeCatalog struct {
	repos map[string]Repository // "<org>/<repo>"
	runs  map[uuid.UUID]RunSource
	orgs  map[uuid.UUID]bool
}

func (c fakeCatalog) Repository(_ context.Context, org uuid.UUID, name string) (Repository, error) {
	if !c.orgs[org] {
		return Repository{}, ErrUnknownOrg
	}
	repo, ok := c.repos[org.String()+"/"+name]
	if !ok {
		return Repository{}, ErrUnknownRepository
	}
	return repo, nil
}

func (c fakeCatalog) Run(_ context.Context, org, run uuid.UUID) (RunSource, error) {
	source, ok := c.runs[run]
	if !ok || !c.orgs[org] {
		return RunSource{}, ErrUnknownRun
	}
	return source, nil
}

type fakeNamespaces map[string]string

func (n fakeNamespaces) OrgLabel(_ context.Context, namespace string) (string, error) {
	labels, ok := n[namespace]
	if !ok {
		return "", errors.New("namespace not found")
	}
	return labels, nil
}

var _ = Describe("The workspace webhook", func() {
	const issuer, audience = "https://gavel.example.com", "gavel-proxy"
	now := time.Date(2026, time.March, 1, 12, 0, 0, 0, time.UTC)
	widget := Repository{Name: "acme/widget", DefaultBranch: "main"}
	var public ed25519.PublicKey
	var catalog fakeCatalog
	var webhook *Webhook

	BeforeEach(func() {
		var private ed25519.PrivateKey
		var err error
		public, private, err = ed25519.GenerateKey(rand.Reader)
		Expect(err).NotTo(HaveOccurred())
		catalog = fakeCatalog{
			orgs:  map[uuid.UUID]bool{testOrg: true},
			repos: map[string]Repository{testOrg.String() + "/acme/widget": widget},
			runs:  map[uuid.UUID]RunSource{testRun: {Repository: widget, Kind: "test", Ref: "refs/heads/main", SHA: testSHA}},
		}
		webhook, err = New(Config{
			Signer:       Signer{Issuer: issuer, Audience: audience, Key: private, RunTokenKey: []byte("run-token-key")},
			Catalog:      &catalog,
			Namespaces:   fakeNamespaces{"ci": testOrg.String(), "unlabelled": "", "stranger": uuid.NewString(), "gavel-sandbox": ""},
			JobNamespace: "gavel-sandbox", PrepareImage: testPrepareImage,
		})
		Expect(err).NotTo(HaveOccurred())
		webhook.now = func() time.Time { return now }
	})

	review := func(pod *corev1.Pod) *admissionv1.AdmissionResponse {
		raw, err := json.Marshal(pod)
		Expect(err).NotTo(HaveOccurred())
		body, err := json.Marshal(admissionv1.AdmissionReview{
			TypeMeta: metav1.TypeMeta{APIVersion: "admission.k8s.io/v1", Kind: "AdmissionReview"},
			Request: &admissionv1.AdmissionRequest{
				UID: types.UID("review-1"), Kind: metav1.GroupVersionKind{Version: "v1", Kind: "Pod"},
				Operation: admissionv1.Create, Namespace: pod.Namespace, Object: runtime.RawExtension{Raw: raw},
			},
		})
		Expect(err).NotTo(HaveOccurred())
		rec := httptest.NewRecorder()
		webhook.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, Path, bytes.NewReader(body)))
		Expect(rec.Code).To(Equal(http.StatusOK), rec.Body.String())
		var out admissionv1.AdmissionReview
		Expect(json.Unmarshal(rec.Body.Bytes(), &out)).To(Succeed())
		Expect(out.APIVersion).To(Equal("admission.k8s.io/v1"))
		Expect(out.Kind).To(Equal("AdmissionReview"))
		Expect(out.Response.UID).To(Equal(types.UID("review-1")))
		return out.Response
	}

	// grants are the claims of the workspace and cache grants the response's patch carries.
	grants := func(response *admissionv1.AdmissionResponse) map[string]jwt.MapClaims {
		Expect(response.Allowed).To(BeTrue(), "%+v", response.Result)
		Expect(*response.PatchType).To(Equal(admissionv1.PatchTypeJSONPatch))
		var ops []struct {
			Path  string          `json:"path"`
			Value json.RawMessage `json:"value"`
		}
		Expect(json.Unmarshal(response.Patch, &ops)).To(Succeed())
		claims := map[string]jwt.MapClaims{}
		for _, op := range ops {
			if !strings.HasPrefix(op.Path, "/spec/volumes") {
				continue
			}
			var volumes []corev1.Volume
			if json.Unmarshal(op.Value, &volumes) != nil {
				var volume corev1.Volume
				Expect(json.Unmarshal(op.Value, &volume)).To(Succeed())
				volumes = []corev1.Volume{volume}
			}
			for _, volume := range volumes {
				if volume.CSI == nil {
					continue
				}
				Expect(volume.CSI.Driver).To(Equal("workspace.gavel.dev"))
				parsed := jwt.MapClaims{}
				token, err := jwt.ParseWithClaims(volume.CSI.VolumeAttributes["grant"], parsed, func(*jwt.Token) (any, error) { return public, nil },
					jwt.WithValidMethods([]string{"EdDSA"}), jwt.WithIssuer(issuer), jwt.WithAudience(audience), jwt.WithTimeFunc(func() time.Time { return now }))
				Expect(err).NotTo(HaveOccurred())
				Expect(token.Header["typ"]).To(Equal("gavel-workspace-grant+jwt"))
				claims[parsed["profile"].(string)] = parsed
			}
		}
		Expect(claims).To(HaveLen(2))
		return claims
	}
	allStores := []any{"go-mod", "go-build", "pnpm", "golangci-lint"}

	It("grants a job pod its run's workspace and a publishing cache when the run is on the default branch", func() {
		claims := grants(review(jobPod()))
		pod := map[string]any{"namespace": "gavel-sandbox", "serviceAccount": "default"}
		Expect(claims["workspace"]).To(MatchKeys(IgnoreExtras, Keys{
			"org": Equal(testOrg.String()), "repo": Equal("acme/widget"), "run": Equal(testRun.String()), "pod": Equal(pod),
			"runToken": Not(BeEmpty()), "exp": BeEquivalentTo(now.Add(time.Hour).Unix()),
		}))
		Expect(claims["workspace"]).NotTo(HaveKey("publish"), "only a cache volume publishes")
		Expect(claims["cache"]).To(MatchKeys(IgnoreExtras, Keys{
			"run": Equal(testRun.String()), "pod": Equal(pod), "publish": Equal(allStores),
		}))
	})

	DescribeTable("grants a run whose cache other runs must not read back a cache that never publishes",
		func(source RunSource) {
			source.Repository, source.SHA = widget, testSHA
			catalog.runs[testRun] = source
			Expect(grants(review(jobPod()))["cache"]).NotTo(HaveKey("publish"))
		},
		Entry("a run on another branch", RunSource{Kind: "test", Ref: "refs/heads/feature"}),
		Entry("an agent's run on the default branch", RunSource{Kind: "agent", Ref: "refs/heads/main"}),
	)

	DescribeTable("admits a job gavel-proxy can't serve as it is, saying why",
		func(source RunSource, want string) {
			source.Kind, source.Ref = "test", "refs/heads/main"
			catalog.runs[testRun] = source
			response := review(jobPod())
			Expect(response.Allowed).To(BeTrue())
			Expect(response.Patch).To(BeEmpty())
			Expect(response.Warnings).To(Equal([]string{"run " + testRun.String() + " starts without a prepared workspace: " + want}))
		},
		Entry("a repository in a nested group", RunSource{Repository: Repository{Name: "acme/team/widget"}, SHA: testSHA},
			`gavel-proxy serves repositories named <owner>/<repo>, not "acme/team/widget"`),
		Entry("a run of no commit", RunSource{Repository: widget}, "it names no commit to check the workspace against"),
	)

	It("never lets an opt-in pod publish, even one naming a test run on the default branch", func() {
		pod := workspacePod()
		delete(pod.Annotations, AnnotationRef)
		pod.Annotations[AnnotationRun] = testRun.String()
		claims := grants(review(pod))
		Expect(claims["workspace"]).To(HaveKeyWithValue("run", testRun.String()))
		Expect(claims["cache"]).NotTo(HaveKey("publish"), "its commands are its own, not the commit's")
	})

	It("grants an opt-in pod its repository at a ref, for its namespace's organization and its service account", func() {
		claims := grants(review(workspacePod()))
		pod := map[string]any{"namespace": "ci", "serviceAccount": "builder"}
		Expect(claims["workspace"]).To(MatchKeys(IgnoreExtras, Keys{
			"org": Equal(testOrg.String()), "repo": Equal("acme/widget"), "ref": Equal("refs/heads/main"), "pod": Equal(pod),
		}))
		Expect(claims["workspace"]).NotTo(HaveKey("runToken"))
		Expect(claims["cache"]).NotTo(HaveKey("publish"), "a workspace of no run never publishes")
	})

	DescribeTable("denies with a message naming the field",
		func(pod func() *corev1.Pod, change func(*corev1.Pod), want string) {
			p := pod()
			change(p)
			response := review(p)
			Expect(response.Allowed).To(BeFalse())
			Expect(response.Result.Code).To(BeEquivalentTo(http.StatusForbidden))
			Expect(response.Result.Message).To(Equal(want))
		},
		Entry("a job pod outside the sandbox namespace", jobPod, func(p *corev1.Pod) { p.Namespace = "ci" },
			`metadata.namespace: a job pod must run in the sandbox namespace gavel-sandbox, not "ci"`),
		Entry("a job pod naming another organization's run", jobPod, func(p *corev1.Pod) { p.Labels[LabelRun] = uuid.NewString() },
			"metadata.labels[gavel.dev/run]: not one of organization "+testOrg.String()+"'s runs"),
		Entry("an opt-in pod in a namespace with no organization", workspacePod, func(p *corev1.Pod) { p.Namespace = "unlabelled" },
			`namespace unlabelled: has no gavel.dev/org label naming its organization; an administrator sets it`),
		Entry("an opt-in pod in an unknown organization's namespace", workspacePod, func(p *corev1.Pod) { p.Namespace = "stranger" },
			`namespace stranger: label gavel.dev/org names an unknown organization`),
		Entry("an opt-in pod naming a repository its organization lacks", workspacePod, func(p *corev1.Pod) { p.Annotations[AnnotationRepo] = "acme/other" },
			"metadata.annotations[gavel.dev/repo]: organization "+testOrg.String()+" has no repository acme/other"),
		Entry("an opt-in pod naming a run of another repository", workspacePod, func(p *corev1.Pod) {
			catalog.runs[testRun] = RunSource{Repository: Repository{Name: "acme/ui", DefaultBranch: "main"}, Kind: "test", Ref: "main", SHA: testSHA}
			delete(p.Annotations, AnnotationRef)
			p.Annotations[AnnotationRun] = testRun.String()
		}, "metadata.annotations[gavel.dev/run]: run "+testRun.String()+" is of acme/ui, not acme/widget"),
	)

	It("rejects a request that is not one AdmissionReview", func() {
		rec := httptest.NewRecorder()
		webhook.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, Path, bytes.NewReader([]byte(`{"kind":"AdmissionReview"}`))))
		Expect(rec.Code).To(Equal(http.StatusBadRequest))
		rec = httptest.NewRecorder()
		webhook.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, Path, nil))
		Expect(rec.Code).To(Equal(http.StatusMethodNotAllowed))
	})
})
