package runners

import (
	"context"
	"fmt"
	"io"
	"os"
	osexec "os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/flanksource/commons/xdg"
)

// NodeLockfileDirs are the directories holding the lockfile of every node
// package under root (the nearest one at or above each package), sorted.
func NodeLockfileDirs(root string) ([]string, error) {
	packages, err := walkNodePackages(root, func(string, *pkgJSON) bool { return true })
	if err != nil {
		return nil, fmt.Errorf("find node packages under %s: %w", root, err)
	}
	var dirs []string
	for _, dir := range packages {
		if _, lockDir := findLockfile(dir); lockDir != "" && !slices.Contains(dirs, lockDir) {
			dirs = append(dirs, lockDir)
		}
	}
	slices.Sort(dirs)
	return dirs, nil
}

// NodeLockfileDir returns the install root used by this package's runner.
func NodeLockfileDir(dir string) string {
	_, root := findLockfile(dir)
	return root
}

// PlaywrightPackageDirs are the playwright packages under root.
func PlaywrightPackageDirs(root string) ([]string, error) {
	return walkNodePackages(root, detectPlaywright)
}

// InstallNodeDependencies installs the dependencies of the project whose
// lockfile is in lockDir, exactly as the lockfile pins them. corepack provides
// pnpm and yarn at the version package.json pins, so the host needs node with
// corepack but no global pnpm.
func InstallNodeDependencies(ctx context.Context, lockDir string, out io.Writer) error {
	lockDir, err := filepath.Abs(lockDir)
	if err != nil {
		return err
	}
	manager, found := findLockfile(lockDir)
	if found != lockDir {
		return fmt.Errorf("install node dependencies: no lockfile in %s", lockDir)
	}
	if manager == "pnpm" || manager == "yarn" {
		if err := enableCorepack(); err != nil {
			return err
		}
	}
	argv := NodeInstallArgs(manager)
	cmd := osexec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = lockDir, out, out
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("install node dependencies in %s: %s: %w", lockDir, strings.Join(argv, " "), err)
	}
	return nil
}

// NodeInstallArgs is the frozen-lockfile install of manager.
func NodeInstallArgs(manager string) []string {
	switch manager {
	case "pnpm", "yarn", "bun":
		return []string{manager, "install", "--frozen-lockfile"}
	case "npm":
		return []string{"npm", "ci"}
	}
	return nil
}

var corepack struct {
	once sync.Once
	err  error
}

// enableCorepack puts corepack's pnpm and yarn shims first on this process's
// PATH, so the install and every node runner command use them.
func enableCorepack() error {
	corepack.once.Do(func() { corepack.err = enableCorepackShims() })
	return corepack.err
}

func enableCorepackShims() error {
	shims, err := CorepackShims()
	if err != nil {
		return err
	}
	if err := os.Setenv("COREPACK_ENABLE_DOWNLOAD_PROMPT", "0"); err != nil {
		return err
	}
	return os.Setenv("PATH", shims+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// CorepackShims installs the package manager shims without changing the caller's environment.
func CorepackShims() (string, error) {
	binary, err := corepackBinary()
	if err != nil {
		return "", err
	}
	cache, err := xdg.CacheDir()
	if err != nil {
		return "", fmt.Errorf("corepack shims: %w", err)
	}
	shims := filepath.Join(cache, "gavel", "corepack", "bin")
	if err := os.MkdirAll(shims, 0o755); err != nil {
		return "", fmt.Errorf("corepack shims: %w", err)
	}
	if out, err := osexec.Command(binary, "enable", "--install-directory", shims, "pnpm", "yarn").CombinedOutput(); err != nil {
		return "", fmt.Errorf("corepack enable --install-directory %s: %w: %s", shims, err, strings.TrimSpace(string(out)))
	}
	return shims, nil
}

// corepackBinary is corepack on PATH, else the one installed beside node.
func corepackBinary() (string, error) {
	if path, err := osexec.LookPath("corepack"); err == nil {
		return path, nil
	}
	node, err := osexec.LookPath("node")
	if err != nil {
		return "", fmt.Errorf("node is not installed: install node >= 18, which ships corepack")
	}
	resolved, err := filepath.EvalSymlinks(node)
	if err != nil {
		return "", fmt.Errorf("resolve %s: %w", node, err)
	}
	beside := filepath.Join(filepath.Dir(resolved), "corepack")
	if _, err := os.Stat(beside); err != nil {
		version, _ := osexec.Command(node, "--version").Output()
		return "", fmt.Errorf("corepack is not on PATH or beside %s (node %s): install node >= 18, which ships corepack", resolved, strings.TrimSpace(string(version)))
	}
	return beside, nil
}
