package main

import (
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"syscall"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/commons/properties"
	"github.com/flanksource/gavel/serve"
)

// gavelVersionBanner returns the same version string printed by
// `gavel version`. Shared by `gavel ssh serve` startup and the rendered
// post-receive hook so both show the same build identifiers.
func gavelVersionBanner() string {
	return fmt.Sprintf("%s (commit: %s, built: %s, go: %s)",
		version, commit, date, runtime.Version())
}

type ServeOptions struct {
	Port                 int    `flag:"port" help:"SSH server port" default:"2222"`
	Host                 string `flag:"host" help:"Listen address" default:"0.0.0.0"`
	HostKeyPath          string `flag:"host-key" help:"Path to SSH host key (default: ~/.gavel/ssh_host_key)"`
	RepoDir              string `flag:"repo-dir" help:"Directory for cached bare repos (default: ~/.gavel/repos)"`
	RepoCacheMaxSize     string `flag:"repo-cache-max-size" help:"Git object cache size target per offload repository (e.g. 1GiB, 0 uses age-based cleanup)"`
	GavelPath            string `flag:"gavel-path" help:"gavel binary that push hooks and offloaded runs execute (default: this executable)"`
	AuthorizedKeys       string `flag:"authorized-keys" help:"File of SSH public keys allowed to connect, re-read on every connection (add keys with gavel ssh authorize)"`
	InsecureAcceptAnyKey bool   `flag:"insecure-accept-any-key" help:"Let any SSH key push and run code (trusted networks only)"`
	HTTPListen           string `flag:"http-listen" help:"Also serve git pushes over smart HTTP on this address (e.g. 127.0.0.1:8022), for an authenticating proxy in front of it"`
	HTTPTokenFile        string `flag:"http-token-file" help:"File holding the bearer token every HTTP push must carry (required with --http-listen)"`
	HTTPPublicURL        string `flag:"public-url" help:"Override the HTTPS origin used for authenticated push run URLs"`
	NoSSH                bool   `flag:"no-ssh" help:"Serve only --http-listen, as a sidecar behind an HTTP proxy"`
	PushConfig           string `flag:"push-config" help:"YAML file of kinds: {<kind>: <command template>} that replace the pushed repository's .gavel.yaml ssh commands; a push must name one with -o gavel.kind"`
}

