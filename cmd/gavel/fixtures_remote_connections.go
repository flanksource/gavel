package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"slices"
	"strings"

	"github.com/flanksource/commons-db/connection/crd"
	dbcontext "github.com/flanksource/commons-db/context"

	"github.com/flanksource/gavel/fixtures"
	"github.com/flanksource/gavel/fixtures/kinds/dbconn"
	"github.com/flanksource/gavel/remote/runnerapi"
)

// connectionShipment ships a detached run's connections: resolved in the
// host's catalog as WorkDir sees it, written into the run's private dir on
// the runner as the gavel app connection layer of XDG_CONFIG_HOME=<private>/config.
type connectionShipment struct {
	Runner  runnerapi.Runner
	WorkDir string
	Tree    *fixtures.FixtureNode
	Needs   fixtures.ConnectionNeeds
	Private string
}

// ship copies every needed connection to the runner and returns the env the
// run reads them with; nil when the fixture needs none.
func (s connectionShipment) ship(ctx context.Context) (map[string]string, error) {
	refs, err := s.refs()
	if err != nil || len(refs) == 0 {
		return nil, err
	}
	set, err := fixtureConnectionSet(s.Tree).Render(map[string]any{})
	if err != nil {
		return nil, err
	}
	catalog, err := fixtures.StepConnectionCatalog(ctx, fixtures.CatalogRequest{WorkDir: s.WorkDir, Set: set})
	if err != nil {
		return nil, fmt.Errorf("open the host's connection catalog: %w", err)
	}
	dir := path.Join(s.Private, "config", dbconn.DefaultApp, "connections")
	for i, ref := range refs {
		if err := s.shipOne(ctx, shipConnection{catalog: catalog, ref: ref, remote: path.Join(dir, fmt.Sprintf("%02d.json", i))}); err != nil {
			return nil, err
		}
	}
	return map[string]string{"XDG_CONFIG_HOME": path.Join(s.Private, "config")}, nil
}

// refs are Needs.Refs and every host connection of Needs.Types.
func (s connectionShipment) refs() ([]string, error) {
	refs := slices.Clone(s.Needs.Refs)
	if len(s.Needs.Types) == 0 {
		return refs, nil
	}
	catalog, err := dbconn.Catalog(s.WorkDir, dbconn.Options{})
	if err != nil {
		return nil, err
	}
	all, err := catalog.ListConnections()
	if err != nil {
		return nil, fmt.Errorf("list the host's connections: %w", err)
	}
	for _, c := range all {
		ref := "connection://" + strings.TrimPrefix(c.Namespace+"/"+c.Name, "/")
		if slices.Contains(s.Needs.Types, c.Type) && !slices.Contains(refs, ref) {
			refs = append(refs, ref)
		}
	}
	return refs, nil
}

type shipConnection struct {
	catalog     dbcontext.Context
	ref, remote string
}

func (s connectionShipment) shipOne(ctx context.Context, c shipConnection) error {
	inline, err := fixtures.ResolveHostConnection(c.catalog, c.ref)
	if err != nil {
		return fmt.Errorf("connection %s: resolve on the host for runner %s: %w", c.ref, s.Runner.Name(), err)
	}
	if err := checkShippable(c.ref, inline); err != nil {
		return fmt.Errorf("%w; runner %s cannot use it", err, s.Runner.Name())
	}
	data, err := connectionFile(inline)
	if err != nil {
		return fmt.Errorf("connection %s: %w", c.ref, err)
	}
	return copyPrivateFile(ctx, privateFile{Runner: s.Runner, Data: data, Remote: c.remote})
}

// checkShippable refuses a connection that works only on the host: a
// kubernetes connection on the host's kubeconfig file or default kubeconfig,
// and an azure connection without a client secret (the host's az login).
func checkShippable(ref string, inline map[string]any) error {
	switch inline["type"] {
	case "kubernetes":
		kubeconfig := envVarValue(inline, "certificate")
		if kubeconfig == "" {
			return fmt.Errorf("connection %s has no kubeconfig of its own: it uses the host's default kubeconfig", ref)
		}
		if !strings.Contains(kubeconfig, "\n") && (strings.HasPrefix(kubeconfig, "/") || strings.HasPrefix(kubeconfig, "~")) {
			return fmt.Errorf("connection %s names the host kubeconfig file %s", ref, kubeconfig)
		}
	case "azure":
		if envVarValue(inline, "password") == "" {
			return fmt.Errorf("connection %s has no client secret: it relies on the host's az login", ref)
		}
	}
	return nil
}

func envVarValue(inline map[string]any, key string) string {
	if field, ok := inline[key].(map[string]any); ok {
		value, _ := field["value"].(string)
		return value
	}
	value, _ := inline[key].(string)
	return value
}

// connectionFile is inline (ResolveHostConnection) as a connection file of
// the commons-db store: apiVersion, kind, metadata and spec.
func connectionFile(inline map[string]any) ([]byte, error) {
	spec, metadata := map[string]any{}, map[string]any{}
	for key, value := range inline {
		if key == "name" || key == "namespace" {
			metadata[key] = value
			continue
		}
		spec[key] = value
	}
	if metadata["name"] == nil {
		return nil, fmt.Errorf("the resolved connection has no name")
	}
	return json.MarshalIndent(map[string]any{"apiVersion": crd.APIVersion, "kind": crd.Kind, "metadata": metadata, "spec": spec}, "", "  ")
}

// fixtureConnectionSet is the fixture's `connections:`, which the host
// catalog resolves its named references through.
func fixtureConnectionSet(tree *fixtures.FixtureNode) *fixtures.ConnectionSet {
	if tree == nil {
		return nil
	}
	if tree.Test != nil && tree.Test.Connections != nil {
		return tree.Test.Connections
	}
	for _, child := range tree.Children {
		if set := fixtureConnectionSet(child); set != nil {
			return set
		}
	}
	return nil
}

// privateFile is one file written to the runner with mode 0600.
type privateFile struct {
	Runner runnerapi.Runner
	Data   []byte
	Remote string
}

// copyPrivateFile writes Data to Remote through a 0600 local file removed
// once copied.
func copyPrivateFile(ctx context.Context, f privateFile) error {
	local, err := os.CreateTemp("", "gavel-remote-run-*")
	if err != nil {
		return err
	}
	defer os.Remove(local.Name())
	if _, err := local.Write(f.Data); err != nil {
		return fmt.Errorf("stage %s: %w", f.Remote, err)
	}
	if err := local.Close(); err != nil {
		return err
	}
	if err := f.Runner.CopyFile(ctx, local.Name(), f.Remote, 0o600); err != nil {
		return fmt.Errorf("copy %s to runner %s: %w", f.Remote, f.Runner.Name(), err)
	}
	return nil
}
