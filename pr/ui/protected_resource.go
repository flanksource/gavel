package ui

import (
	"fmt"
	"net/http"
	"strings"
)

// ProtectedResourcePath serves the OAuth metadata (RFC 9728) of a resource, whose path follows it.
const ProtectedResourcePath = "/.well-known/oauth-protected-resource"

// protectedResources tells OAuth clients where to sign users in to the APIs at an origin that take
// Clerk's access tokens.
type protectedResources struct {
	// publicURL is the origin the APIs are at.
	publicURL string
	// issuer is the Clerk instance that issues their tokens.
	issuer string
}

func (p protectedResources) origin() string { return strings.TrimSuffix(p.publicURL, "/") }

// describe answers with the metadata of the resource at path.
func (p protectedResources) describe(w http.ResponseWriter, path string) {
	// It holds nothing of a user's, and browser-based clients read it from their own origin.
	w.Header().Set("Access-Control-Allow-Origin", "*")
	respondJSON(w, http.StatusOK, map[string]any{
		"resource": p.origin() + path, "authorization_servers": []string{p.issuer}, "resource_name": "Gavel",
		"scopes_supported": []string{"openid", "profile", "email", "offline_access"}, "bearer_methods_supported": []string{"header"},
	})
}

// challenge points the caller of a 401 from the resource at path to its metadata.
func (p protectedResources) challenge(w http.ResponseWriter, r *http.Request, path string) {
	challenge := "Bearer "
	if r.Header.Get("Authorization") != "" {
		challenge += `error="invalid_token", `
	}
	w.Header().Set("WWW-Authenticate", challenge+fmt.Sprintf("resource_metadata=%q", p.origin()+ProtectedResourcePath+path))
}
