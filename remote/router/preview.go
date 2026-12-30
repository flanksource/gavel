package router

import (
	"context"
	"errors"
	"sync"
	"time"
)

// Placement is where a unit would go if every target kept the room it has now.
type Placement struct {
	Unit     Unit
	Target   string
	Estimate time.Duration
	Reason   string
}

// Preview reads the room of every target and places the units without opening
// a target or running anything. The losses are the targets it could not reach;
// the error is for units left without a target.
func Preview(ctx context.Context, opts Options) ([]Placement, []*LostError, error) {
	if err := opts.validate(); err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	r := newRouter(ctx, opts)
	var reading sync.WaitGroup
	for _, t := range r.targets {
		reading.Go(func() { t.preview() })
	}
	reading.Wait()
	if err := context.Cause(ctx); err != nil {
		return nil, nil, err
	}
	var losses []*LostError
	for _, t := range r.targets {
		if t.loss != nil {
			losses = append(losses, t.loss)
		}
	}
	r.failStranded()
	plan := r.plan()
	var placements []Placement
	for _, t := range r.targets {
		for _, a := range plan[t] {
			placements = append(placements, Placement{Unit: a.Unit, Target: t.Name(), Estimate: a.estimate.Duration, Reason: reason(t, []assignment{a})})
		}
	}
	return placements, losses, errors.Join(r.errs...)
}

func (t *target) preview() {
	ctx, cancel := context.WithTimeout(t.ctx, loadTimeout)
	defer cancel()
	room, err := t.Load(ctx)
	if err == nil {
		err = room.check()
	}
	if err != nil {
		t.state, t.loss = lost, lossOf(t, "connect", err)
		return
	}
	t.setRoom(room)
}

// lossOf is err as a loss of t, which it may be already.
func lossOf(t Target, stage string, err error) *LostError {
	var loss *LostError
	if errors.As(err, &loss) {
		return loss
	}
	return &LostError{Target: t.Name(), Stage: stage, Err: err}
}
