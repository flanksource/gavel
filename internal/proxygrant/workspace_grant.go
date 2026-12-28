package proxygrant

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// WorkspaceGrantType is the JWT typ of a workspace grant, which gavel-proxy's CSI node plugin
// verifies before it materializes a workspace or cache volume.
const WorkspaceGrantType = "gavel-workspace-grant+jwt"

const (
	workspaceGrantVersion = 1
	workspaceGrantTTL     = time.Hour

	// ProfileWorkspace is a checked-out workspace volume; ProfileCache an organization's cache.
	ProfileWorkspace = "workspace"
	ProfileCache     = "cache"
)

// WorkspaceLink is a linked checkout the node plugin checks out beside the workspace.
type WorkspaceLink struct {
	Path string `json:"path"`
	Repo string `json:"repo"`
	SHA  string `json:"sha"`
}

// WorkspacePod is the pod a kubelet-mounted workspace belongs to.
type WorkspacePod struct {
	Namespace      string `json:"namespace"`
	ServiceAccount string `json:"serviceAccount"`
}

// WorkspaceActor is the agent-substrate actor an external workspace volume belongs to.
type WorkspaceActor struct {
	UID string `json:"uid"`
}

// WorkspaceGrant is what a workspace grant authorizes, as gavel-proxy reads it.
type WorkspaceGrant struct {
	Org      string          `json:"org"`
	Repo     string          `json:"repo"`
	Ref      string          `json:"ref,omitempty"`
	Run      string          `json:"run,omitempty"`
	RunToken string          `json:"runToken,omitempty"`
	Profile  string          `json:"profile"`
	Links    []WorkspaceLink `json:"links,omitempty"`
	Publish  []string        `json:"publish,omitempty"`
	Pod      *WorkspacePod   `json:"pod,omitempty"`
	Actor    *WorkspaceActor `json:"actor,omitempty"`
}

type workspaceClaims struct {
	jwt.RegisteredClaims
	WorkspaceGrant
	Version int `json:"version"`
}

// WorkspaceGrantOptions are the signing key, the issuer and audience gavel-proxy accepts, and the
// grant to sign. Now is the issue time; zero is the current time.
type WorkspaceGrantOptions struct {
	Key              ed25519.PrivateKey
	Issuer, Audience string
	Now              time.Time
	Grant            WorkspaceGrant
}

// SignWorkspaceGrant signs opts.Grant for an hour after it is issued, refusing a grant gavel-proxy
// would refuse.
func SignWorkspaceGrant(opts WorkspaceGrantOptions) (string, error) {
	if len(opts.Key) != ed25519.PrivateKeySize || opts.Issuer == "" || opts.Audience == "" {
		return "", errors.New("sign a workspace grant: an Ed25519 key, issuer and audience are required")
	}
	if err := opts.Grant.validate(); err != nil {
		return "", fmt.Errorf("sign a workspace grant: %w", err)
	}
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}
	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, workspaceClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: opts.Issuer, Audience: jwt.ClaimStrings{opts.Audience}, ID: uuid.NewString(),
			IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(workspaceGrantTTL)),
		},
		WorkspaceGrant: opts.Grant,
		Version:        workspaceGrantVersion,
	})
	token.Header["typ"] = WorkspaceGrantType
	return token.SignedString(opts.Key)
}

// validate checks what gavel-proxy requires of every grant: a source, ref or run, a run token with
// and only with a run, a known profile, publish only for caches, and one consumer.
func (g WorkspaceGrant) validate() error {
	switch {
	case uuid.Validate(g.Org) != nil:
		return fmt.Errorf("organization %q must be a UUID", g.Org)
	case !IsRepositoryName(g.Repo):
		return fmt.Errorf("repository %q must be a lowercase <owner>/<repo>", g.Repo)
	case (g.Ref == "") == (g.Run == ""):
		return errors.New("exactly one of ref and run is required")
	case (g.Run == "") != (g.RunToken == ""):
		return errors.New("a run token is required with, and only with, a run")
	case g.Profile != ProfileWorkspace && g.Profile != ProfileCache:
		return fmt.Errorf("profile %q must be %s or %s", g.Profile, ProfileWorkspace, ProfileCache)
	case len(g.Publish) > 0 && g.Profile != ProfileCache:
		return fmt.Errorf("publish requires profile %s", ProfileCache)
	case (g.Pod == nil) == (g.Actor == nil):
		return errors.New("exactly one of pod and actor is required")
	case g.Actor != nil && uuid.Validate(g.Actor.UID) != nil:
		return fmt.Errorf("actor UID %q must be a UUID", g.Actor.UID)
	}
	return nil
}

// ValidRef reports whether ref is a git ref gavel-proxy accepts as a workspace grant's source, and
// git doesn't read as an option.
func ValidRef(ref string) bool {
	return ref != "" && len(ref) <= 256 && !strings.HasPrefix(ref, "-") &&
		!strings.ContainsAny(ref, "\x00\r\n\t ~^:?*[\\") && !strings.Contains(ref, "..")
}

// IsRepositoryName reports whether name is a lowercase <owner>/<repo>.
func IsRepositoryName(name string) bool {
	owner, repo, ok := strings.Cut(name, "/")
	for _, part := range []string{owner, repo} {
		if !ok || len(name) > 256 || !repositoryPart.MatchString(part) || part == "." || part == ".." {
			return false
		}
	}
	return name == strings.ToLower(name)
}
