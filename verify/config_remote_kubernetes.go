package verify

import (
	"fmt"

	"k8s.io/apimachinery/pkg/api/resource"
)

// KubernetesResources are a kubernetes runner pod's requests and limits.
type KubernetesResources struct {
	Requests ResourceList `yaml:"requests,omitempty" json:"requests,omitempty"`
	Limits   ResourceList `yaml:"limits,omitempty" json:"limits,omitempty"`
}

// ResourceList is one set of kubernetes resource quantities.
type ResourceList struct {
	CPU    string `yaml:"cpu,omitempty" json:"cpu,omitempty"`
	Memory string `yaml:"memory,omitempty" json:"memory,omitempty"`
	// EphemeralStorage is the pod's scratch disk. It has no request default:
	// with only a limit, kubernetes sets the request to the limit.
	EphemeralStorage string `yaml:"ephemeralStorage,omitempty" json:"ephemeralStorage,omitempty"`
}

// DefaultKubernetesResources are the requests and limits of a kubernetes
// runner that sets none.
var DefaultKubernetesResources = KubernetesResources{
	Requests: ResourceList{CPU: "100m", Memory: "128Mi"},
	Limits:   ResourceList{CPU: "2", Memory: "8Gi", EphemeralStorage: "20Gi"},
}

// EffectiveResources are k's resources with each unset value at its default
// from DefaultKubernetesResources; the stored config keeps what was written.
// An unset limit whose request is set is the larger of its default and the
// request, so raising only a request never trips the default limit.
func (k KubernetesRunner) EffectiveResources() KubernetesResources {
	requests, limits := k.Resources.Requests, k.Resources.Limits
	def := DefaultKubernetesResources
	return KubernetesResources{
		Requests: ResourceList{CPU: valueOr(requests.CPU, def.Requests.CPU), Memory: valueOr(requests.Memory, def.Requests.Memory),
			EphemeralStorage: valueOr(requests.EphemeralStorage, def.Requests.EphemeralStorage)},
		Limits: ResourceList{CPU: defaultLimit(limits.CPU, requests.CPU, def.Limits.CPU),
			Memory:           defaultLimit(limits.Memory, requests.Memory, def.Limits.Memory),
			EphemeralStorage: defaultLimit(limits.EphemeralStorage, requests.EphemeralStorage, def.Limits.EphemeralStorage)},
	}
}

// defaultLimit is limit when set, else the larger of def and request. A
// request that does not parse leaves def, for validateResources to refuse.
func defaultLimit(limit, request, def string) string {
	if limit != "" || request == "" {
		return valueOr(limit, def)
	}
	req, reqErr := resource.ParseQuantity(request)
	floor, defErr := resource.ParseQuantity(def)
	if reqErr == nil && defErr == nil && req.Cmp(floor) > 0 {
		return request
	}
	return def
}

func valueOr(value, def string) string {
	if value == "" {
		return def
	}
	return value
}

// validateResources refuses an effective quantity that does not parse, or a
// request above its limit.
func (k KubernetesRunner) validateResources() error {
	effective := k.EffectiveResources()
	for _, r := range []struct{ name, request, limit string }{
		{"cpu", effective.Requests.CPU, effective.Limits.CPU},
		{"memory", effective.Requests.Memory, effective.Limits.Memory},
		{"ephemeralStorage", effective.Requests.EphemeralStorage, effective.Limits.EphemeralStorage},
	} {
		request, err := parseQuantity("requests", r.name, r.request)
		if err != nil {
			return err
		}
		limit, err := parseQuantity("limits", r.name, r.limit)
		if err != nil {
			return err
		}
		if request != nil && limit != nil && request.Cmp(*limit) > 0 {
			return fmt.Errorf("kubernetes.resources: %s request %s is above its limit %s", r.name, r.request, r.limit)
		}
	}
	return nil
}

// parseQuantity is value as a quantity, nil when it is unset.
func parseQuantity(list, name, value string) (*resource.Quantity, error) {
	if value == "" {
		return nil, nil
	}
	q, err := resource.ParseQuantity(value)
	if err != nil {
		return nil, fmt.Errorf("kubernetes.resources.%s.%s %q: %w", list, name, value, err)
	}
	return &q, nil
}
