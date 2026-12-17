package proxygrant

import (
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// WorkspaceVerifyOptions are the public half of the grant key and the issuer and audience a
// workspace grant must name. Now is the verification time; zero is the current time.
type WorkspaceVerifyOptions struct {
	Key              ed25519.PublicKey
	Issuer, Audience string
	Now              time.Time
}

// VerifyWorkspaceGrant returns the grant raw carries when it is a current workspace grant signed
// with opts.Key, at most an hour long, that gavel-proxy would accept.
func VerifyWorkspaceGrant(raw string, opts WorkspaceVerifyOptions) (WorkspaceGrant, error) {
	if len(opts.Key) != ed25519.PublicKeySize || opts.Issuer == "" || opts.Audience == "" {
		return WorkspaceGrant{}, errors.New("verify a workspace grant: an Ed25519 public key, issuer and audience are required")
	}
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}
	var claims workspaceClaims
	_, err := jwt.ParseWithClaims(raw, &claims, func(token *jwt.Token) (any, error) {
		if token.Header["typ"] != WorkspaceGrantType {
			return nil, fmt.Errorf("token type %v is not %s", token.Header["typ"], WorkspaceGrantType)
		}
		return opts.Key, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodEdDSA.Alg()}), jwt.WithIssuer(opts.Issuer),
		jwt.WithAudience(opts.Audience), jwt.WithExpirationRequired(), jwt.WithIssuedAt(),
		jwt.WithStrictDecoding(), jwt.WithTimeFunc(func() time.Time { return now }))
	if err != nil {
		return WorkspaceGrant{}, fmt.Errorf("verify the workspace grant: %w", err)
	}
	if claims.Version != workspaceGrantVersion {
		return WorkspaceGrant{}, fmt.Errorf("workspace grant version %d is not %d", claims.Version, workspaceGrantVersion)
	}
	if claims.IssuedAt == nil || claims.ExpiresAt.Sub(claims.IssuedAt.Time) > workspaceGrantTTL {
		return WorkspaceGrant{}, fmt.Errorf("workspace grant must be issued and last at most %s", workspaceGrantTTL)
	}
	if err := claims.validate(); err != nil {
		return WorkspaceGrant{}, fmt.Errorf("invalid workspace grant: %w", err)
	}
	return claims.WorkspaceGrant, nil
}

// ReadSigningKey reads the grant signing key, an Ed25519 PKCS#8 PEM, at path.
func ReadSigningKey(path string) (ed25519.PrivateKey, error) {
	key, err := readPrivateKey(path)
	if err != nil {
		return nil, fmt.Errorf("read the proxy grant signing key %s: %w", path, err)
	}
	return key, nil
}

// ServiceAuthorized reports, in constant time, whether r carries token as its bearer token: the
// proxy service credential, GAVEL_PROXY_SERVICE_TOKEN.
func ServiceAuthorized(r *http.Request, token string) bool {
	raw, bearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	provided, expected := sha256.Sum256([]byte(raw)), sha256.Sum256([]byte(token))
	return bearer && token != "" && subtle.ConstantTimeCompare(provided[:], expected[:]) == 1
}
