// Package tenant carries the organization and user a request or run acts for.
// The local organization owns all data when gavel runs without authentication.
package tenant

import (
	"context"
	"errors"
	"io/fs"
	"sync/atomic"

	"github.com/google/uuid"
)

// LocalOrgID is the built-in organization used by --auth none.
var LocalOrgID = uuid.MustParse("00000000-0000-0000-0000-000000000001")

// Scope is the organization and user a request or run acts for.
type Scope struct {
	OrgID       uuid.UUID
	UserID      *uuid.UUID // nil for local mode and for system jobs
	Role        string     // Clerk org role, e.g. "org:admin", "org:member"; "" in local mode
	GitHubLogin string     // viewer login for the @me PR filter; "" when unknown
	// PlatformAdmin is set for a user who may read every organization on the platform
	// dashboard, whichever organization the request acts for.
	PlatformAdmin bool
}

type scopeKey struct{}

// Local returns the scope of the local organization with no user.
func Local() Scope { return Scope{OrgID: LocalOrgID} }

// WithScope returns a context carrying s.
func WithScope(ctx context.Context, s Scope) context.Context {
	return context.WithValue(ctx, scopeKey{}, s)
}

// Hosted mode is process-wide so even a detached context cannot regain local access.
var hosted atomic.Bool

// SetHosted selects the tenancy policy before opening the process database.
func SetHosted(on bool) { hosted.Store(on) }

func Hosted() bool { return hosted.Load() }

var ErrMissingScope = errors.New("the request has no organization")

// ForPartition scopes a hosted background read to its cache partition. Never
// replace a request's identity or let it read another organization's partition.
func ForPartition(ctx context.Context, org uuid.UUID) (context.Context, error) {
	if !Hosted() {
		return ctx, nil
	}
	if _, ok := ctx.Value(scopeKey{}).(Scope); !ok {
		ctx = WithScope(ctx, Scope{OrgID: org})
	}
	scope, err := FromContext(ctx)
	if err != nil {
		return nil, err
	}
	if scope.OrgID != org {
		return nil, fs.ErrPermission
	}
	return ctx, nil
}

// FromContext defaults to Local only for the CLI and unauthenticated server.
func FromContext(ctx context.Context) (Scope, error) {
	s, ok := ctx.Value(scopeKey{}).(Scope)
	if Hosted() && (!ok || s.OrgID == uuid.Nil || s.IsLocal()) {
		return Scope{}, ErrMissingScope
	}
	if !ok {
		return Local(), nil
	}
	return s, nil
}

// Current reads optional attribution or a scope already checked at the request
// boundary. It returns a zero scope, never local, for an unscoped hosted job.
func Current(ctx context.Context) Scope {
	s, _ := FromContext(ctx)
	return s
}

// IsLocal reports whether s acts for the local organization.
func (s Scope) IsLocal() bool { return s.OrgID == LocalOrgID }

// IsAdmin reports whether s acts as an admin of its organization.
func (s Scope) IsAdmin() bool { return s.Role == "org:admin" }

type membershipCheckKey struct{}

// WithMembershipCheck lets long-lived subscriptions recheck the authenticated grants.
func WithMembershipCheck(ctx context.Context, check func(context.Context, Scope) error) context.Context {
	return context.WithValue(ctx, membershipCheckKey{}, check)
}

func CheckMembership(ctx context.Context) error {
	scope, err := FromContext(ctx)
	if err != nil {
		return err
	}
	check, ok := ctx.Value(membershipCheckKey{}).(func(context.Context, Scope) error)
	if !ok {
		return nil
	}
	return check(ctx, scope)
}
