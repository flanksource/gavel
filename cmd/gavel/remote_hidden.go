package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"github.com/flanksource/commons/xdg"

	"github.com/spf13/cobra"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"

	"github.com/flanksource/commons-db/connection"
	dbcontext "github.com/flanksource/commons-db/context"

	"github.com/flanksource/gavel/fixtures/kinds/dbconn"
	"github.com/flanksource/gavel/remote/provision"
	"github.com/flanksource/gavel/remote/runner"
	"github.com/flanksource/gavel/utils"
	"github.com/flanksource/gavel/verify"
)

// newRemoteGlobCommand is the command a runner's gavel expands sync.down
// with; it prints only the NUL-terminated matches on stdout.
func newRemoteGlobCommand() *cobra.Command {
	return &cobra.Command{
		Use: runner.GlobCommand + " <root> <pattern...>", Hidden: true, DisableFlagParsing: true, SilenceUsage: true, Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runner.RunGlobCommand(args, os.Stdout)
		},
	}
}

// newRemoteRSHCommand is the remote shell rsync (-e) and git (ext::) reach
// a runner through. It runs the command with no provisioning, so it never
// writes to stdout itself.
func newRemoteRSHCommand() *cobra.Command {
	return &cobra.Command{
		Use: runner.RSHCommand + " <config-dir> <runner> <command...>", Hidden: true, DisableFlagParsing: true, SilenceUsage: true, Args: cobra.MinimumNArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			resolver, err := newRunnerResolver(args[0])
			if err != nil {
				return err
			}
			driver, err := resolver.Open(cmd.Context(), args[1])
			if err != nil {
				return err
			}
			code, err := runner.RSH(cmd.Context(), driver, args[2:], os.Stdin, os.Stdout, os.Stderr)
			if err != nil {
				return err
			}
			os.Exit(code)
			return nil
		},
	}
}

// newRunnerResolver resolves the runners configured for workDir, from its
// .gavel.yaml layers; runners sync its workspace: its git root, else workDir
// itself.
func newRunnerResolver(workDir string) (*runner.Resolver, error) {
	dir, err := filepath.Abs(workDir)
	if err != nil {
		return nil, fmt.Errorf("resolve the work dir %q: %w", workDir, err)
	}
	root := utils.FindGitRoot(dir)
	if root == "" {
		root = dir
	}
	loaded, err := verify.LoadGavelConfig(dir)
	if err != nil {
		return nil, err
	}
	cfg := loaded.Remote
	self, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("find the gavel executable: %w", err)
	}
	cache, err := xdg.CacheDir("gavel", "runner-bin")
	if err != nil {
		return nil, fmt.Errorf("resolve runner cache: %w", err)
	}
	return runner.NewResolver(cfg, runner.Options{
		ConfigDir: dir, WorkDir: root, Executable: self, KubeClient: kubeClientFor(root),
		Reload: func() (verify.RemoteConfig, error) {
			loaded, err := verify.LoadGavelConfig(dir)
			return loaded.Remote, err
		},
		Binary: provision.BinaryOptions{LocalVersion: version, CacheDir: cache,
			BaseURL: provision.DefaultReleaseBaseURL, HTTPClient: http.DefaultClient, Runner: provision.ExecRunner{}},
	}), nil
}

// kubeClientFor resolves a kubernetes runner's connection:// ref against the
// connection catalog workDir sees; without one it uses the runner's context
// of the local kubeconfig, "" for its current context.
func kubeClientFor(workDir string) runner.KubeClientFunc {
	return func(ctx context.Context, cfg verify.KubernetesRunner) (runner.KubeClient, error) {
		ref := cfg.Connection
		if ref == "" {
			loader := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(clientcmd.NewDefaultClientConfigLoadingRules(),
				&clientcmd.ConfigOverrides{CurrentContext: cfg.Context})
			config, err := loader.ClientConfig()
			if err != nil {
				return runner.KubeClient{}, err
			}
			namespace, _, err := loader.Namespace()
			if err != nil {
				return runner.KubeClient{}, err
			}
			clientset, err := kubernetes.NewForConfig(config)
			return runner.KubeClient{Clientset: clientset, Config: config, Namespace: namespace}, err
		}
		catalog, err := dbconn.Catalog(workDir, dbconn.Options{})
		if err != nil {
			return runner.KubeClient{}, err
		}
		dbctx := catalog.Attach(dbcontext.NewContext(ctx))
		clientset, config, err := connection.KubernetesConnection{KubeconfigConnection: connection.KubeconfigConnection{ConnectionName: ref}}.Populate(dbctx, false)
		if err != nil {
			return runner.KubeClient{}, err
		}
		namespace, err := connection.KubernetesNamespace(dbctx, ref)
		return runner.KubeClient{Clientset: clientset, Config: config, Namespace: namespace}, err
	}
}
