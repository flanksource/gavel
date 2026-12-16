package csicontroller

import (
	"crypto/ed25519"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/gavel/internal/proxygrant"
	"github.com/flanksource/gavel/sandbox"
)

// runTokenTTL is how long the source-scoped run token in a run's workspace grant lasts: as long as
// the grant, in which the node plugin fetches the run's source, the only thing the token allows.
const runTokenTTL = time.Hour

// cacheStores are the stores of a cache volume gavel-proxy can publish back.
var cacheStores = []string{"go-mod", "go-build", "pnpm", "golangci-lint"}

// Signer signs the workspace grant each volume's context carries, which gavel-proxy's node plugin
// verifies with the public half of Key before it materializes the volume.
type Signer struct {
	Key              ed25519.PrivateKey
	Issuer, Audience string
	// TokenKey signs the run token a run's grant carries, as the run API verifies run tokens.
	TokenKey []byte
	// Now is the time grants are issued at; nil is the current time.
	Now func() time.Time
}

func (s Signer) now() time.Time {
	if s.Now == nil {
		return time.Now()
	}
	return s.Now()
}

// Sign signs the grant of reg's volume of profile: its run's source, with a run token, or its ref,
// consumed by its actor, a cache publishing back what PublishStores allows.
func (s Signer) Sign(reg Registration, profile string) (string, error) {
	if len(s.TokenKey) == 0 {
		return "", errors.New("sign a workspace grant: the run token key is required")
	}
	now := s.now()
	grant := proxygrant.WorkspaceGrant{
		Org: reg.Org.String(), Repo: reg.Repo, Profile: profile,
		Actor: &proxygrant.WorkspaceActor{UID: reg.ActorUID.String()},
	}
	for _, link := range reg.Links {
		grant.Links = append(grant.Links, proxygrant.WorkspaceLink(link))
	}
	if reg.Run != nil {
		grant.Run = reg.Run.String()
		token, err := sandbox.SignSourceToken(sandbox.RunTokenOptions{Key: s.TokenKey, Run: *reg.Run, Org: reg.Org, Expires: now.Add(runTokenTTL)})
		if err != nil {
			return "", err
		}
		grant.RunToken = token
	} else {
		grant.Ref = reg.Ref
	}
	if profile == proxygrant.ProfileCache {
		grant.Publish = PublishStores(reg.WorkspaceSpec, reg.DefaultBranch)
	}
	return proxygrant.SignWorkspaceGrant(proxygrant.WorkspaceGrantOptions{
		Key: s.Key, Issuer: s.Issuer, Audience: s.Audience, Now: now, Grant: grant,
	})
}

// PublishStores is what a cache volume of spec may publish back into its organization's shared
// caches: every store when spec is of its repository's default branch, which only reviewed code
// reaches, and none for another ref, a run of no ref, or a sandbox runs of any ref share.
func PublishStores(spec sandbox.WorkspaceSpec, defaultBranch string) []string {
	if spec.Interactive || spec.Shared || defaultBranch == "" || strings.TrimPrefix(spec.Ref, "refs/heads/") != defaultBranch {
		return nil
	}
	return slices.Clone(cacheStores)
}
