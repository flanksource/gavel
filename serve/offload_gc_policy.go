package serve

import (
	"context"
	"errors"
	"slices"
	"time"

	commonsgit "github.com/flanksource/commons-db/git"
)

const offloadMinimumAge = time.Hour

type offloadGCPolicy struct {
	interval      time.Duration
	jobLifetime   time.Duration
	baseLifetime  time.Duration
	targetBytes   int64
	underPressure bool
}

func offloadPolicy(used, limit int64) offloadGCPolicy {
	policy := offloadGCPolicy{interval: offloadGCInterval, jobLifetime: offloadRefLifetime, baseLifetime: offloadBaseLifetime}
	low := limit - limit/5
	if limit <= 0 || (used < limit && used <= low) {
		return policy
	}
	pressure := 1.0
	if used < limit {
		pressure = float64(used-low) / float64(limit-low)
	}
	shorten := func(normal, minimum time.Duration) time.Duration {
		return normal - time.Duration(float64(normal-minimum)*pressure)
	}
	policy.interval = shorten(policy.interval, 5*time.Minute)
	policy.jobLifetime = shorten(policy.jobLifetime, 24*time.Hour)
	policy.baseLifetime = shorten(policy.baseLifetime, 7*24*time.Hour)
	if used >= limit {
		policy.underPressure = true
		policy.targetBytes = low
	}
	return policy
}

// Git counts shared history once across the retained tips. Search over prefixes
// of the oldest-first candidate list to avoid walking the graph for every ref.
func offloadPressureRefs(ctx context.Context, repo *commonsgit.Bare, plan offloadRefPlan, target int64) ([]offloadRef, error) {
	if len(plan.candidates) == 0 {
		return nil, nil
	}
	tips := make([]string, 0, 1+len(plan.kept)+len(plan.candidates))
	head, err := repo.Resolve(ctx, "HEAD")
	if err != nil && !errors.Is(err, commonsgit.ErrRevisionNotFound) {
		return nil, err
	}
	if head != "" {
		tips = append(tips, head)
	}
	for _, ref := range plan.kept {
		tips = append(tips, ref.sha)
	}
	pinnedBytes, err := repo.ReachableObjectBytes(ctx, tips)
	if err != nil {
		return nil, err
	}
	target = max(target, pinnedBytes)
	for _, ref := range slices.Backward(plan.candidates) {
		tips = append(tips, ref.sha)
	}
	lo, hi := 0, len(plan.candidates)
	for lo < hi {
		mid := lo + (hi-lo)/2
		usage, err := repo.ReachableObjectBytes(ctx, tips[:len(tips)-mid])
		if err != nil {
			return nil, err
		}
		if usage <= target {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return plan.candidates[:lo], nil
}
