package main

import (
	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
)

const (
	remoteHelpHeading = "text-cyan-600 font-bold"
	remoteHelpCommand = "text-blue-500 font-bold"
	remoteHelpValue   = "text-amber-600"
	remoteHelpMuted   = "text-muted"
)

// helpSection appends a heading followed by "  term  description" rows.
func remoteHelpSection(doc api.Text, heading string, rows [][2]string) api.Text {
	doc = doc.NewLine().Append(heading, remoteHelpHeading).NewLine()
	for _, row := range rows {
		doc = doc.Append("  ").Append(remoteHelpPad(row[0], 10), remoteHelpValue).Append(row[1]).NewLine()
	}
	return doc
}

func remoteHelpPad(s string, width int) string {
	for len(s) < width {
		s += " "
	}
	return s
}

var remoteSteps = [][2]string{
	{"build", "build (gavel checkout), download, or take --binary for the runner's os/arch; runs with the binary step"},
	{"binary", "upload the built gavel only when its sha256 differs from the runner's"},
	{"authorize", "add this client's public key to the runner's authorized_keys"},
	{"host-key", "trust the runner's host key in ~/.gavel/known_hosts (read over your own ssh, no ssh-keyscan)"},
	{"install", "write the gavel ssh service; restart only when it or the binary changed, or it isn't running"},
	{"config", "save remote.runners.<name> in ~/.gavel.yaml, keeping comments"},
}

func remoteIntro() api.Text {
	doc := clicky.Text("Offload ").
		Append("gavel test", remoteHelpCommand).Append(" and ").Append("gavel lint", remoteHelpCommand).
		Append(" to a faster machine. A runner is a host running ").Append("gavel ssh serve", remoteHelpCommand).
		Append("; rules in a repo's ").Append(".gavel.yaml", remoteHelpValue).
		Append(" pick which frameworks and linters it runs, the rest stay local, and results merge into one run.").NewLine()
	doc = remoteHelpSection(doc, "Lifecycle:", [][2]string{
		{"add", "install gavel on a host over your normal ssh, authorize your key, trust its host key, save the runner"},
		{"update", "rebuild or download gavel and restart the runner only if the binary changed"},
		{"status", "handshake with each runner: reachable, authorized, version and protocol vs this gavel"},
		{"rm", "forget a runner, optionally uninstalling its service"},
	})
	doc = remoteHelpSection(doc, "Steps (add/update converge, each reports changed / unchanged / skipped):", remoteSteps)
	return doc.NewLine().Append("Use ", remoteHelpMuted).Append("--dry-run", remoteHelpValue).
		Append(" to see what would change, and ", remoteHelpMuted).Append("--only/--skip", remoteHelpValue).
		Append(" to pick steps. Running add again repairs a runner.", remoteHelpMuted)
}

const remoteExample = `# Set up a runner (builds for its os/arch when run from a gavel checkout)
gavel remote add builder me@builder.lan

# See what add would change, without changing anything
gavel remote add builder me@builder.lan --dry-run

# Route Go tests and golangci-lint to it in the repo's .gavel.yaml:
#   remote:
#     rules:
#       - runner: builder
#         frameworks: [go]
#         linters: [golangci-lint]
gavel test --lint                  # offloads per the rules
gavel test --remote builder        # offload everything selected
gavel test --no-remote             # run everything locally

# Keep it current and check it
gavel remote update builder
gavel remote status

# Check it can run this checkout's frameworks and linters, provisioning what it can
gavel remote doctor builder --fix`

