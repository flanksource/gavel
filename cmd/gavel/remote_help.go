package main

import (
	"fmt"

	"github.com/flanksource/clicky"
	"github.com/flanksource/clicky/api"
)

const (
	remoteHelpHeading = "text-cyan-600 font-bold"
	remoteHelpCommand = "text-blue-500 font-bold"
	remoteHelpValue   = "text-amber-600"
	remoteHelpMuted   = "text-muted"
)

// remoteHelpSection appends a heading followed by "  term  description" rows.
func remoteHelpSection(doc api.Text, heading string, rows [][2]string) api.Text {
	doc = doc.NewLine().Append(heading, remoteHelpHeading).NewLine()
	width := 0
	for _, row := range rows {
		width = max(width, len(row[0]))
	}
	for _, row := range rows {
		doc = doc.Append("  ").Append(fmt.Sprintf("%-*s  ", width, row[0]), remoteHelpValue).Append(row[1]).NewLine()
	}
	return doc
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
		Append(" to a faster machine, and run fixture steps elsewhere. Rules in a repo's ").Append(".gavel.yaml", remoteHelpValue).
		Append(" pick which frameworks and linters a runner takes, the rest stay local, and results merge into one run; a fixture step picks one with ").
		Append("runsOn: <runner>", remoteHelpValue).Append(".").NewLine()
	doc = remoteHelpSection(doc, "Runner kinds (--runtime):", [][2]string{
		{"ssh", "standalone Gavel SSH runner or hosted workspace via ssh://ws@host"},
		{"docker", "a docker or podman (--runtime podman) container gavel starts, syncs and execs into"},
		{"kubernetes", "a bare pod in a kubeconfig context or a kubernetes connection"},
		{"https", "a gavel endpoint reached by git push; takes test and lint offload, not fixture steps"},
	})
	doc = remoteHelpSection(doc, "Lifecycle:", [][2]string{
		{"add", "ssh: install gavel over your normal ssh and save the runner; others: write its config"},
		{"edit", "change a runner's config; list shows them all"},
		{"update", "ssh: rebuild or download gavel, restarting only on change; docker: recreate and provision; kubernetes: recreate from the image"},
		{"status", "which runners can take work, a gavel-proxy builder's job slots, queue and your jobs on it; --watch keeps it up to date"},
		{"attach", "follow a job on a gavel-proxy builder again, running or ended; needs its HTTPS API"},
		{"start/stop", "docker/kubernetes: start or stop the container or pod"},
		{"sync/exec", "sync into the origin+branch workspace or run a command there (standalone SSH runs Gavel subcommands). Shell supports hosted SSH, Docker and Kubernetes"},
		{"workspaces", "list a runner's workspaces; workspaces rm removes one"},
		{"rm", "forget a runner, optionally uninstalling an ssh runner's service"},
	})
	doc = remoteHelpSection(doc, "ssh steps (add/update converge, each reports changed / unchanged / skipped):", remoteSteps)
	return doc.NewLine().Append("Use ", remoteHelpMuted).Append("--dry-run", remoteHelpValue).
		Append(" to see what would change, and ", remoteHelpMuted).Append("--only/--skip", remoteHelpValue).
		Append(" to pick steps. Running add again repairs an ssh runner.", remoteHelpMuted)
}

