package target

import (
	"context"
	"errors"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/scheme"
	typedcorev1 "k8s.io/client-go/kubernetes/typed/core/v1"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/remotecommand"
	utilexec "k8s.io/client-go/util/exec"

	"github.com/flanksource/gavel/remote/targetapi"
	"github.com/flanksource/gavel/verify"
)

// KubeClient is a cluster a kubernetes target runs in.
type KubeClient struct {
	Clientset kubernetes.Interface
	Config    *rest.Config
	// Namespace is used when the target names none.
	Namespace string
}

// KubeClientFunc resolves the cluster of a target: its connection:// ref, else
// its context of the local kubeconfig ("" for the current one).
type KubeClientFunc func(ctx context.Context, cfg verify.KubernetesTarget) (KubeClient, error)

const (
	podContainer   = "gavel"
	podReadyWithin = 5 * time.Minute
)

type kubernetesDriver struct {
	name, spec, namespace string
	cfg                   verify.KubernetesTarget
	client                KubeClient
}

func newKubernetes(ctx context.Context, name string, cfg verify.KubernetesTarget, spec string, resolve KubeClientFunc) (*kubernetesDriver, error) {
	if resolve == nil {
		return nil, fmt.Errorf("remote target %s: kubernetes targets need Options.KubeClient", name)
	}
	client, err := resolve(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("remote target %s: kubernetes client for %s: %w", name, clusterName(cfg), err)
	}
	namespace := cfg.Namespace
	if namespace == "" {
		namespace = client.Namespace
	}
	if namespace == "" {
		return nil, fmt.Errorf("remote target %s: set kubernetes.namespace; the connection names none", name)
	}
	return &kubernetesDriver{name: name, spec: spec, namespace: namespace, cfg: cfg, client: client}, nil
}

func clusterName(cfg verify.KubernetesTarget) string {
	switch {
	case cfg.Connection != "":
		return cfg.Connection
	case cfg.Context != "":
		return "kubeconfig context " + cfg.Context
	}
	return "the current kubeconfig context"
}

// targetPod is the bare pod a kubernetes target runs as.
func targetPod(name, namespace, spec string, cfg verify.KubernetesTarget) (*corev1.Pod, error) {
	resources, err := podResources(cfg.Resources)
	if err != nil {
		return nil, err
	}
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: ResourceName(name), Namespace: namespace,
			Labels: map[string]string{LabelTarget: name, LabelSpec: spec}},
		Spec: corev1.PodSpec{
			RestartPolicy:      corev1.RestartPolicyNever,
			ServiceAccountName: cfg.ServiceAccount,
			NodeSelector:       cfg.NodeSelector,
			Containers: []corev1.Container{{
				Name: podContainer, Image: cfg.Image, Command: []string{"sleep", "infinity"}, Resources: resources,
			}},
		},
	}, nil
}

// podResources requests cpu and memory and limits the pod to the same.
func podResources(r verify.TargetResources) (corev1.ResourceRequirements, error) {
	list := corev1.ResourceList{}
	for name, value := range map[corev1.ResourceName]string{corev1.ResourceCPU: r.CPU, corev1.ResourceMemory: r.Memory} {
		if value == "" {
			continue
		}
		quantity, err := resource.ParseQuantity(value)
		if err != nil {
			return corev1.ResourceRequirements{}, fmt.Errorf("kubernetes.resources.%s %q: %w", name, value, err)
		}
		list[name] = quantity
	}
	if len(list) == 0 {
		return corev1.ResourceRequirements{}, nil
	}
	return corev1.ResourceRequirements{Requests: list, Limits: list.DeepCopy()}, nil
}

func (k *kubernetesDriver) Name() string { return k.name }

func (k *kubernetesDriver) pods() typedcorev1.PodInterface {
	return k.client.Clientset.CoreV1().Pods(k.namespace)
}

func (k *kubernetesDriver) Status(ctx context.Context) (Status, error) {
	status := Status{Name: k.name, Runtime: "kubernetes", State: StateAbsent, Want: k.spec}
	pod, err := k.pods().Get(ctx, ResourceName(k.name), metav1.GetOptions{})
	if apierrors.IsNotFound(err) {
		return status, nil
	}
	if err != nil {
		return status, fmt.Errorf("remote target %s: get pod %s/%s: %w", k.name, k.namespace, ResourceName(k.name), err)
	}
	status.Ref, status.Spec, status.State = k.namespace+"/"+pod.Name, pod.Labels[LabelSpec], StateStopped
	if pod.Status.Phase == corev1.PodRunning {
		status.State = StateRunning
	}
	return status, nil
}

func (k *kubernetesDriver) Ensure(ctx context.Context) (Status, error) {
	if err := k.Start(ctx, StartOptions{}); err != nil {
		return Status{}, err
	}
	return k.Status(ctx)
}

// Start creates the pod when absent, or when Recreate or a finished pod asks
// for a new one, then waits for it to run. A pending pod is waited for.
func (k *kubernetesDriver) Start(ctx context.Context, opts StartOptions) error {
	status, err := k.Status(ctx)
	if err != nil {
		return err
	}
	if status.State != StateAbsent && !opts.Recreate && status.Stale() {
		return staleError(status)
	}
	if status.State != StateAbsent && opts.Recreate {
		if err := k.Stop(ctx); err != nil {
			return err
		}
		status.State = StateAbsent
	}
	if status.State == StateAbsent {
		if err := k.create(ctx); err != nil {
			return err
		}
	}
	return k.waitRunning(ctx)
}

