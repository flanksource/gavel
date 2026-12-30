package router

import "context"

// Dispatcher places the units of one test or lint run. gavel test --lint calls
// it from both at once, and a test run once for each of its execution roots.
type Dispatcher interface {
	// Dispatch runs every unit once, here or elsewhere, and returns when all have
	// finished. The units arrive without Candidates and Pinned: policy is the
	// dispatcher's. local runs a shard on this machine and meets Target.Run's
	// contract; it may be called concurrently, but not after Dispatch returned. Its
	// caller keeps the results of local shards; those of other targets are the
	// dispatcher's.
	Dispatch(ctx context.Context, units []Unit, local func(ctx context.Context, shard Shard) (Report, error)) error
	// Preview shows where Dispatch would send the units now, for a dry run.
	Preview(ctx context.Context, units []Unit) error
}
