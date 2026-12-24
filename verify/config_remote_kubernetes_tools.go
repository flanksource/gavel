package verify

import (
	"errors"
	"fmt"
	"path"
	"strings"
)

// KubernetesToolsDir is where a kubernetes runner pod's tools are copied to;
// it leads the PATH of every command gavel runs in the pod.
const KubernetesToolsDir = "/opt/gavel/tools"

// maxToolName keeps tool-<name>, the init container a tool is copied by, a
// DNS label of at most 63 characters.
const maxToolName = 58

// KubernetesTool is a file a kubernetes runner pod copies out of Image (an init
// container runs `cp <path> <tools dir>/<name>`, so the image needs cp) before
// gavel starts, and puts on the PATH of every command it runs.
type KubernetesTool struct {
	// Name is the file name on PATH: a DNS label of at most 58 characters.
	Name  string `yaml:"name" json:"name"`
	Image string `yaml:"image" json:"image"`
	// Path is the absolute path of the file inside Image.
	Path string `yaml:"path" json:"path"`
}

// ParseKubernetesTool reads name=image#/path/in/image; '#' separates the
// path because an image reference has ':' in it.
func ParseKubernetesTool(spec string) (KubernetesTool, error) {
	name, rest, okName := strings.Cut(spec, "=")
	image, file, okPath := strings.Cut(rest, "#")
	if !okName || !okPath {
		return KubernetesTool{}, fmt.Errorf("tool %q: want name=image#/absolute/path/in/image", spec)
	}
	tool := KubernetesTool{Name: name, Image: image, Path: file}
	if err := tool.validate(); err != nil {
		return KubernetesTool{}, fmt.Errorf("tool %q: %w", spec, err)
	}
	return tool, nil
}

// String is t as ParseKubernetesTool reads it.
func (t KubernetesTool) String() string { return t.Name + "=" + t.Image + "#" + t.Path }

func (t KubernetesTool) validate() error {
	if !runnerNamePattern.MatchString(t.Name) || len(t.Name) > maxToolName {
		return fmt.Errorf("name %q: lowercase letters, digits and '-', at most %d characters", t.Name, maxToolName)
	}
	if t.Image == "" {
		return errors.New("image is required")
	}
	if !path.IsAbs(t.Path) {
		return fmt.Errorf("path %q must be absolute: the file's path inside the image", t.Path)
	}
	return nil
}

// validateTools refuses an invalid tool, or two tools of one name.
func (k KubernetesRunner) validateTools() error {
	seen := map[string]int{}
	for i, tool := range k.Tools {
		if err := tool.validate(); err != nil {
			return fmt.Errorf("kubernetes.tools[%d].%w", i, err)
		}
		if first, dup := seen[tool.Name]; dup {
			return fmt.Errorf("kubernetes.tools[%d].name %q is already used by kubernetes.tools[%d]", i, tool.Name, first)
		}
		seen[tool.Name] = i
	}
	return nil
}