func (k *kubernetesDriver) create(ctx context.Context) error {
	pod, err := targetPod(k.name, k.namespace, k.spec, k.cfg)
	if err != nil {
		return fmt.Errorf("remote target %s: %w", k.name, err)
	}
	if _, err := k.pods().Create(ctx, pod, metav1.CreateOptions{}); err != nil {
		return fmt.Errorf("remote target %s: create pod %s/%s: %w", k.name, k.namespace, pod.Name, err)
	}
	return nil
}

// waitRunning waits for the pod to run, failing fast on a pod that ended or
// an image that cannot be pulled.
func (k *kubernetesDriver) waitRunning(ctx context.Context) error {
	return wait.PollUntilContextTimeout(ctx, time.Second, podReadyWithin, true, func(ctx context.Context) (bool, error) {
		pod, err := k.pods().Get(ctx, ResourceName(k.name), metav1.GetOptions{})
		if err != nil {
			return false, fmt.Errorf("remote target %s: get pod: %w", k.name, err)
		}
		switch pod.Status.Phase {
		case corev1.PodRunning:
			return true, nil
		case corev1.PodSucceeded, corev1.PodFailed:
			return false, fmt.Errorf("remote target %s: pod %s ended (%s); run: gavel remote target start %s --recreate", k.name, pod.Name, pod.Status.Phase, k.name)
		}
		for _, container := range pod.Status.ContainerStatuses {
			if w := container.State.Waiting; w != nil && (w.Reason == "ErrImagePull" || w.Reason == "ImagePullBackOff" || w.Reason == "InvalidImageName") {
				return false, fmt.Errorf("remote target %s: pod %s cannot pull %s: %s: %s", k.name, pod.Name, k.cfg.Image, w.Reason, w.Message)
			}
		}
		return false, nil
	})
}

// Stop deletes the pod and waits for it to go.
func (k *kubernetesDriver) Stop(ctx context.Context) error {
	err := k.pods().Delete(ctx, ResourceName(k.name), metav1.DeleteOptions{GracePeriodSeconds: new(int64)})
	if apierrors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("remote target %s: delete pod: %w", k.name, err)
	}
	return wait.PollUntilContextTimeout(ctx, time.Second, podReadyWithin, true, func(ctx context.Context) (bool, error) {
		_, err := k.pods().Get(ctx, ResourceName(k.name), metav1.GetOptions{})
		if apierrors.IsNotFound(err) {
			return true, nil
		}
		return false, err
	})
}

// Exec runs req in the pod over SPDY, streaming stdin when req has one. The
// exec API takes neither env nor a working directory, so both go through sh,
// the env by way of a file on the pod (execWithEnvFile).
func (k *kubernetesDriver) Exec(ctx context.Context, req targetapi.ExecRequest) (int, error) {
	if len(req.Argv) == 0 {
		return 0, fmt.Errorf("remote target %s: exec needs a command", k.name)
	}
	return execWithEnvFile(ctx, execFunc(k.stream), req, podEnvDir)
}

// podExecOptions run req's argv as is; on a terminal stderr merges into stdout.
func podExecOptions(req targetapi.ExecRequest) *corev1.PodExecOptions {
	return &corev1.PodExecOptions{Container: podContainer, Command: req.Argv, TTY: req.TTY,
		Stdin: req.Stdin != nil, Stdout: req.Stdout != nil, Stderr: req.Stderr != nil && !req.TTY}
}

// sizeQueue feeds a TTY exec the local terminal's sizes.
type sizeQueue <-chan targetapi.TerminalSize

func (q sizeQueue) Next() *remotecommand.TerminalSize {
	size, ok := <-q
	if !ok {
		return nil
	}
	return &remotecommand.TerminalSize{Width: size.Width, Height: size.Height}
}

func streamOptions(req targetapi.ExecRequest) remotecommand.StreamOptions {
	options := remotecommand.StreamOptions{Stdin: req.Stdin, Stdout: req.Stdout, Tty: req.TTY}
	if !req.TTY {
		options.Stderr = req.Stderr
	}
	if req.TTY && req.Resize != nil {
		options.TerminalSizeQueue = sizeQueue(req.Resize)
	}
	return options
}

// stream runs req's argv in the pod, ignoring its env and dir.
func (k *kubernetesDriver) stream(ctx context.Context, req targetapi.ExecRequest) (int, error) {
	request := k.client.Clientset.CoreV1().RESTClient().Post().Resource("pods").
		Namespace(k.namespace).Name(ResourceName(k.name)).SubResource("exec").
		VersionedParams(podExecOptions(req), scheme.ParameterCodec)
	executor, err := remotecommand.NewSPDYExecutor(k.client.Config, "POST", request.URL())
	if err != nil {
		return 0, fmt.Errorf("remote target %s: exec: %w", k.name, err)
	}
	err = executor.StreamWithContext(ctx, streamOptions(req))
	var exitErr utilexec.ExitError
	if errors.As(err, &exitErr) && exitErr.Exited() {
		return exitErr.ExitStatus(), nil
	}
	if err != nil {
		return 0, fmt.Errorf("remote target %s: exec: %w", k.name, err)
	}
	return 0, nil
}
