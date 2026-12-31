package cache

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/flanksource/clicky/cache/blob"
	"github.com/flanksource/gavel/github/resource"
	"github.com/flanksource/gavel/sdk/status"
	"github.com/google/uuid"
)

// Localhost names a different service on each dashboard host.
var localFaviconScope = uuid.NewString()

type faviconRef struct {
	Key, MIME string
	Missing   bool
}

// FetchFavicon caches the discovery result per origin and policy. Only
// the content reference goes into the collection and its change feed.
func (s *Store) FetchFavicon(ctx context.Context, homepage string, opts FaviconOptions) ([]byte, string, error) {
	origin, err := normalizeHomepage(homepage)
	if err != nil {
		return nil, "", err
	}
	if _, err := validateFaviconURL(origin, opts); err != nil {
		return nil, "", err
	}
	policy := "public"
	if opts.AllowLocal {
		policy = localFaviconScope
	}
	req := resource.Request{Name: "favicons", Scope: s.OrgID().String() + ":" + policy, ID: origin, TTL: faviconTTL}
	dir, err := status.CacheDir()
	if err != nil {
		return nil, "", err
	}
	files, err := blob.New(filepath.Join(dir, "github", "favicons"))
	if err != nil {
		return nil, "", err
	}
	load := func(ctx resource.LoadContext) (faviconRef, error) {
		return storeIcon(ctx, files, origin, opts)
	}
	for {
		ref, err := resource.Read(ctx, req, load)
		if err != nil {
			return nil, "", err
		}
		if ref.Missing {
			return nil, "", nil
		}
		f, _, err := files.Open(ctx, ref.Key, blob.OpenOptions{})
		if errors.Is(err, fs.ErrNotExist) && !req.Refresh {
			req.Refresh = true
			continue
		}
		if err != nil {
			return nil, "", err
		}
		defer f.Close()
		data, err := io.ReadAll(io.LimitReader(f, faviconMaxBytes+1))
		if err != nil {
			return nil, "", err
		}
		if len(data) > faviconMaxBytes || fmt.Sprintf("%x", sha256.Sum256(data)) != ref.Key {
			return nil, "", errors.Join(errors.New("invalid cached favicon"), files.Delete(ctx, ref.Key, f))
		}
		return data, ref.MIME, nil
	}
}

func storeIcon(ctx context.Context, files *blob.Cache, origin string, opts FaviconOptions) (faviconRef, error) {
	data, mime, err := loadFavicon(ctx, origin, opts)
	if err != nil {
		if errors.Is(err, errFaviconMissing) {
			return faviconRef{Missing: true}, nil
		}
		return faviconRef{}, err
	}
	if len(data) == 0 {
		return faviconRef{Missing: true}, nil
	}
	if err := files.Prune(ctx, time.Now().Add(-faviconTTL)); err != nil {
		return faviconRef{}, err
	}
	ref := faviconRef{Key: fmt.Sprintf("%x", sha256.Sum256(data)), MIME: mime}
	f, _, err := files.Open(ctx, ref.Key, blob.OpenOptions{
		Load: func(_ context.Context, f *os.File) error {
			_, err := f.Write(data)
			return err
		},
	})
	if err != nil {
		return faviconRef{}, err
	}
	return ref, f.Close()
}
