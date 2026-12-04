package preview

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
)

// ChainSelector is the runtime selector that previews with the libraries Facet
// itself renders with: the chain `facet runtime resolve` reports.
const ChainSelector = "facet"

// RuntimeChain is the output of `facet runtime resolve --json`: independent
// runtime roots, each owning the libraries it lists, composed at load time.
type RuntimeChain struct {
	ID    string      `json:"id"`
	Label string      `json:"label"`
	Roots []ChainRoot `json:"roots"`
}

type ChainRoot struct {
	Directory string   `json:"directory"`
	Libraries []string `json:"libraries"`
}

// ResolveRuntimeChain asks the facet CLI on PATH which runtimes it renders with.
func ResolveRuntimeChain(ctx context.Context, cwd string) (RuntimeChain, error) {
	var chain RuntimeChain
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "facet", "runtime", "resolve", "--json")
	cmd.Dir, cmd.Stderr = cwd, &stderr
	out, err := cmd.Output()
	if err != nil {
		return chain, fmt.Errorf("facet runtime resolve: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	if err := json.Unmarshal(out, &chain); err != nil {
		return chain, fmt.Errorf("decode facet runtime resolve output: %w", err)
	}
	if chain.ID == "" || len(chain.Roots) == 0 {
		return chain, fmt.Errorf("facet runtime resolve reported no runtime chain")
	}
	return chain, nil
}

// OpenRuntimeChain loads a chain's roots as one runtime. Facet and Clicky UI
// come only from the root that owns them; any other package from the first
// root that has it; the export catalog from the one root that carries it.
func OpenRuntimeChain(chain RuntimeChain) (*NamedRuntime, error) {
	runtime := &NamedRuntime{Name: ChainSelector, ID: chain.ID, Packages: map[string]map[string]string{}, Versions: map[string]string{}}
	fail := func(err error) (*NamedRuntime, error) {
		return nil, errors.Join(fmt.Errorf("facet runtime chain %s: %w", chain.Label, err), runtime.Close())
	}
	for _, chained := range chain.Roots {
		if err := runtime.addRoot(chained); err != nil {
			return fail(err)
		}
	}
	for _, library := range []string{facetPackage, clickyPackage} {
		if runtime.Versions[library] == "" {
			return fail(fmt.Errorf("no runtime in it provides %s", library))
		}
	}
	runtime.Version = runtime.Versions[facetPackage]
	return runtime, nil
}

func (r *NamedRuntime) addRoot(chained ChainRoot) error {
	if err := checkRuntimeDirectory(chained.Directory); err != nil {
		return err
	}
	root, err := os.OpenRoot(chained.Directory)
	if err != nil {
		return err
	}
	defer root.Close()
	data, err := root.ReadFile("runtime-layers.json")
	if err != nil {
		return err
	}
	var layers struct {
		BrowserPackages map[string]browserPackage
		BrowserCatalog  json.RawMessage
	}
	if err := json.Unmarshal(data, &layers); err != nil {
		return fmt.Errorf("decode %s/runtime-layers.json: %w", chained.Directory, err)
	}
	owns := func(entry browserPackage) bool {
		library := entry.Name == facetPackage || entry.Name == clickyPackage
		if library {
			return slices.Contains(chained.Libraries, entry.Name)
		}
		_, present := r.Packages[entry.Name][entry.Version]
		return !present
	}
	if err := r.addBrowserPackages(root, chained.Directory, layers.BrowserPackages, owns); err != nil {
		return err
	}
	if err := r.addChainCatalog(layers.BrowserCatalog); err != nil {
		return err
	}
	if _, err := root.Stat("facet-runtime.json"); err == nil {
		return r.createLease(root)
	}
	return nil
}

func (r *NamedRuntime) addChainCatalog(raw json.RawMessage) error {
	var catalog struct{ Versions map[string]string }
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &catalog); err != nil {
			return fmt.Errorf("invalid browser export catalog: %w", err)
		}
	}
	if len(catalog.Versions) == 0 {
		return nil
	}
	if len(r.BrowserCatalog) > 0 {
		return fmt.Errorf("more than one runtime carries a browser export catalog")
	}
	for name, version := range catalog.Versions {
		if name == facetPackage || name == clickyPackage {
			continue
		}
		if _, ok := r.Packages[name][version]; !ok {
			return fmt.Errorf("browser exports reference missing package %s@%s", name, version)
		}
		r.Versions[name] = version
	}
	r.BrowserCatalog = raw
	return nil
}