func (RemoteAddOptions) Help() api.Textable {
	doc := clicky.Text("Install gavel on ").Append("<[user@]host[:sshport]>", remoteHelpValue).
		Append(" and register it as runner ").Append("<name>", remoteHelpValue).
		Append(". Bootstrap goes over your own ").Append("ssh", remoteHelpCommand).Append("/").Append("scp", remoteHelpCommand).
		Append(", so ~/.ssh/config, the agent and jump hosts apply. The binary is built with ").
		Append("make build-cross", remoteHelpCommand).Append(" from a gavel checkout, else the release matching this gavel is downloaded and checksum-verified.").NewLine()
	doc = remoteHelpSection(doc, "Steps:", remoteSteps)
	doc = doc.NewLine().Append("Client key:", remoteHelpHeading).NewLine().
		Append("  The runner accepts ed25519, ecdsa or ssh-rsa >= 3072-bit keys: ").Append("--identity", remoteHelpValue).
		Append(", else ~/.ssh/id_ed25519, else the first accepted ssh-agent key. When none is accepted, add asks on a terminal to run ").
		Append("ssh-keygen -t ed25519", remoteHelpCommand).Append(", which lets you pick a passphrase, then loads a protected key with ").
		Append("ssh-add", remoteHelpCommand).Append(". Without a terminal, ").Append("--create-key", remoteHelpValue).
		Append(" creates ~/.ssh/id_ed25519 with NO passphrase; add one afterwards with ").Append("ssh-keygen -p -f ~/.ssh/id_ed25519", remoteHelpCommand).
		Append(" and load it with ").Append("ssh-add", remoteHelpCommand).Append(". An existing ~/.ssh/id_ed25519 is never overwritten.").NewLine()
	return doc.NewLine().Append("The service is user-level (launchd / systemd --user) by default; ", remoteHelpMuted).
		Append("--system", remoteHelpValue).Append(" installs a root systemd unit via sudo.", remoteHelpMuted)
}

const remoteAddExample = `gavel remote add builder me@builder.lan
gavel remote add builder builder-alias --ssh-config ~/.ssh/work_config
gavel remote add builder me@builder.lan --dry-run
gavel remote add builder me@builder.lan --only authorize,host-key
gavel remote add builder me@builder.lan --create-key   # no terminal: create ~/.ssh/id_ed25519 without a passphrase
gavel remote add ci root@ci.lan --system --version v0.0.80`

func (RemoteUpdateOptions) Help() api.Textable {
	return clicky.Text("Rebuild or download gavel for runner ").Append("<name>", remoteHelpValue).
		Append(" and converge it: the binary is uploaded only when its sha256 differs, and the service restarts only then. ").
		Append("Reports the runner's version, commit and build time before and after, and fails if the runner still runs the old build.").NewLine().
		NewLine().Append("Default steps: ", remoteHelpMuted).Append("binary, install, config", remoteHelpValue).
		Append("; add ", remoteHelpMuted).Append("--only authorize,host-key", remoteHelpValue).Append(" to re-run those.", remoteHelpMuted)
}

const remoteUpdateExample = `gavel remote update builder
gavel remote update builder --dry-run
gavel remote update builder --version v0.0.80
gavel remote update builder --binary ./gavel_linux_amd64`

func (RemoteStatusOptions) Help() api.Textable {
	return clicky.Text("Handshake with every configured runner, or just ").Append("[name]", remoteHelpValue).
		Append(", and show whether it is reachable and authorized, its version, commit, build time, protocol and os/arch, ").
		Append("marked ").Append("✓ match", "text-green-600").Append(", ").Append("⚠ version mismatch", "text-amber-600").
		Append(", ").Append("✗ protocol mismatch", "text-red-600").Append(", ").Append("not authorized", "text-red-600").
		Append(" or ").Append("unreachable", "text-red-600").Append(".")
}

const remoteStatusExample = `gavel remote status
gavel remote status builder
gavel remote status --format json`

func (RemoteRemoveOptions) Help() api.Textable {
	return clicky.Text("Remove runner ").Append("<name>", remoteHelpValue).Append(" from ~/.gavel.yaml. With ").
		Append("--uninstall", remoteHelpValue).Append(", first stop and remove its gavel ssh service over ssh, so a failed uninstall can be retried.")
}

const remoteRemoveExample = `gavel remote rm builder
gavel remote rm builder --uninstall
gavel remote rm builder --uninstall --dry-run`