const remoteExample = `# Set up an ssh runner (builds for its os/arch when run from a gavel checkout)
gavel remote add builder me@builder.lan

# See what add would change, without changing anything
gavel remote add builder me@builder.lan --dry-run

# A docker runner, started now; a kubernetes one in the repo's .gavel.yaml
gavel remote add linux --runtime docker --image golang:1.24 --yes --start
gavel remote add pods --runtime kubernetes --context kind-dev --namespace ci --image ghcr.io/flanksource/gavel-runner:latest --project --yes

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
	doc := clicky.Text("Add runner ").Append("<name>", remoteHelpValue).Append(". On a terminal with no other arguments, a form asks for its runtime and fields. ").
		Append("--runtime docker|podman|kubernetes", remoteHelpValue).Append(" writes a container or pod runner (").Append("--start", remoteHelpValue).
		Append(" starts it), ").Append("--runtime https --url", remoteHelpValue).Append(" an https endpoint; ").
		Append("--project", remoteHelpValue).Append(" writes the repository's .gavel.yaml instead of ~/.gavel.yaml.").NewLine().NewLine().
		Append("ssh", remoteHelpHeading).Append(" (the default with a host): install gavel on ").Append("<[user@]host[:sshport]>", remoteHelpValue).
		Append(" and register it as runner ").Append("<name>", remoteHelpValue).
		Append(". Bootstrap goes over your own ").Append("ssh", remoteHelpCommand).Append("/").Append("scp", remoteHelpCommand).
		Append(", so ~/.ssh/config, the agent and jump hosts apply. The binary is built with ").
		Append("make build-cross", remoteHelpCommand).Append(" from a gavel checkout, else the release matching this gavel is downloaded and checksum-verified.").NewLine()
	doc = remoteHelpSection(doc, "Steps:", remoteSteps)
	doc = doc.NewLine().Append("gavel-proxy builder:", remoteHelpHeading).NewLine().
		Append("  When one listens on ").Append("--port", remoteHelpValue).
		Append(", nothing is installed: its host key is trusted and it is saved with ").Append("proxy: true", remoteHelpValue).Append(" and its API.").NewLine()
	doc = doc.NewLine().Append("Client key:", remoteHelpHeading).NewLine().
		Append("  The runner accepts ed25519, ecdsa or ssh-rsa >= 3072-bit keys: ").Append("--identity", remoteHelpValue).
		Append(", else ~/.ssh/id_ed25519, else the first accepted ssh-agent key. When none is accepted, add asks on a terminal to run ").
		Append("ssh-keygen -t ed25519", remoteHelpCommand).Append(", which lets you pick a passphrase, then loads a protected key with ").
		Append("ssh-add", remoteHelpCommand).Append(". Without a terminal, ").Append("--create-key", remoteHelpValue).
		Append(" creates ~/.ssh/id_ed25519 with NO passphrase; add one afterwards with ").Append("ssh-keygen -p -f ~/.ssh/id_ed25519", remoteHelpCommand).
		Append(" and load it with ").Append("ssh-add", remoteHelpCommand).Append(". An existing ~/.ssh/id_ed25519 is never overwritten.").NewLine()
	return doc.NewLine().Append("The service is user-level (launchd / systemd --user) by default; ", remoteHelpMuted).
		Append("--system", remoteHelpValue).Append(" installs a systemd unit or macOS LaunchDaemon that starts at boot, via sudo.", remoteHelpMuted)
}

const remoteAddExample = `gavel remote add                                       # on a terminal: a form
gavel remote add builder me@builder.lan
gavel remote add builder builder-alias --ssh-config ~/.ssh/work_config
gavel remote add builder me@builder.lan --dry-run
gavel remote add builder me@builder.lan --only authorize,host-key
gavel remote add builder me@builder.lan --create-key   # no terminal: create ~/.ssh/id_ed25519 without a passphrase
gavel remote add ci root@ci.lan --system --version v0.0.80
gavel remote add linux --runtime docker --image golang:1.24 --yes --start
gavel remote add pods --runtime kubernetes --context kind-dev --namespace ci --image ghcr.io/flanksource/gavel-runner:latest --project --yes
gavel remote add hosted --runtime https --url https://ci.example/gavel --yes`

func (RemoteEditOptions) Help() api.Textable {
	return clicky.Text("Change runner ").Append("<name>", remoteHelpValue).
		Append(": on a terminal a form starts from its configuration, otherwise only the flags given change. An ssh runner's ").
		Append("--url", remoteHelpValue).Append(", ").Append("--identity", remoteHelpValue).Append(", ").Append("--sync-down", remoteHelpValue).
		Append(" and env change; reinstall it with ").Append("gavel remote update", remoteHelpCommand).Append(". A started container or pod keeps running its old spec until ").
		Append("gavel remote start <name> --recreate", remoteHelpCommand).Append(".")
}

