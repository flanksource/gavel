package router

import "github.com/flanksource/gavel/sdk/status"

// Route records what happened to one shard, as a run publishes it.
type Route = status.Route

// Route outcomes.
const (
	RouteRunning   = status.RouteRunning
	RouteDone      = status.RouteDone
	RouteBusy      = status.RouteBusy
	RouteLost      = status.RouteLost
	RouteFailed    = status.RouteFailed
	RouteCancelled = status.RouteCancelled
)
