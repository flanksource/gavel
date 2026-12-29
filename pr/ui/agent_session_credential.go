package ui

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"

	"github.com/flanksource/captain/pkg/mcpauth"
	"gorm.io/gorm"
)

// agentCredential is how a turn is let in to the app's MCP server. It stays in this process.
type agentCredential interface {
	// authorize wraps the guarded transport the server is called over.
	authorize(base http.RoundTripper) http.RoundTripper
	// redact removes what the credential keeps secret from text.
	redact(text string) string
	// signInNeeded reports that the user has to sign in to the server before it can be called.
	signInNeeded() bool
}

// bearerToken is the token an app sent with the turn.
type bearerToken string

func (t bearerToken) authorize(base http.RoundTripper) http.RoundTripper {
	return roundTrip(func(r *http.Request) (*http.Response, error) {
		r = r.Clone(r.Context())
		r.Header.Set("Authorization", "Bearer "+string(t))
		return base.RoundTrip(r)
	})
}

func (t bearerToken) redact(text string) string {
	return strings.ReplaceAll(text, string(t), "[redacted]")
}

func (bearerToken) signInNeeded() bool { return false }

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// signedIn is the user's own sign-in to the MCP server of a link, renewed as it is used.
type signedIn struct {
	source mcpauth.Source

	mu      sync.Mutex
	secrets map[string]bool
	ended   bool
}

func newSignedIn(db *gorm.DB, link agentLink, allowLoopback bool) *signedIn {
	s := &signedIn{secrets: map[string]bool{}}
	s.source = mcpauth.Source{Store: agentGrantStore{db: db, link: link, seen: s.note}, HTTP: agentGuardedClient(allowLoopback, agentSignInRequestTimeout)}
	return s
}

// note remembers the secrets of a grant the turn uses, and whether the last one is over.
func (s *signedIn) note(grant mcpauth.Grant) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, value := range []string{grant.AccessToken, grant.RefreshToken, grant.Client.Secret} {
		if value != "" {
			s.secrets[value] = true
		}
	}
	s.ended = grant.Ended()
}

func (s *signedIn) authorize(base http.RoundTripper) http.RoundTripper {
	return mcpauth.Transport{Base: base, Source: s.source}
}

func (s *signedIn) redact(text string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	for value := range s.secrets {
		text = strings.ReplaceAll(text, value, "[redacted]")
	}
	return text
}

func (s *signedIn) signInNeeded() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ended
}

// noCredential calls a server that asked for no sign-in when the user linked the app. refused is
// called when it asks for one now.
type noCredential struct {
	refused func()

	mu     sync.Mutex
	needed bool
}

func (n *noCredential) authorize(base http.RoundTripper) http.RoundTripper {
	return roundTrip(func(r *http.Request) (*http.Response, error) {
		resp, err := base.RoundTrip(r)
		if err == nil && resp.StatusCode == http.StatusUnauthorized {
			n.mu.Lock()
			first := !n.needed
			n.needed = true
			n.mu.Unlock()
			if first {
				n.refused()
			}
		}
		return resp, err
	})
}

func (n *noCredential) redact(text string) string { return text }

func (n *noCredential) signInNeeded() bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.needed
}

// mcpCredential is where a turn's way in to the app's MCP server comes from: the request, for a link
// whose app sends a token of its own, or else the user's sign-in to the server.
func (t agentTurnRun) mcpCredential(ctx context.Context, links agentLinks) (agentCredential, *authFailure) {
	if t.link.MCPAuth != agentAuthOAuth {
		if t.MCPToken == "" {
			return nil, invalidRequest("mcpToken is required")
		}
		return bearerToken(t.MCPToken), nil
	}
	if t.MCPToken != "" {
		return nil, invalidRequest(`mcpToken is not taken for a link with "mcpAuth": "oauth"`)
	}
	state, err := links.signInState(ctx, t.link)
	if err != nil {
		return nil, agentUnavailable("read your sign-in to the app's tool server", err)
	}
	switch state {
	case agentSignInNotNeeded:
		return &noCredential{refused: func() {
			if err := links.noSignIn(context.WithoutCancel(ctx), t.link, true); err != nil {
				warnAgentLink("record that its MCP server asks for a sign-in", t.link.ClientID, err)
			}
		}}, nil
	case agentSignInDone:
	default:
		return nil, t.signInRequired()
	}
	credential := newSignedIn(links.DB, t.link, t.allowLoopback)
	// Renewing here tells an ended sign-in from a server that can't be reached.
	if _, err := credential.source.Token(ctx, ""); errors.Is(err, mcpauth.ErrSignInEnded) {
		return nil, t.signInRequired()
	} else if err != nil {
		warnAgentLink("renew its sign-in", t.link.ClientID, errors.New(credential.redact(err.Error())))
		return nil, &authFailure{http.StatusBadGateway, "mcp_unavailable", "the user's sign-in to the app's tool server could not be renewed; try again"}
	}
	return credential, nil
}

func (t agentTurnRun) signInRequired() *authFailure {
	return &authFailure{http.StatusForbidden, "mcp_sign_in_required", "the user has to sign in to the app's tool server in Gavel: " + t.page}
}
