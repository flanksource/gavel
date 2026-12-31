package fixtures

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/flanksource/clicky/task"
)

func (s *StepContext) prepareMonitors(ctx context.Context, specs []MonitorSpec) ([]*liveMonitor, error) {
	var active []*liveMonitor
	for _, spec := range specs {
		if spec.If != "" {
			enabled, _, err := evalStepCEL(spec.If, s.CELVars(nil))
			if err != nil {
				return nil, fmt.Errorf("monitor %s: %w", spec.ID, err)
			}
			if !enabled {
				continue
			}
		}
		probe := *s
		probe.Spec = spec.probeSpec()
		probe.Test.Step = &probe.Spec
		probe.Test.Name = spec.ID
		probe.guards = nil
		active = append(active, &liveMonitor{spec: spec, step: probe, ready: make(chan struct{}), done: make(chan struct{})})
	}
	for _, m := range active {
		m.ctx, m.cancel = context.WithCancelCause(context.WithoutCancel(ctx))
	}
	return active, nil
}

func (s *StepContext) enterMonitors(ctx context.Context) error {
	scope := s.Scope
	if scope.monitors == nil && !s.unguarded {
		fixture, err := s.prepareMonitors(ctx, s.Spec.FixtureMonitors)
		if err != nil {
			return err
		}
		scope.monitorMu.Lock()
		scope.monitors = append([]*liveMonitor{}, fixture...)
		scope.monitorMu.Unlock()
		for _, m := range fixture {
			go m.start(ctx)
		}
	}
	local, err := s.prepareMonitors(ctx, s.Spec.Monitors)
	if err != nil {
		return err
	}
	scope.monitorMu.Lock()
	scope.localMonitors = local
	s.guards = local
	if !s.unguarded {
		s.guards = slices.Concat(scope.monitors, local)
	}
	scope.monitorMu.Unlock()
	for _, m := range local {
		go m.start(ctx)
	}
	for _, m := range s.guards {
		select {
		case <-m.ready:
		case <-ctx.Done():
			return context.Cause(ctx)
		}
	}
	return nil
}

func (m *liveMonitor) start(ctx context.Context) {
	admission, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(m.ctx, cancel)
	err := m.check(admission, true)
	stop()
	cancel()
	if err != nil {
		m.cancel(fmt.Errorf("monitor %s: %w", m.spec.ID, err))
	}
	close(m.ready)
	m.monitor()
}

func (s *StepContext) admit(ctx context.Context) error {
	for _, m := range s.guards {
		if err := context.Cause(m.ctx); err != nil {
			return err
		}
		if !m.spec.Fresh || !m.admitted.Swap(true) {
			continue
		}
		if err := m.check(ctx, true); err != nil {
			m.cancel(fmt.Errorf("monitor %s: %w", m.spec.ID, err))
		}
		if err := context.Cause(m.ctx); err != nil {
			return err
		}
	}
	return ctx.Err()
}

func (s *StepContext) guarded(ctx context.Context, kind Kind) (result FixtureResult) {
	s.Scope.monitorMu.Lock()
	s.Scope.monitorStream, _ = fixtureOutput(ctx).(*outputStream)
	s.Scope.monitorMu.Unlock()
	defer func() {
		s.Scope.monitorMu.Lock()
		s.Scope.monitorStream = nil
		s.Scope.localMonitors = nil
		s.Scope.monitorMu.Unlock()
	}()
	if err := s.enterMonitors(ctx); err != nil {
		s.stopLocalMonitors()
		return stepError(s, err)
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	var stops []func() bool
	for _, m := range s.guards {
		stops = append(stops, context.AfterFunc(m.ctx, func() { cancel(context.Cause(m.ctx)) }))
	}
	if err := s.terminal(); err == nil {
		s.Spec.Monitors = nil
		s.Spec.FixtureMonitors = nil
		s.Test.Step = &s.Spec
		result = runWorkload(ctx, kind, s)
	}
	for _, stop := range stops {
		stop()
	}
	s.stopLocalMonitors()
	if cause := s.terminal(); cause != nil {
		if errors.Is(cause, errMonitorFinished) {
			result = normalizeResult(FixtureResult{Type: s.Spec.Kind, Status: task.StatusSKIP, Error: cause.Error()}, s)
		} else {
			result = stepError(s, cause)
			for _, m := range s.Scope.monitors {
				if tripped := context.Cause(m.ctx); tripped != nil {
					s.Scope.MarkFailed(StepFailure{Step: m.spec.ID, Error: tripped.Error()})
				}
			}
		}
	}
	if result.Metadata == nil {
		result.Metadata = map[string]any{}
	}
	result.Metadata["monitors"] = s.Scope.monitorSnapshot()
	return result
}

func (s *StepContext) stopLocalMonitors() {
	for _, m := range s.Scope.localMonitors {
		m.cancel(nil)
	}
	for _, m := range s.Scope.localMonitors {
		<-m.done
	}
}

func (s *StepContext) terminal() error {
	var finish error
	for _, m := range s.guards {
		err := context.Cause(m.ctx)
		if errors.Is(err, errMonitorFinished) {
			finish = err
			continue
		}
		if err != nil && !errors.Is(err, context.Canceled) {
			return err
		}
	}
	return finish
}
