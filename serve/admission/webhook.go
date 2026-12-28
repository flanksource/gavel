package admission

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/internal/proxygrant"
	"github.com/flanksource/gavel/sandbox"
	"github.com/google/uuid"
	admissionv1 "k8s.io/api/admission/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Path is the endpoint the MutatingWebhookConfiguration calls for pod creation.
const Path = "/admission/v1/pods"

// grantTTL is how long a workspace grant and the run token in it last: gavel-proxy verifies the
// grant when the kubelet mounts the volume, shortly after the pod is scheduled.
const grantTTL = time.Hour

// reviewMaxBytes bounds an AdmissionReview body, above the largest object etcd stores.
const reviewMaxBytes = 4 << 20

var (
	ErrUnknownOrg        = errors.New("unknown organization")
	ErrUnknownRepository = errors.New("unknown repository")
	ErrUnknownRun        = errors.New("unknown run")
)

// Repository is a repository's name in workspace grants and its default branch.
type Repository struct {
	Name, DefaultBranch string
}

// RunSource is a run's repository, its kind, and the ref and commit it runs.
type RunSource struct {
	Repository     Repository
	Kind, Ref, SHA string
}

// Catalog looks up an organization's repositories and runs.
type Catalog interface {
	// Repository is org's repository name; ErrUnknownOrg or ErrUnknownRepository when there is none.
	Repository(ctx context.Context, org uuid.UUID, name string) (Repository, error)
	// Run is org's run; ErrUnknownRun when org has no such run.
	Run(ctx context.Context, org, run uuid.UUID) (RunSource, error)
}

// Namespaces reads the gavel.dev/org label an administrator gives a namespace.
type Namespaces interface {
	// OrgLabel is namespace's gavel.dev/org label, empty when it has none.
	OrgLabel(ctx context.Context, namespace string) (string, error)
}

// Signer signs workspace grants with the key, issuer and audience gavel-proxy verifies them with.
type Signer struct {
	Key              ed25519.PrivateKey
	Issuer, Audience string
	// RunTokenKey signs the source-scoped run token a run's grants carry.
	RunTokenKey []byte
}

// Config wires a Webhook.
type Config struct {
	Signer     Signer
	Catalog    Catalog
	Namespaces Namespaces
	// JobNamespace is the only namespace job pods are admitted in: sandbox jobs' namespace.
	JobNamespace string
	// PrepareImage runs opt-in pods' gavel-prepare: the gavel runner image.
	PrepareImage string
}

// Webhook admits pods asking for a workspace.
type Webhook struct {
	cfg Config
	now func() time.Time
}

// New returns the webhook after validating cfg.
func New(cfg Config) (*Webhook, error) {
	if len(cfg.Signer.Key) == 0 || len(cfg.Signer.RunTokenKey) == 0 || cfg.Catalog == nil || cfg.Namespaces == nil || cfg.JobNamespace == "" || cfg.PrepareImage == "" {
		return nil, errors.New("the workspace webhook needs a grant signer, a catalog, namespaces, the sandbox namespace and a prepare image")
	}
	return &Webhook{cfg: cfg, now: time.Now}, nil
}

// Admission is how a pod is admitted: with Patch, or, a job gavel-proxy can't serve, as it is, with
// Warning saying why.
type Admission struct {
	Patch   []PatchOp
	Warning string
}

// Admit gives pod, created in namespace, its workspace. A job whose run gavel-proxy can't serve is
// admitted as it is, and downloads its source: the job controller would only create a refused pod
// again, until the job's deadline.
func (w *Webhook) Admit(ctx context.Context, namespace string, pod *corev1.Pod) (Admission, error) {
	req, err := ParseRequest(pod, namespace)
	if err != nil {
		return Admission{}, err
	}
	source, err := w.resolve(ctx, &req)
	if err != nil {
		return Admission{}, err
	}
	if req.Profile == ProfileJob {
		if reason := unserved(source); reason != "" {
			return Admission{Warning: fmt.Sprintf("run %s starts without a prepared workspace: %s", req.Run, reason)}, nil
		}
	}
	workspace, cache, err := w.sign(req, source)
	if err != nil {
		return Admission{}, err
	}
	patch, err := Mutate(pod, MutateOptions{Request: req, WorkspaceGrant: workspace, CacheGrant: cache, PrepareImage: w.cfg.PrepareImage})
	return Admission{Patch: patch}, err
}

