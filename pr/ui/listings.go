package ui

import (
	"context"
	"fmt"
	"sync"

	"github.com/flanksource/clicky/cache/registry"
	"github.com/flanksource/clicky/route"
	"github.com/google/uuid"

	"github.com/flanksource/gavel/listcache"
)

// cacheDataPrefix is where the cached listings are served. It sits under /api/
// so the SSE hub serves each resource's /changes feed to browsers.
const cacheDataPrefix = "/api/cache-data"

// Listings are the dashboard's cached project, pull request, comment and TODO
// listings. One set serves every organization's Server in a process: rows are
// scoped by organization, and a row's source is read through the Server of its
// organization.
type Listings struct {
	registry registry.Registry
	servers  sync.Map // uuid.UUID -> *Server

	PRs      *listcache.Listing[PRRow]
	Projects *listcache.Listing[ProjectRow]
	Todos    *listcache.Listing[TodoRow]
	Comments *listcache.Listing[CommentRow]
}

// OpenListings opens every listing on store and registers it for serving.
func OpenListings(ctx context.Context, store *listcache.Store) (*Listings, error) {
	l := &Listings{}
	var err error
	if l.PRs, err = openPRListing(ctx, store, l); err != nil {
		return nil, err
	}
	if l.Projects, err = openProjectListing(ctx, store, l); err != nil {
		return nil, err
	}
	if l.Todos, err = openTodoListing(ctx, store, l); err != nil {
		return nil, err
	}
	if l.Comments, err = openCommentListing(ctx, store, l); err != nil {
		return nil, err
	}
	for _, register := range []func() error{
		func() error { return listcache.Register(&l.registry, l.PRs) },
		func() error { return listcache.Register(&l.registry, l.Projects) },
		func() error { return listcache.Register(&l.registry, l.Todos) },
		func() error { return listcache.Register(&l.registry, l.Comments) },
	} {
		if err := register(); err != nil {
			return nil, err
		}
	}
	return l, nil
}

// Close stops every listing's changelog follower.
func (l *Listings) Close(ctx context.Context) error {
	for _, c := range []interface{ Close(context.Context) error }{l.PRs, l.Projects, l.Todos, l.Comments} {
		if err := c.Close(ctx); err != nil {
			return err
		}
	}
	return nil
}

// server is the attached Server of org, through which its rows are read.
func (l *Listings) server(org uuid.UUID) (*Server, error) {
	if s, ok := l.servers.Load(org); ok {
		return s.(*Server), nil
	}
	return nil, fmt.Errorf("listings: organization %s has no running dashboard", org)
}

// SetListings makes s keep l current for its organization and serve it, until
// ctx ends. Call it before serving.
func (s *Server) SetListings(ctx context.Context, l *Listings) {
	s.listings = l
	org := s.orgID()
	l.servers.Store(org, s)
	if l.Comments != nil {
		go s.followComments(ctx, l.Comments)
	}
	go func() {
		<-ctx.Done()
		l.servers.CompareAndDelete(org, s)
	}()
}

// registerCacheData mounts the cached listings; without listings every
// resource answers 404.
func (s *Server) registerCacheData(router *route.Router) {
	if s.listings == nil {
		(&registry.Registry{}).RegisterRoutes(router, cacheDataPrefix)
		return
	}
	s.listings.registry.RegisterRoutes(router, cacheDataPrefix)
}
