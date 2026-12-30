# Agent sessions

Install the Go client with `go get github.com/flanksource/gavel/sdk/agents` once the SDK release containing this package is available.

Create one `agents.Client` per caller. Set `URL` to the Gavel HTTPS origin, `HTTP` to a client with a timeout for link operations, `Name` to the application display name and `Token` to the user's Gavel access token. For local development, the origin can use HTTP on localhost or 127.0.0.1.

Call `RequestLink(ctx, mcpURL)`, send the user to `ApprovalURL` and confirm approval with `Link(ctx)`. Pass a fresh MCP token in `Turn.MCPToken` for token-based links. Supply a prompt, optional system instructions, Claude model and cost limit. Set `SessionID` only to continue an earlier turn.

`Stream(ctx, turn)` returns an event channel or an HTTP refusal of type `*agents.Error`. Read until a result, error or interruption. Cancel the context when the consumer stops. Usage is raw JSON so the SDK stays independent of the runtime. The stream uses the caller's context deadline.

Run `gavel test ./sdk/agents` from the Gavel checkout for local HTTP examples covering links, streaming, cancellation and refusals.
