// Package artifacts wires commons-db's artifact store into gavel: gavel's blob store holds
// the content, and the organization on a request's or run's context is the tenant.
package artifacts

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/flanksource/commons-db/artifact"
	"github.com/flanksource/commons-db/blob"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// The kinds of artifact gavel stores.
const (
	KindTodoAttachment = "todo-attachment"
	KindGitHubArchive  = "github-actions-zip"
	KindGitHubJobLog   = "github-actions-job-log"
)

type Options struct {
	DB *gorm.DB
	// Blobs holds content too large to store inline, such as database.OpenBlobs.
	Blobs blob.Store
}

// Open builds the artifact store. Every call on it acts for tenant.FromContext's
// organization, so another organization's artifact is not found.
func Open(opts Options) (*artifact.Store, error) {
	if opts.Blobs == nil {
		return nil, errors.New("artifacts.Open: Blobs is required")
	}
	return artifact.New(artifact.Options{
		DB: opts.DB, Backend: backend{blob.WithPrivateLocalWrites(opts.Blobs)},
		Tenant: func(ctx context.Context) (uuid.UUID, error) {
			scope, err := tenant.FromContext(ctx)
			return scope.OrgID, err
		},
		WithTenant: func(ctx context.Context, org uuid.UUID) context.Context {
			return tenant.WithScope(ctx, tenant.Scope{OrgID: org})
		},
	})
}

type backend struct{ blob.Store }

func (b backend) Read(ctx context.Context, key string) (io.ReadCloser, error) {
	body, err := b.Store.Read(ctx, key)
	if errors.Is(err, blob.ErrNotFound) {
		return nil, fmt.Errorf("%w: %s", artifact.ErrBlobNotFound, key)
	}
	return body, err
}

type ExpireOptions struct {
	Now time.Time
	// DryRun reports what would expire without removing anything.
	DryRun bool
}

// Expire removes, across every organization, gavel's artifacts that passed their expires_at.
func Expire(ctx context.Context, store *artifact.Store, opts ExpireOptions) (artifact.ExpireReport, error) {
	var total artifact.ExpireReport
	for _, kind := range []string{KindTodoAttachment, KindGitHubArchive, KindGitHubJobLog} {
		report, err := store.Expire(ctx, artifact.ExpireOptions{Now: opts.Now, Kind: kind, DryRun: opts.DryRun})
		total.Tombstoned += report.Tombstoned
		total.Deleted += report.Deleted
		total.Bytes += report.Bytes
		if err != nil {
			return total, fmt.Errorf("expire %s artifacts: %w", kind, err)
		}
	}
	return total, nil
}
