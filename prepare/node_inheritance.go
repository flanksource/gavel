package prepare

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/flanksource/deps/pkg/projectenv"
	"github.com/flanksource/gavel/testrunner/runners"
)

func nodeToolchainParent(root, dir string) (string, error) {
	manager, _ := runners.DetectPackageManager(dir)
	if manager != "pnpm" && manager != "npm" || runners.NodeLockfileDir(dir) != dir {
		return "", nil
	}
	local, err := readNodePins(dir)
	if err != nil || local.hasPin() {
		return "", err
	}
	for parent := filepath.Dir(dir); parent != dir && within(root, parent); parent = filepath.Dir(parent) {
		pins, err := readNodePins(parent)
		if err != nil {
			return "", err
		}
		if strings.HasPrefix(pins.PackageManager, manager+"@") {
			return parent, nil
		}
		if pins.hasPin() || parent == root {
			break
		}
	}
	return "", nil
}

type nodePins struct {
	PackageManager string `json:"packageManager"`
	Engines        struct{ Node string }
	VersionFile    bool `json:"-"`
}

func (p nodePins) hasPin() bool {
	return p.PackageManager != "" || p.Engines.Node != "" || p.VersionFile
}

func readNodePins(dir string) (nodePins, error) {
	var pins nodePins
	data, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err == nil {
		if err := json.Unmarshal(data, &pins); err != nil {
			return pins, fmt.Errorf("read Node toolchain pins in %s: %w", dir, err)
		}
	} else if !os.IsNotExist(err) {
		return pins, err
	}
	for _, file := range []string{".nvmrc", ".node-version"} {
		if _, err := os.Stat(filepath.Join(dir, file)); err == nil {
			pins.VersionFile = true
		} else if !os.IsNotExist(err) {
			return pins, err
		}
	}
	return pins, nil
}

func installWithInheritedTools(ctx context.Context, dir string, inherited projectenv.Result, out io.Writer) (projectenv.Result, error) {
	manager, _ := runners.DetectPackageManager(dir)
	result := projectenv.Result{ProjectDir: dir}
	var binary string
	for _, tool := range inherited.Tools {
		if tool.Name == "node" || tool.Name == manager {
			if tool.Name == manager {
				binary = tool.Path
			}
			result.Tools = append(result.Tools, tool)
			result.Environment.PathPrepend = append(result.Environment.PathPrepend, filepath.Dir(tool.Path))
		}
	}
	if binary == "" {
		return result, fmt.Errorf("the parent toolchain did not resolve %s for %s", manager, dir)
	}
	args := append([]string{binary}, runners.NodeInstallArgs(manager)...)
	if manager == "pnpm" {
		args = append(args, "--prod=false")
	} else {
		args = append(args, "--include=dev")
	}
	if err := runCommand(ctx, dir, args, result.Environment.Apply(os.Environ()), out); err != nil {
		return result, err
	}
	result.Environment.PathPrepend = append([]string{filepath.Join(dir, "node_modules", ".bin")}, result.Environment.PathPrepend...)
	return result, nil
}