// unserved is why gavel-proxy can't give source's run a workspace the runner can verify, or empty.
func unserved(source RunSource) string {
	switch {
	case !proxygrant.IsRepositoryName(source.Repository.Name):
		return fmt.Sprintf("gavel-proxy serves repositories named <owner>/<repo>, not %q", source.Repository.Name)
	case source.SHA == "":
		return "it names no commit to check the workspace against"
	}
	return ""
}

// resolve finds req's organization, repository and the ref it is at, completing req.
func (w *Webhook) resolve(ctx context.Context, req *Request) (RunSource, error) {
	if req.Profile == ProfileJob {
		if req.Namespace != w.cfg.JobNamespace {
			return RunSource{}, deny("metadata.namespace", "a job pod must run in the sandbox namespace %s, not %q", w.cfg.JobNamespace, req.Namespace)
		}
		return w.run(ctx, *req, "metadata.labels["+LabelRun+"]")
	}
	org, err := w.namespaceOrg(ctx, req.Namespace)
	if err != nil {
		return RunSource{}, err
	}
	req.Org = org
	if req.Run != uuid.Nil {
		source, err := w.run(ctx, *req, "metadata.annotations["+AnnotationRun+"]")
		if err == nil && source.Repository.Name != req.Repo {
			err = deny("metadata.annotations["+AnnotationRun+"]", "run %s is of %s, not %s", req.Run, source.Repository.Name, req.Repo)
		}
		return source, err
	}
	repo, err := w.cfg.Catalog.Repository(ctx, org, req.Repo)
	switch {
	case errors.Is(err, ErrUnknownOrg):
		return RunSource{}, deny("namespace "+req.Namespace, "label %s names an unknown organization", NamespaceLabelOrg)
	case errors.Is(err, ErrUnknownRepository):
		return RunSource{}, deny("metadata.annotations["+AnnotationRepo+"]", "organization %s has no repository %s", org, req.Repo)
	case err != nil:
		return RunSource{}, fmt.Errorf("look up repository %s of organization %s: %w", req.Repo, org, err)
	}
	return RunSource{Repository: repo, Ref: req.Ref}, nil
}

func (w *Webhook) run(ctx context.Context, req Request, field string) (RunSource, error) {
	source, err := w.cfg.Catalog.Run(ctx, req.Org, req.Run)
	if errors.Is(err, ErrUnknownRun) {
		return RunSource{}, deny(field, "not one of organization %s's runs", req.Org)
	}
	if err != nil {
		return RunSource{}, fmt.Errorf("look up run %s of organization %s: %w", req.Run, req.Org, err)
	}
	return source, nil
}

func (w *Webhook) namespaceOrg(ctx context.Context, namespace string) (uuid.UUID, error) {
	label, err := w.cfg.Namespaces.OrgLabel(ctx, namespace)
	if err != nil {
		return uuid.Nil, fmt.Errorf("read namespace %s: %w", namespace, err)
	}
	if label == "" {
		return uuid.Nil, deny("namespace "+namespace, "has no %s label naming its organization; an administrator sets it", NamespaceLabelOrg)
	}
	org, err := uuid.Parse(label)
	if err != nil {
		return uuid.Nil, deny("namespace "+namespace, "label %s must be an organization ID, got %q", NamespaceLabelOrg, label)
	}
	return org, nil
}

// sign signs req's workspace grant and its cache grant. Only a job's cache may publish, as
// proxygrant.PublishStores allows its run: an opt-in pod runs commands of its own.
func (w *Webhook) sign(req Request, source RunSource) (string, string, error) {
	now := w.now()
	grant := proxygrant.WorkspaceGrant{
		Org: req.Org.String(), Repo: source.Repository.Name, Ref: req.Ref, Profile: proxygrant.ProfileWorkspace,
		Pod: &proxygrant.WorkspacePod{Namespace: req.Namespace, ServiceAccount: req.ServiceAccount},
	}
	if req.Run != uuid.Nil {
		token, err := sandbox.SignSourceToken(sandbox.RunTokenOptions{Key: w.cfg.Signer.RunTokenKey, Run: req.Run, Org: req.Org, Expires: now.Add(grantTTL)})
		if err != nil {
			return "", "", err
		}
		grant.Run, grant.RunToken = req.Run.String(), token
	}
	opts := proxygrant.WorkspaceGrantOptions{Key: w.cfg.Signer.Key, Issuer: w.cfg.Signer.Issuer, Audience: w.cfg.Signer.Audience, Now: now, Grant: grant}
	workspace, err := proxygrant.SignWorkspaceGrant(opts)
	if err != nil {
		return "", "", err
	}
	opts.Grant.Profile = proxygrant.ProfileCache
	opts.Grant.Publish = proxygrant.PublishStores(proxygrant.Publication{
		Kind: source.Kind, Ref: source.Ref, Interactive: req.Profile != ProfileJob,
	}, source.Repository.DefaultBranch)
	cache, err := proxygrant.SignWorkspaceGrant(opts)
	return workspace, cache, err
}

