package github

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/flanksource/clicky/cache/blob"
	"github.com/flanksource/commons-db/artifact"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/github/activity"
	"github.com/flanksource/gavel/github/cache"
	"github.com/flanksource/gavel/github/resource"
	"github.com/flanksource/gavel/sdk/status"
	"github.com/flanksource/gavel/tenant"
	"github.com/jackc/pgx/v5/pgconn"
)

type actionsBlobRef struct {
	Key  string `json:"key"`
	Size int64  `json:"size"`
}

type actionsBlobRead struct {
	name, token, path string
	provider          *artifact.CacheProvider
	validate          func(*os.File) error
	consume           func(*os.File) error
}

func (o Options) actionsBlobContext() (context.Context, error) {
	ctx := o.context()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	scope, err := tenant.FromContext(ctx)
	if err != nil {
		return nil, err
	}
	if o.Cache != nil && scope.OrgID != o.Cache.OrgID() {
		if !scope.IsLocal() || scope.UserID != nil {
			return nil, errors.New("GitHub Actions blob organization does not match request")
		}
		ctx = tenant.WithScope(ctx, tenant.Scope{OrgID: o.Cache.OrgID()})
	}
	return ctx, nil
}

func readActionsBlob(ctx context.Context, opts Options, read actionsBlobRead) error {
	store, err := actionsBlobStore(opts.ArtifactCacheDir)
	if err != nil {
		return fmt.Errorf("open Actions blob cache: %w", err)
	}
	if read.provider != nil {
		store = store.WithProvider(read.provider)
	}
	req := resource.Request{Name: read.name, Scope: opts.readScope(read.token), ID: read.path, TTL: cache.Retention()}
	key := req.Scope + req.ID
	open := blob.OpenOptions{Validate: read.validate, IsCorrupt: corruptActionsBlob}
	var downloaded atomic.Bool
	load := func(ctx resource.LoadContext) (actionsBlobRef, error) {
		fill := open
		fill.Load = func(inner context.Context, f *os.File) error {
			downloaded.Store(true)
			return streamREST(resource.Rebind(ctx, inner), read.token, read.path, "", f)
		}
		f, _, err := store.Open(ctx, key, fill)
		if err != nil {
			return actionsBlobRef{}, err
		}
		defer f.Close()
		info, err := f.Stat()
		if err != nil {
			return actionsBlobRef{}, err
		}
		return actionsBlobRef{Key: key, Size: info.Size()}, nil
	}
	for attempt := 0; attempt < 2; attempt++ {
		ref, loadErr := resource.Read(ctx, req, load)
		if loadErr != nil {
			if dbErr, ok := errors.AsType[*pgconn.PgError](loadErr); ok && dbErr.SQLState() == "42P01" {
				return fmt.Errorf("missing artifact schema, run gavel serve to migrate the database: %w", loadErr)
			}
			return fmt.Errorf("load Actions blob %s: %w", read.path, loadErr)
		}
		if ref.Key != key || ref.Size < 0 {
			return fmt.Errorf("invalid blob reference for %s", read.path)
		}
		var unavailable bool
		unavailable, err = readActionsBlobFile(ctx, store, ref, open, read.consume)
		if !unavailable {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if !downloaded.Load() && (err == nil || errors.Is(err, ErrArtifactResultsNotFound)) {
				activity.Shared().Record(activity.Entry{Method: http.MethodGet, URL: read.path, Kind: activity.KindREST,
					StatusCode: http.StatusOK, SizeBytes: int(ref.Size), FromCache: true})
			}
			return err
		}
		req.Refresh = read.provider == nil
		req.Force = read.provider != nil
	}
	return fmt.Errorf("open Actions blob %s: %w", read.path, err)
}

func readActionsBlobFile(ctx context.Context, store *blob.Cache, ref actionsBlobRef, opts blob.OpenOptions, consume func(*os.File) error) (unavailable bool, err error) {
	file, _, err := store.Open(ctx, ref.Key, opts)
	if err != nil {
		return errors.Is(err, fs.ErrNotExist) || corruptActionsBlob(err), err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return false, err
	}
	if info.Size() == ref.Size {
		err = consume(file)
		if !corruptActionsBlob(err) {
			return false, err
		}
	} else {
		err = fmt.Errorf("blob size %d does not match expected size %d", info.Size(), ref.Size)
	}
	if deleteErr := store.Delete(ctx, ref.Key, file); deleteErr != nil {
		return false, fmt.Errorf("evict damaged Actions blob: %w", errors.Join(err, deleteErr))
	}
	return true, err
}

func corruptActionsBlob(err error) bool {
	return errors.Is(err, artifact.ErrCorruptContent) || corruptArchive(err)
}

// The directory cache keeps the current configuration. Clicky owns file contents.
var actionsBlobDir struct {
	sync.Mutex
	dir   string
	cache *blob.Cache
	next  time.Time
}

func actionsBlobStore(dir string) (*blob.Cache, error) {
	if dir == "" {
		base, err := status.CacheDir()
		if err != nil {
			return nil, err
		}
		dir = filepath.Join(base, "github", "artifacts")
	}
	actionsBlobDir.Lock()
	defer actionsBlobDir.Unlock()
	if actionsBlobDir.dir != dir {
		store, err := blob.New(dir)
		if err != nil {
			return nil, err
		}
		actionsBlobDir.dir, actionsBlobDir.cache, actionsBlobDir.next = dir, store, time.Time{}
	}
	now := time.Now()
	if !now.Before(actionsBlobDir.next) {
		retention := cache.Retention()
		actionsBlobDir.next = now.Add(min(retention, 24*time.Hour))
		go func(store *blob.Cache) {
			if err := store.Prune(context.Background(), now.Add(-retention)); err != nil {
				logger.Warnf("prune GitHub Actions blob cache: %v", err)
			}
		}(actionsBlobDir.cache)
	}
	return actionsBlobDir.cache, nil
}
