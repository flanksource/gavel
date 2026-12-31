package fixtures

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/flanksource/clicky/task"
)

var errMonitorFinished = errors.New("finishWhen satisfied")

type liveMonitor struct {
	spec            MonitorSpec
	step            StepContext
	ctx             context.Context
	cancel          context.CancelCauseFunc
	done, ready     chan struct{}
	admitted        atomic.Bool
	gate            sync.Mutex
	mu              sync.Mutex
	samples         []map[string]any
	count, failures int
	lastError       string
	records         map[string]any
}

func (s *StepScope) publishMonitors() {
	s.monitorMu.Lock()
	stream := s.monitorStream
	s.monitorMu.Unlock()
	if stream != nil {
		stream.setMetadata("monitors", scrubbed(s, s.monitorSnapshot()))
	}
}

func (s *StepScope) monitorSnapshot() map[string]any {
	s.monitorMu.Lock()
	defer s.monitorMu.Unlock()
	if len(s.monitors)+len(s.localMonitors) == 0 {
		return nil
	}
	out := map[string]any{}
	for _, m := range slices.Concat(s.monitors, s.localMonitors) {
		out[m.spec.ID] = m.snapshot()
	}
	return out
}

func (m *liveMonitor) snapshot() map[string]any {
	m.mu.Lock()
	defer m.mu.Unlock()
	info := map[string]any{}
	if n := len(m.samples); n > 0 {
		maps.Copy(info, m.samples[n-1])
	}
	info["samples"] = slices.Clone(m.samples)
	info["sampleCount"], info["failureCount"] = m.count, m.failures
	if m.lastError != "" {
		info["lastError"] = m.lastError
	}
	if m.records != nil {
		info["records"] = m.records
	}
	return info
}

func (m *liveMonitor) observe(ctx context.Context) (map[string]any, error) {
	spec := m.spec.probeSpec()
	opts, test := m.step.Opts, m.step.Test
	opts.Scope = NewStepScope(m.step.Scope.Env.Environ())
	opts.Scope.secrets = m.step.Scope.secrets
	opts.Progress = nil
	opts.Resume = nil
	test.Step, test.Name = &spec, spec.ID
	for id, value := range m.step.Scope.StepOutputs() {
		if id == spec.ID {
			continue
		}
		if err := opts.Scope.SetOutputs(id, value.(map[string]any), nil); err != nil {
			return nil, err
		}
	}
	ctx = withFixtureTask(withFixtureOutput(ctx, io.Discard), nil)
	ctx = withFixtureProcess(withStepOutput(ctx, nil), nil)
	result := runStep(ctx, test, opts)
	outputs, _ := opts.Scope.StepOutputs()[spec.ID].(map[string]any)
	_, err := opts.Scope.Teardown(context.WithoutCancel(ctx))
	if !completedStatus(result.Status) {
		err = errors.Join(err, fmt.Errorf("probe %s: %s", result.Status, result.Error))
	}
	return outputs, err
}

func (m *liveMonitor) sample(ctx context.Context, admission bool) WaitProbe {
	outputs, err := m.observe(ctx)
	if ctx.Err() != nil {
		return WaitProbe{FailWhen: true, Error: context.Cause(ctx)}
	}
	ready, finish := false, false
	if err == nil {
		ready, finish, err = m.judge(outputs, admission)
	}
	if recErr := m.record(ctx, outputs, err); recErr != nil {
		err = errors.Join(err, recErr)
	}
	m.step.Scope.publishMonitors()
	if err != nil {
		if m.spec.ContinueOnError {
			return WaitProbe{Until: true}
		}
		return WaitProbe{FailWhen: true, Error: err}
	}
	if finish {
		m.cancel(fmt.Errorf("monitor %s: %w", m.spec.ID, errMonitorFinished))
	}
	return WaitProbe{Until: ready}
}

