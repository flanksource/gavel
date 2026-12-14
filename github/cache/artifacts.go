package cache

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/flanksource/commons-db/artifact"
	"github.com/flanksource/gavel/blob"
	"github.com/flanksource/gavel/internal/database"
	"github.com/flanksource/gavel/internal/readcache"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
)

type artifactBackend struct{ blob.Store }

func (b artifactBackend) Read(ctx context.Context, key string) (io.ReadCloser, error) {
	body, err := b.Store.Read(ctx, key)
	if errors.Is(err, blob.ErrNotFound) {
		return nil, fmt.Errorf("%w: %s", artifact.ErrBlobNotFound, key)
	}
	return body, err
}

func openStore(db *database.DB) (*Store, error) {
	if db.Disabled() {
		return &Store{db: db, disabled: true}, nil
	}
	backend, err := database.OpenBlobs(context.Background())
	if err != nil {
		return nil, errors.Join(err, db.Close())
	}
	artifacts, err := artifact.New(artifact.Options{
		DB: db.Gorm(), Backend: artifactBackend{blob.WithPrivateLocalWrites(backend)},
		Tenant: func(ctx context.Context) (uuid.UUID, error) { return tenant.FromContext(ctx).OrgID, nil },
		WithTenant: func(ctx context.Context, id uuid.UUID) context.Context {
			return tenant.WithScope(ctx, tenant.Scope{OrgID: id})
		},
	})
	if err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return &Store{db: db, counts: &readcache.Cache[map[string]int64]{}, writeMu: &sync.Mutex{}, org: tenant.LocalOrgID, blobs: backend, artifacts: artifacts}, nil
}

const (
	githubArtifactKind = "github-actions-zip"
	githubJobLogKind   = "github-actions-job-log"
)

// ArtifactProvider uses an explicitly attached commons-db store when present.
// Otherwise an unconfigured database leaves the local filesystem cache in charge.
func (s *Store) ArtifactProvider(ctx context.Context) (*artifact.CacheProvider, error) {
	return s.artifactProvider(ctx, artifact.CacheOptions{Kind: githubArtifactKind, ContentType: "application/zip", TTL: Retention()})
}

// JobLogProvider stores terminal Actions logs with the same retention as archives.
func (s *Store) JobLogProvider(ctx context.Context) (*artifact.CacheProvider, error) {
	return s.artifactProvider(ctx, artifact.CacheOptions{Kind: githubJobLogKind, ContentType: "text/plain", TTL: Retention()})
}

func (s *Store) artifactProvider(ctx context.Context, opts artifact.CacheOptions) (*artifact.CacheProvider, error) {
	store, err := artifact.Blobs(ctx)
	if errors.Is(err, artifact.ErrNoStore) {
		if s == nil {
			s, err = shared()
			if err != nil {
				return nil, err
			}
		}
		store = s.artifacts
	} else if err != nil {
		return nil, err
	}
	if store == nil {
		return nil, nil
	}
	return store.CacheProvider(opts)
}

// ExpireArtifacts removes expired GitHub Actions archives and job logs across organizations.
func (s *Store) ExpireArtifacts(ctx context.Context, now time.Time) (int, error) {
	if s == nil || s.artifacts == nil {
		return 0, nil
	}
	archives, err := s.artifacts.Expire(ctx, artifact.ExpireOptions{Now: now, Kind: githubArtifactKind})
	if err != nil {
		return archives.Deleted, err
	}
	logs, err := s.artifacts.Expire(ctx, artifact.ExpireOptions{Now: now, Kind: githubJobLogKind})
	return archives.Deleted + logs.Deleted, err
}
