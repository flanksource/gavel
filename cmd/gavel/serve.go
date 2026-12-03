package main

import (
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
	"github.com/flanksource/commons/logger"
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
	GavelPath            string `flag:"gavel-path" help:"gavel binary that push hooks and offloaded runs execute (default: this executable)"`
	AuthorizedKeys       string `flag:"authorized-keys" help:"File of SSH public keys allowed to connect, re-read on every connection (add keys with gavel ssh authorize)"`
	InsecureAcceptAnyKey bool   `flag:"insecure-accept-any-key" help:"Let any SSH key push and run code (trusted networks only)"`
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

The same server is the runner for .gavel.yaml remote rules: gavel test and
gavel lint push a snapshot commit to refs/gavel/offload/<id> and run it here
through the gavel-run command. Those refs never trigger the push pipeline.

Because pushed code runs here, the server only accepts the keys listed in
--authorized-keys (add one with gavel ssh authorize <pubkey-file>), and
refuses to start without it unless --insecure-accept-any-key is given.
Clients check the runner's version with the gavel-version command before
each offloaded run.`)
}

func init() {
	clicky.AddNamedCommand("serve", sshCmd, ServeOptions{}, runServe)
}

func runServe(opts ServeOptions) (any, error) {
	logger.Infof("gavel %s", gavelVersionBanner())

	srv, err := serve.NewServer(serve.Options{
		Host:        opts.Host,
		Port:        opts.Port,
		HostKeyPath: opts.HostKeyPath,
		RepoDir:     opts.RepoDir,
		GavelPath:   opts.GavelPath,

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