func (m *liveMonitor) judge(outputs map[string]any, admission bool) (bool, bool, error) {
	vars := m.step.CELVars(outputs)
	if w := m.spec.Wait; w != nil {
		if w.FailWhen != "" {
			failed, _, err := evalStepCEL(w.FailWhen, vars)
			if err != nil {
				return false, false, err
			}
			if failed {
				return false, false, fmt.Errorf("wait.failWhen: %s", w.FailWhen)
			}
		}
		if admission {
			ok, _, err := evalStepCEL(w.Until, vars)
			if err != nil || !ok {
				return false, false, err
			}
		}
	}
	if expr := m.spec.CEL; expr != "" {
		ok, _, err := evalStepCEL(expr, vars)
		if err != nil {
			return false, false, err
		}
		if !ok {
			return false, false, fmt.Errorf("cel: %s is false", expr)
		}
	}
	if expr := m.spec.FinishWhen; expr != "" {
		finish, _, err := evalStepCEL(expr, vars)
		return true, finish, err
	}
	return true, false, nil
}

func (m *liveMonitor) record(ctx context.Context, out map[string]any, probeErr error) error {
	sample := map[string]any{}
	maps.Copy(sample, out)
	sample["lastSampleAt"] = time.Now().UTC().Format(time.RFC3339Nano)
	var ref map[string]any
	var storeErr error
	if rec := m.spec.Records; rec != nil {
		row := map[string]any{"sampled_at": sample["lastSampleAt"], "monitor": m.spec.ID}
		if values, ok := sample["row"].(map[string]any); ok {
			maps.Copy(row, values)
		} else {
			maps.Copy(row, out)
		}
		result, err := recordEvalRows(ctx, &m.step, []map[string]any{row}, rec.Kind)
		if err != nil {
			storeErr = err
			probeErr = errors.Join(probeErr, err)
		}
		ref, _ = result["records"].(map[string]any)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.records = ref
	m.count++
	if probeErr != nil {
		m.failures++
		m.lastError = probeErr.Error()
		sample["error"] = m.lastError
	}
	m.samples = append(m.samples, sample)
	if len(m.samples) > 100 {
		m.samples = m.samples[1:]
	}
	return storeErr
}

func (m *liveMonitor) check(ctx context.Context, admission bool) error {
	m.gate.Lock()
	defer m.gate.Unlock()
	if err := context.Cause(m.ctx); err != nil {
		return err
	}
	if !admission || m.spec.Wait == nil {
		return m.sample(ctx, admission).Error
	}
	policy := m.spec.admission()
	ctx, cancel := context.WithTimeout(ctx, policy.Timeout.Std())
	defer cancel()
	report, _ := waiter{policy: policy, clock: realClock{}, rand: defaultRand, probe: func(c context.Context) WaitProbe { return m.sample(c, true) }}.run(ctx)
	if report.Outcome != WaitSatisfied {
		return errors.New(report.Error)
	}
	return nil
}

func (m *liveMonitor) monitor() {
	defer close(m.done)
	interval := 5 * time.Second
	if m.spec.Interval != nil {
		interval = m.spec.Interval.Std()
	}
	delay := interval
	if m.spec.InitialDelay != nil {
		delay = m.spec.InitialDelay.Std()
	}
	for {
		if err := (realClock{}).Sleep(m.ctx, delay); err != nil {
			return
		}
		if err := m.check(m.ctx, false); err != nil {
			m.cancel(fmt.Errorf("monitor %s: %w", m.spec.ID, err))
			return
		}
		delay = interval
	}
}

func (s *StepScope) stopMonitors() []FixtureResult {
	var results []FixtureResult
	for _, m := range s.monitors {
		m.cancel(nil)
		<-m.done
		result := FixtureResult{Name: m.spec.ID, Type: "monitor", Status: task.StatusPASS, Metadata: map[string]any{"monitor": m.snapshot()}}
		if err := context.Cause(m.ctx); !errors.Is(err, context.Canceled) && !errors.Is(err, errMonitorFinished) {
			result = result.Failf("%s", err)
		}
		if m.failures > 0 && m.spec.ContinueOnError {
			result.Status = task.StatusWarning
		}
		results = append(results, result)
	}
	return results
}
