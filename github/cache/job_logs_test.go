package cache

import (
	"io"
	"strings"
	"testing"

	"github.com/flanksource/commons-db/artifact"
	"github.com/flanksource/commons-db/blob"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestJobLogProviderStoresTenantScopedBlobs(t *testing.T) {
	local, other := openTenancyStores(t)
	ctx := t.Context()
	otherCtx := tenant.WithScope(ctx, tenant.Scope{OrgID: other.OrgID()})
	const ref, logs = "job-log-ref", "step 1\nstep 2\n"
	provider, err := local.JobLogProvider(ctx)
	require.NoError(t, err)
	require.NotNil(t, provider)
	require.NoError(t, provider.Write(ctx, ref, strings.NewReader(logs)))

	var entry artifact.Artifact
	require.NoError(t, local.gorm().Where("tenant_id = ? AND ref = ?", local.OrgID(), ref).Take(&entry).Error)
	require.Equal(t, "text/plain", entry.ContentType)
	require.Empty(t, entry.Content)
	require.NotEmpty(t, entry.Path)
	require.NotNil(t, entry.ExpiresAt)
	exists, err := local.blobs.Exists(ctx, entry.Path)
	require.NoError(t, err)
	require.True(t, exists)

	body, ok, err := provider.Read(ctx, ref)
	require.NoError(t, err)
	require.True(t, ok)
	result, err := io.ReadAll(body)
	require.NoError(t, err)
	require.NoError(t, body.Close())
	require.Equal(t, logs, string(result))
	_, ok, err = provider.Read(otherCtx, ref)
	require.NoError(t, err)
	require.False(t, ok)
	archives, err := local.ArtifactProvider(ctx)
	require.NoError(t, err)
	_, ok, err = archives.Read(ctx, ref)
	require.NoError(t, err)
	require.False(t, ok)
}

func TestOrgBlobsPreservesLegacyJobLogPrefix(t *testing.T) {
	ctx := t.Context()
	store := &Store{blobs: blob.Local(t.TempDir())}
	key := database.JobLogKey(5)
	require.NoError(t, store.OrgBlobs(tenant.LocalOrgID).Write(ctx, key, strings.NewReader("legacy logs")))
	exists, err := store.blobs.Exists(ctx, "orgs/"+tenant.LocalOrgID.String()+"/"+key)
	require.NoError(t, err)
	require.True(t, exists)
	exists, err = store.OrgBlobs(uuid.New()).Exists(ctx, key)
	require.NoError(t, err)
	require.False(t, exists)
}