const remoteEditExample = `gavel remote edit linux
gavel remote edit linux --image golang:1.25 --yes
gavel remote edit builder --identity ~/.ssh/ci_ed25519 --yes`

func (RemoteUpdateOptions) Help() api.Textable {
	return clicky.Text("ssh: rebuild or download gavel for runner ").Append("<name>", remoteHelpValue).
		Append(" and converge it: the binary is uploaded only when its sha256 differs, and the service restarts only then or when it still runs another build. ").
		Append("The new gavel first checks that its service will install. If the update then fails, the previous gavel is put back and restarted.").NewLine().
		NewLine().Append("A gavel-proxy builder is updated with this machine's ").Append("gavel-proxy install --update", remoteHelpCommand).
		Append(" (v0.0.26 or newer), which takes only ").Append("--binary, --version, --ssh-port and --dry-run", remoteHelpValue).
		Append(". One on Kubernetes is updated with its Helm chart.").NewLine().
		NewLine().Append("Default steps: ", remoteHelpMuted).Append("binary, install, config", remoteHelpValue).
		Append("; add ", remoteHelpMuted).Append("--only authorize,host-key", remoteHelpValue).Append(" to re-run those.", remoteHelpMuted).NewLine().
		NewLine().Append("docker/kubernetes: recreate the container or pod from the current config and provision gavel on it. An https runner has nothing to update.")
}

const remoteUpdateExample = `gavel remote update builder
gavel remote update builder --dry-run
gavel remote update builder --version v0.0.80
gavel remote update builder --binary ./gavel_linux_amd64
gavel remote update linux`

func (RemoteStatusOptions) Help() api.Textable {
	return clicky.Text("Show whether every configured runner, or just ").Append("[name]", remoteHelpValue).Append(", can take work: ").
		Append("✓", "text-green-600").Append(" it can, also when only its gavel version differs, ").Append("⚠", "text-amber-600").Append(" in part, ").
		Append("✗", "text-red-600").Append(" it cannot, with the reason and what to do about it beneath. A runner that does not answer is given up after 10 seconds.").NewLine().NewLine().
		Append("A gavel-proxy builder also has its job slots in use, how many jobs wait for one, and your jobs of this repository with their place in line. ").
		Append("Follow one with ").Append("gavel remote attach <job>", remoteHelpCommand).Append(".").NewLine().NewLine().
		Append("--details", remoteHelpValue).Append(" adds each runner's gavel version, commit, build date, protocol, platform and addresses, and whole errors. ").
		Append("--watch", remoteHelpValue).Append(" keeps the status up to date until Ctrl-C, on a terminal only. ").
		Append("--format json", remoteHelpValue).Append(" always has every field.")
}

const remoteStatusExample = `gavel remote status
gavel remote status --watch
gavel remote status --details
gavel remote status builder
gavel remote status --format json`

func (RemoteRemoveOptions) Help() api.Textable {
	return clicky.Text("Remove runner ").Append("<name>", remoteHelpValue).Append(" from ~/.gavel.yaml, or with ").
		Append("--project", remoteHelpValue).Append(" the repository's .gavel.yaml. A container or pod is left as is: stop it first with ").
		Append("gavel remote stop", remoteHelpCommand).Append(". For an ssh runner, ").
		Append("--uninstall", remoteHelpValue).Append(" first stops and removes its gavel ssh service over ssh, so a failed uninstall can be retried. It is refused for a gavel-proxy builder, which keeps its gavel.")
}

const remoteRemoveExample = `gavel remote rm builder
gavel remote rm builder --uninstall
gavel remote rm builder --uninstall --dry-run
gavel remote stop linux && gavel remote rm linux`
