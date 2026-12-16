# SSH into a private workspace

Hosted Gavel can open an interactive terminal or execute a command inside a Substrate actor. Each organization, repository, user and workspace name has its own checkout under `/workspace/src` and writable caches under `/cache`. Only one session can hold the workspace at a time.

## Operator setup

Use an existing Substrate installation with external volumes enabled. Install the matching Gavel Proxy CSI node plugin on eligible nodes and use a runner image with Bash, Zsh and the updated Gavel binary. Set the shell in the Gavel Proxy builder configuration. Omitting the setting selects Bash.

```yaml
workspace:
  shell: zsh
```

The proxy validates the setting and reports it during staging. An invalid value or a missing executable fails the session. Configure all eligible nodes consistently.

On a Clerk-enabled Gavel installation with the Substrate sandbox configured, set the following Helm values.

```yaml
ssh:
  enabled: true
workspace:
  substrate:
    enabled: true
    secretName: workspace-credentials
    audience: gavel-proxy
```

The Secret must contain an Ed25519 PKCS#8 private key in `signing.pem` and a random whitespace-free `service-token` of at least 32 characters. Configure the node plugin with the matching public key, Gavel public URL as issuer, audience and service token. Restrict the internal CSI port (9811 by default) to Substrate control traffic. Verify the SSH host key before connecting.

## Grant access

An organization administrator signed into the hosted CLI can grant access to a member's registered SSH key or issue a token. Use repository, user and key UUIDs. Omitting `--key` returns a token once. Store it securely. Grants expire after one hour by default.

```sh
gavel workspace-access grant "$REPO_ID" "$USER_ID" --key "$KEY_ID" --create --shell --exec --remove --ttl 8h
gavel workspace-access grant "$REPO_ID" "$USER_ID" --command pwd --command 'uname -m'
gavel workspace-access revoke "$GRANT_ID"
```

Each credential has independent permissions. The restricted commands are exactly `pwd`, `id` and `uname -m`. Either `--shell` or unrestricted `--exec` permits arbitrary code execution as the guest user. Only grant these to trusted users. Active sessions periodically recheck access and end at credential expiry or the sandbox timeout.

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
