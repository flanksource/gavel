package statecache

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var lookupCount = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "gavel_state_cache_reads_total", Help: "State cache record reads by domain, tier and result.",
}, []string{"domain", "tier", "result"})

var lookupDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
	Name: "gavel_state_cache_lookup_seconds", Help: "Latency of a state-cache batch lookup.",
}, []string{"domain"})
