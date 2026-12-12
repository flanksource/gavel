package main

import (
	"context"
	"os"

	"github.com/flanksource/commons/logger"

	"github.com/flanksource/gavel/listcache"
	"github.com/flanksource/gavel/pr/ui"
)

// cacheURL is --cache-url, or GAVEL_CACHE_URL when the flag is unset.
func (o PRListOptions) cacheURL() string {
	if o.CacheURL != "" {
		return o.CacheURL
	}
	return os.Getenv("GAVEL_CACHE_URL")
}

// openDashboardListings opens the listing cache on url (Valkey) or in this
// process, shared by every organization's dashboard. close stops the listings
// and releases the store.
func openDashboardListings(ctx context.Context, url string) (*ui.Listings, func(), error) {
	store, err := listcache.OpenStore(ctx, url)
	if err != nil {
		return nil, nil, err
	}
	listings, err := ui.OpenListings(ctx, store)
	if err != nil {
		store.Close()
		return nil, nil, err
	}
	return listings, func() {
		if err := listings.Close(context.Background()); err != nil {
			logger.Warnf("close listing cache: %v", err)
		}
		store.Close()
	}, nil
}
