// Tests for carrying the organization and user scope on a context.
package tenant

import (
	"context"
	"io/fs"
	"testing"

	"github.com/google/uuid"
)

func TestFromContextWithoutScopeIsLocal(t *testing.T) {
	scope, err := FromContext(context.Background())
	if err != nil || scope != Local() || scope.OrgID != LocalOrgID || !scope.IsLocal() {
		t.Fatalf("got %+v, want the local scope", scope)
	}
	if LocalOrgID.String() != "00000000-0000-0000-0000-000000000001" {
		t.Fatalf("local org id changed: %s", LocalOrgID)
	}
}

func TestHostedScopeRequired(t *testing.T) {
	SetHosted(true)
	t.Cleanup(func() { SetHosted(false) })
	ctx := context.Background()
	for _, c := range []context.Context{ctx, WithScope(ctx, Scope{}), WithScope(ctx, Local())} {
		if s, err := FromContext(c); err != ErrMissingScope || s != (Scope{}) || CheckMembership(c) != ErrMissingScope {
			t.Fatalf("unscoped hosted request: %+v, %v", s, err)
		}
	}
	org := Scope{OrgID: uuid.New()}
	if s, err := FromContext(WithScope(ctx, org)); err != nil || s != org {
		t.Fatalf("scoped system job: %+v, %v", s, err)
	}
	user := uuid.New()
	member := Scope{OrgID: org.OrgID, UserID: &user, Role: "org:member"}
	request := WithScope(ctx, member)
	if got, err := ForPartition(request, org.OrgID); err != nil || Current(got) != member {
		t.Fatalf("partition read lost the member: %v", err)
	}
	if _, err := ForPartition(request, uuid.New()); err != fs.ErrPermission {
		t.Fatalf("cross-organization read: %v", err)
	}
}

func TestScopeRoundTrip(t *testing.T) {
	user := uuid.New()
	want := Scope{OrgID: uuid.New(), UserID: &user, Role: "org:admin", GitHubLogin: "octocat"}
	got, err := FromContext(WithScope(context.Background(), want))
	if err != nil || got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if got.IsLocal() {
		t.Fatal("a non-local org reported IsLocal")
	}
}

func TestIsAdminOnlyForTheOrgAdminRole(t *testing.T) {
	for role, want := range map[string]bool{"org:admin": true, "org:member": false, "admin": false, "": false} {
		if got := (Scope{OrgID: uuid.New(), Role: role}).IsAdmin(); got != want {
			t.Errorf("role %q: IsAdmin() = %v, want %v", role, got, want)
		}
	}
}
