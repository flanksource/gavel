package main

import "github.com/spf13/cobra"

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

func init() {
	rootCmd.AddCommand(sshCmd)
}
