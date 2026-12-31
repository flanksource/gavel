# Builder client

The Go module `github.com/flanksource/gavel/builder` runs jobs on a gavel-proxy builder. Gavel uses it for remote test and lint runs, and gavel-proxy uses the same types on the builder's side.

- `client` opens workspaces, pushes commits, and starts, follows and cancels jobs. `DialAPI` uses the builder's HTTPS API, `DialSSH` its SSH listener. Both return the same `Client`.
- `workspace` is the protocol between a builder's broker and the programs beside it: requests, frames and typed errors.

It has its own `go.mod`, so that gavel-proxy can depend on it without the rest of gavel.

Tests against a real API server and broker are in gavel-proxy, which contains both. Gavel's `remote/runner` runs its builder contract suite against stand-ins, over both transports.

Release: the release workflow tags `builder/vX.Y.Z` when this directory changed; modules depending on gavel resolve the module by that tag.
