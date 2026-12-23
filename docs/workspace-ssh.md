# SSH into a private workspace

Gavel Proxy opens an interactive terminal or executes a command inside a Substrate actor. Each organization, repository, user and workspace name has its own checkout under `/workspace/src` and writable caches under `/cache`. Only one session can hold the workspace at a time.

## Operator setup

Use an existing Substrate installation with external volumes enabled. Install the matching Gavel Proxy CSI node plugin on eligible nodes and use a runner image with Bash, Zsh and the updated Gavel binary. Set the shell in the Gavel Proxy control configuration. Omitting the setting selects Bash.

```yaml
workspace:
  shell: zsh
```

The proxy validates the setting at startup. The selected executable must exist in the runner image.

On a Clerk-enabled Gavel installation with the Substrate sandbox configured, set the following Helm values.

```yaml
workspace:
  substrate:
    enabled: true
    proxyURL: https://control.example.com
    secretName: workspace-credentials
    audience: gavel-proxy
```

The Secret must contain an Ed25519 PKCS#8 private key in `signing.pem`, a random whitespace-free `service-token` of at least 32 characters and `redis-url` for the proxy checkpoint stream. Keep the signing key in Gavel. Configure the proxy with the corresponding public key and Gavel's public HTTPS origin as issuer. Use a separate node token for CSI status. Verify the proxy SSH host key before connecting.

The control service verifies SSH key possession and sends the SHA-256 fingerprint to `POST /api/proxy/ssh/lookup`. For each channel it sends the fingerprint or user JWT, repository, workspace and requested scope to `POST /api/proxy/token/exchange`. Both routes require the service credential. Gavel verifies membership and access and returns a signed channel grant. Actor binding also returns separate workspace and cache grants. Shell, creation, removal, unrestricted exec and restricted exec are separate permissions.

Each access JWT includes `remainingBudget` with the ledger epoch, sequence, policy version, observation time and available units per bucket. The snapshot can be stale immediately. The proxy reserves against live Redis balances and returns unused capacity on settlement. Gavel consumes ordered checkpoints from `gavel:{<org UUID>}:checkpoints`, stores them in `proxy_usage_history` and commits its cursor before acknowledging the stream. Investigate sequence gaps or epoch changes before permitting more work.

Enable this configuration only after draining old sessions and migrating any existing actor, volume and sticky records. The new proxy uses its own database. Do not start it against an empty registry on nodes containing retained volumes.

The same proxy can give runs their organization's caches: set `sandbox.substrate.cache.enabled` too. See [shared caches](sandbox.md#agent-substrate).

## Grant access

An organization administrator signed into the hosted CLI can grant access to a member's registered SSH key or issue a token. Use repository, user and key UUIDs. Omitting `--key` returns a token once. Store it securely. Grants expire after one hour by default.

```sh
gavel workspace-access grant "$REPO_ID" "$USER_ID" --key "$KEY_ID" --create --shell --exec --remove --ttl 8h
gavel workspace-access grant "$REPO_ID" "$USER_ID" --workspace feature-a --command pwd --command 'uname -m'
gavel workspace-access revoke "$GRANT_ID"
```

Each credential has independent permissions. The restricted commands are exactly `pwd`, `id` and `uname -m`. Either `--shell` or unrestricted `--exec` permits arbitrary code execution as the guest user. Only grant these to trusted users. Active sessions periodically recheck access and end at credential expiry or the proxy timeout.

## Connect

Configure an SSH runner using the special username `ws`. This example uses the SSH agent and an illustrative external SSH port.

```yaml
remote:
  runners:
    builder:
      ssh:
        url: ssh://ws@builder.example.com:2222/acme/app
```

Run these commands from the corresponding Git checkout. The first shell seeds the workspace from the hosted ref. A named workspace without a ref uses the repository default branch on creation. With neither option Gavel derives the name and ref from the current branch. Push local commits first. Local uncommitted changes stay local.

```sh
gavel remote shell builder --workspace feature-a --ref main
gavel remote workspaces builder
gavel remote exec builder --workspace feature-a -- git status
GAVEL_WORKSPACE_TOKEN_PROMPT=1 gavel remote exec builder --workspace feature-a -- pwd
```

For a specific key set the runner's `identity` to the private key path. Omit it for token prompts. For direct SSH, use the `Login` value from the listing for an existing workspace.

```sh
ssh -p 2222 "$LOGIN@builder.example.com"
ssh -o PreferredAuthentications=password -p 2222 "$LOGIN@builder.example.com" pwd
```

Enter the workspace token at the password prompt. Tokens cannot authenticate Git pushes. The server chooses the interactive shell. Restricted commands run without a shell.

## Retention and recovery

Disconnecting suspends the actor. Reconnecting resumes the existing checkout. Interactive changes never publish to shared caches. The volumes are node-local with no backup. Push important changes before maintenance. If a node or actor disappears, investigate the actor UID, node assignment and both volume records before deleting anything. A changed actor UID or absent mount blocks attachment.

To permanently remove the workspace and request CSI cleanup, run `gavel remote workspaces rm builder feature-a` with removal permission. To roll back, revoke grants and drain sessions before disabling the feature. Keep the controller and node plugin available until any requested volume deletions finish.

## Run a fixture on the proxy

Grant a registered key permission to execute code for the repository. A worker can run arbitrary fixture code and transfer files. A restricted command, shell or exec grant alone cannot start a worker.

```sh
gavel workspace-access grant "$REPO_ID" "$USER_ID" --key "$KEY_ID" --worker --ttl 1h
```

Add the following runner to your Gavel configuration. Load the registered key into your SSH agent or set `identity` to its path. Verify the proxy's host key and add it to your known hosts file.

```yaml
remote:
  runners:
    gavel-runner:
      proxy:
        url: ssh://ws@proxy.example:2222/acme/app
```

For a repository with a Go main package at `./cmd/foo`, save this as `version.fixture.yaml` in the repository root and run `gavel fixtures version.fixture.yaml`.

```yaml
kind: Fixture
name: Check the guest executable
steps:
  - id: version
    kind: go
    runsOn: gavel-runner
    run: ./cmd/foo
    args: [--version]
    sync:
      down: []
```

Gavel compiles for the guest on the host. The first step snapshots the Git worktree including uncommitted changes. Steps on the same runner share that checkout until teardown. Use `sync.up` for additional inputs, `sync.private` for private files outside the checkout and `sync.down` for output paths. Keep private inputs out of Git and the snapshot. Each upload is limited to 1 GiB.

By default the proxy deletes the actor after the execution. For a warm cache, add `workspace: warm` under `proxy` and grant `--worker --sticky --remove`. Each execution still gets a fresh checkout. Remove the retained workspace with `gavel remote workspaces rm gavel-runner warm --repo acme/app`. Add `--port 8080` to the worker grant only when the host needs access to a guest loopback service on that port.
