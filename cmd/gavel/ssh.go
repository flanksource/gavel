package main

import (
	"fmt"
	"os"

	"github.com/flanksource/gavel/serve"
	"github.com/spf13/cobra"
)

var sshCmd = &cobra.Command{
	Use:   "ssh",
	Short: "SSH git-push backend commands",
	Long: `Manage the gavel SSH git-push backend.

Subcommands:
  serve      Run the SSH server in the foreground
  install    Install (or --uninstall) the server as a user-level launchd/systemd
             service, or a root systemd unit with --system
  authorize  Allow an SSH public key to connect (appends to <data>/authorized_keys)
  host-key   Print the runner's SSH host public key, generating it when missing

gavel remote add/update/rm runs these over ssh from a client; see gavel remote --help.`,
}

// sshHookCmd is the receive hook git runs in a gavel ssh serve repository.
var sshHookCmd = &cobra.Command{
	Use:   "hook <" + serve.HookPreReceive + "|" + serve.HookPostReceive + ">",
	Short: "Run a gavel ssh serve repository's receive hook (invoked by git)",
	Long: `Run the receive hook git invokes in a bare repository of gavel ssh serve.

pre-receive refuses invalid gavel.* push options and, with -o gavel.gate=true,
runs the push's jobs and rejects the push when one fails. post-receive runs the
jobs of an ungated push after it lands.`,
	Hidden: true,
	Args:   cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		self, err := os.Executable()
		if err != nil {
			fmt.Fprintf(os.Stderr, "gavel %s hook: resolve gavel binary: %v\n", args[0], err)
			os.Exit(1)
		}
		os.Exit(serve.HookMain(cmd.Context(), args[0], serve.HookShim{GavelPath: self, PushConfig: sshHookPushConfig}))
	},
}

// sshHookPushConfig is the server's --push-config, which the hook shim passes on.
var sshHookPushConfig string

func init() {
	rootCmd.AddCommand(sshCmd)
	sshHookCmd.Flags().StringVar(&sshHookPushConfig, "push-config", "", "the server's push config file")
	sshCmd.AddCommand(sshHookCmd)
}