// ServeHTTP answers one AdmissionReview for a pod's creation.
func (w *Webhook) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		rw.Header().Set("Allow", http.MethodPost)
		http.Error(rw, "use POST", http.StatusMethodNotAllowed)
		return
	}
	review, pod, err := decodeReview(http.MaxBytesReader(rw, r.Body, reviewMaxBytes))
	if err != nil {
		http.Error(rw, err.Error(), http.StatusBadRequest)
		return
	}
	name := review.Request.Namespace + "/" + pod.Name + pod.GenerateName
	response := &admissionv1.AdmissionResponse{}
	admission, err := w.Admit(r.Context(), review.Request.Namespace, pod)
	if err == nil {
		response, err = admission.response()
	}
	if err != nil {
		response.Result = denialStatus(err)
		logger.Infof("workspace webhook refused pod %s: %s", name, response.Result.Message)
	} else if admission.Warning != "" {
		logger.Warnf("workspace webhook: pod %s: %s", name, admission.Warning)
	}
	response.UID = review.Request.UID
	review.Request, review.Response = nil, response
	rw.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(rw).Encode(review); err != nil {
		logger.Warnf("write the workspace webhook's review: %v", err)
	}
}

// response admits the pod with its patch, or as it is with its warning.
func (a Admission) response() (*admissionv1.AdmissionResponse, error) {
	if a.Warning != "" {
		return &admissionv1.AdmissionResponse{Allowed: true, Warnings: []string{a.Warning}}, nil
	}
	patch, err := json.Marshal(a.Patch)
	if err != nil {
		return &admissionv1.AdmissionResponse{}, fmt.Errorf("encode the pod's patch: %w", err)
	}
	patchType := admissionv1.PatchTypeJSONPatch
	return &admissionv1.AdmissionResponse{Allowed: true, Patch: patch, PatchType: &patchType}, nil
}

func decodeReview(body io.Reader) (*admissionv1.AdmissionReview, *corev1.Pod, error) {
	var review admissionv1.AdmissionReview
	if err := json.NewDecoder(body).Decode(&review); err != nil {
		return nil, nil, fmt.Errorf("expected an AdmissionReview: %w", err)
	}
	req := review.Request
	if review.APIVersion != "admission.k8s.io/v1" || review.Kind != "AdmissionReview" || req == nil {
		return nil, nil, errors.New("expected an admission.k8s.io/v1 AdmissionReview with a request")
	}
	if req.Kind.Kind != "Pod" || req.Kind.Group != "" || req.Operation != admissionv1.Create {
		return nil, nil, fmt.Errorf("the workspace webhook admits pod creation, not %s of %s", req.Operation, req.Kind.Kind)
	}
	var pod corev1.Pod
	if err := json.Unmarshal(req.Object.Raw, &pod); err != nil {
		return nil, nil, fmt.Errorf("decode the pod: %w", err)
	}
	return &review, &pod, nil
}

// denialStatus is a refusal: 403 naming the field for a Denial, 500 when the webhook failed.
func denialStatus(err error) *metav1.Status {
	var denial Denial
	if errors.As(err, &denial) {
		return &metav1.Status{Status: metav1.StatusFailure, Code: http.StatusForbidden, Reason: metav1.StatusReasonForbidden, Message: denial.Error()}
	}
	logger.Warnf("workspace webhook: %v", err)
	return &metav1.Status{Status: metav1.StatusFailure, Code: http.StatusInternalServerError, Reason: metav1.StatusReasonInternalError,
		Message: "the workspace webhook failed: " + err.Error()}
}