func (o ServeOptions) Help() api.Textable {
	return clicky.Text(`Start an SSH server that accepts git push and runs gavel test --lint.

Developers add this as a git remote and push to trigger linting and tests:

  gavel ssh serve --port 2222

Then from any project:

  git remote add gavel ssh://localhost:2222/myproject
  git push gavel HEAD:main

Results stream back in real-time. The run happens after the push is
accepted, so a failing run does not reject the push; git push still exits 0.
Repos are cached for fast incremental pushes.

Push options steer the run, mirroring the fields of a remote job; each may be
repeated, one value per option, and an unknown gavel.* option fails the push:

  git push -o gavel.kind=test -o gavel.tags=smoke -o gavel.paths=pkg/a gavel HEAD:main
  git push -o gavel.kind=lint -o gavel.linters=golangci-lint gavel HEAD:main
  git push -o gavel.gate=true gavel HEAD:main   # run before accepting; reject on failure

  gavel.kind=test|lint  gavel.frameworks  gavel.linters  gavel.tags  gavel.paths
  gavel.changedFiles  gavel.focus  gavel.timeout  gavel.extraArgs  gavel.bench  gavel.gate

The pushed repository's .gavel.yaml may replace gavel test and gavel lint with
ssh.test and ssh.lint shell templates over those selectors, each value
shell-quoted, e.g.:

  ssh:
    test: oipa-cli test --deploy-tree {{.Dir}} {{with .Tags}}--labels {{.}}{{end}} {{.Paths}}

--http-listen also accepts pushes over git's smart-HTTP protocol (push only),
each carrying the --http-token-file token as a bearer token; --no-ssh serves
only HTTP, as a sidecar behind an authenticating proxy does:

  gavel ssh serve --no-ssh --http-listen 127.0.0.1:8022 --http-token-file /var/run/gavel/token
  git -c http.extraHeader="Authorization: Bearer $TOKEN" push http://127.0.0.1:8022/rules.git HEAD:main

The proxy may name the pusher (X-Gavel-User) and the environment it
authorized the push for (X-Gavel-Environment); jobs get them as
GAVEL_PUSH_USER and GAVEL_PUSH_ENVIRONMENT, and templates as {{.Environment}}.

--push-config replaces the pushed repository's commands with the server's
own, one shell template per kind; a push must then name a kind:

  kinds:
    deploy: oipa-cli deploy {{.Dir}} --context {{.Environment}}

Each job prints one machine-readable line when it ends, which a client reads
from git's "remote: " output:

  gavel-result {"kind":"deploy","ref":"refs/heads/x","sha":"…","status":"passed","exitCode":0,"durationMs":1234}

status is passed, failed, or rejected for a push refused before any job ran.
A job may write one JSON object (at most 32KiB) to $GAVEL_RESULT_FILE; it is
the line's "detail".

The same server is the runner for .gavel.yaml remote rules: gavel test and
gavel lint push a snapshot commit to refs/gavel/offload/<id> in the bare repo
of the client's git origin and run it here through gavel __run-job over the
gavel-exec session, which runs only allowlisted gavel subcommands. Those refs
never trigger the push pipeline. The server keeps the code in workspaces
under ~/.gavel/work, managed by the gavel __workspace subcommand:

  workspaces/<owner>/<repo>/<name>/src   one per origin and branch; gavel remote
                                         sync, exec and fixture steps use it
  jobs/<owner>/<repo>/pool-<n>/src       one worktree per offload run at a time,
                                         kept for the same key's next run with
                                         only its node_modules

A daily sweep removes workspaces and pool worktrees unused for 14 days, and
one-shot job worktrees left behind for 48 hours, never one a running
gavel-exec command holds.

Because pushed code runs here, the server only accepts the keys listed in
--authorized-keys (add one with gavel ssh authorize <pubkey-file>), and
refuses to start without it unless --insecure-accept-any-key is given.

Set GAVEL_PROXY_SOCKET to the absolute path of a local gavel-proxy Unix
socket to run nothing here: gavel-proxy manages the repositories, workspaces
and jobs, and authorizes each request by the client's verified SSH key instead
of --authorized-keys. This mode serves SSH only.

Clients check the runner's version with the gavel-version command before
each offloaded run.`)
}

func init() {
	clicky.AddNamedCommand("serve", sshCmd, ServeOptions{}, runServe)
}

func runServe(opts ServeOptions) (any, error) {
	logger.Infof("gavel %s", gavelVersionBanner())
	maxBytes, err := parseRepoCacheMaxSize(opts.RepoCacheMaxSize)
	if err != nil {
		return nil, err
	}

	var httpToken string
	if opts.HTTPTokenFile != "" {
		data, err := os.ReadFile(opts.HTTPTokenFile)
		if err != nil {
			return nil, fmt.Errorf("--http-token-file: %w", err)
		}
		if httpToken = strings.TrimSpace(string(data)); httpToken == "" {
			return nil, fmt.Errorf("--http-token-file %s is empty", opts.HTTPTokenFile)
		}
	}
	srv, err := serve.NewServer(serve.Options{
		ProxySocket:       os.Getenv(serve.ProxySocketEnv),
		HTTPListen:        opts.HTTPListen,
		HTTPToken:         httpToken,
		HTTPPublicURL:     opts.HTTPPublicURL,
		DisableSSH:        opts.NoSSH,
		PushConfig:        opts.PushConfig,
		Host:              opts.Host,
		Port:              opts.Port,
		HostKeyPath:       opts.HostKeyPath,
		RepoDir:           opts.RepoDir,
		RepoCacheMaxBytes: maxBytes,
		GavelPath:         opts.GavelPath,

		AuthorizedKeys:       opts.AuthorizedKeys,
		InsecureAcceptAnyKey: opts.InsecureAcceptAnyKey,
		Version:              version,
		Commit:               commit,
		Built:                date,
	})
	if err != nil {
		return nil, err
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sig
		logger.Infof("Shutting down SSH server...")
		srv.Close()
	}()

	return nil, srv.ListenAndServe()
}

func parseRepoCacheMaxSize(value string) (int64, error) {
	if value == "" {
		return 0, nil
	}
	bytes, err := properties.ParseBytes(value)
	if err != nil {
		return 0, fmt.Errorf("--repo-cache-max-size: %w", err)
	}
	if bytes < 0 {
		return 0, fmt.Errorf("--repo-cache-max-size must be nonnegative")
	}
	return bytes, nil
}
