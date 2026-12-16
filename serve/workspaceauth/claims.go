package workspaceauth

import (
	"crypto/ed25519"
	"encoding/base64"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	bearerType = "gavel-workspace-access+jwt"
	keyType    = "gavel-workspace-key+jwt"
)

type Worker struct {
	Run    string `json:"run"`
	Runner string `json:"runner"`
	SHA    string `json:"sha"`
	Sticky bool   `json:"sticky,omitempty"`
}
type Access struct {
	Worker *Worker `json:"worker,omitempty"`
	Ports  []int   `json:"ports,omitempty"`
	jwt.RegisteredClaims
	OrgID       uuid.UUID `json:"org"`
	RepoID      uuid.UUID `json:"repoId"`
	Repository  string    `json:"repository"`
	Credential  uuid.UUID `json:"credentialId"`
	Fingerprint string    `json:"sshFingerprint,omitempty"`
	Scope       string    `json:"scope"`
	Commands    []string  `json:"commands,omitempty"`
	Workspace   string    `json:"workspace,omitempty"`
	WorkspaceID string    `json:"workspaceId,omitempty"`
	Version     int64     `json:"policyVersion"`
	Budget      Snapshot  `json:"remainingBudget"`
}
type Exchange struct {
	Worker      *Worker `json:"worker,omitempty"`
	Fingerprint string  `json:"sshFingerprint,omitempty"`
	Token       string  `json:"token,omitempty"`
	Repository  string  `json:"repository"`
	Workspace   string  `json:"workspace,omitempty"`
	WorkspaceID string  `json:"workspaceId,omitempty"`
	Owner       string  `json:"owner,omitempty"`
	Scope       string  `json:"scope"`
	Ref         string  `json:"ref,omitempty"`
	Actor       string  `json:"actor,omitempty"`
}
type Reply struct {
	Token     string            `json:"access_token"`
	TokenType string            `json:"token_type"`
	Expires   int64             `json:"expires_in"`
	Scope     string            `json:"scope"`
	SHA       string            `json:"sha,omitempty"`
	Ref       string            `json:"ref,omitempty"`
	Volumes   map[string]string `json:"volumes,omitempty"`
}

func verify(raw, kind string, key ed25519.PublicKey, issuer, aud string) (Access, error) {
	var claims Access
	_, err := jwt.ParseWithClaims(raw, &claims, func(t *jwt.Token) (any, error) {
		if t.Header["typ"] != kind || t.Header["kid"] != keyID(key) {
			return nil, errDenied
		}
		return key, nil
	}, jwt.WithValidMethods([]string{"EdDSA"}), jwt.WithExpirationRequired(), jwt.WithIssuedAt(), jwt.WithIssuer(issuer), jwt.WithAudience(aud))
	if err != nil || claims.IssuedAt == nil || claims.NotBefore == nil || claims.OrgID == uuid.Nil || claims.RepoID == uuid.Nil || claims.Repository == "" || claims.Credential == uuid.Nil || claims.Budget.Epoch == "" || claims.Version <= 0 || claims.Version != claims.Budget.Version || claims.Budget.Buckets == nil || len(strings.Fields(claims.Scope)) == 0 || (kind == keyType) != (claims.Fingerprint != "") {
		return Access{}, errDenied
	}
	if _, err := uuid.Parse(claims.Subject); err != nil {
		return Access{}, errDenied
	}
	if _, err := uuid.Parse(claims.ID); err != nil {
		return Access{}, errDenied
	}
	for _, scope := range strings.Fields(claims.Scope) {
		switch scope {
		case "workspace:worker", "workspace:sync:up", "workspace:sync:down", "workspace:connect", "workspace:sticky", "workspace:list", "workspace:create", "workspace:shell", "workspace:exec:any", "workspace:exec:restricted", "workspace:remove":
		default:
			return Access{}, errDenied
		}
	}
	return claims, nil
}
func keyID(key ed25519.PublicKey) string {
	return base64.RawURLEncoding.EncodeToString(key)
}
