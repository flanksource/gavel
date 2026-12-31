package main

import (
	"context"
	"maps"
	"time"

	"github.com/google/uuid"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/ai/aiuse"
	"github.com/flanksource/gavel/builder/client"
	"github.com/flanksource/gavel/remote/provision"
)

// jobUsagePause is how often a builder measures its jobs, and so how often it is asked.
var jobUsagePause = 5 * time.Second

// jobReader tells the jobs of the user that run on a builder now.
type jobReader interface {
	Jobs(ctx context.Context, runner string) ([]client.Job, error)
	Close() error
}

// builderWatch asks one builder what the run's jobs there use, for the live page:
// a job's own events do not tell while it runs.
type builderWatch struct {
	jobs map[string]*remoteStatus // by ID
	stop context.CancelFunc
}

// watchUsage has the page show what the job uses until the end it returns is called.
func (o *remoteOffload) watchUsage(runner, id string, status *remoteStatus) (end func()) {
	if o.ui == nil || o.usage == nil {
		return func() {}
	}
	cfg, err := o.runners.Config(runner)
	if err != nil || cfg.SSH == nil || !cfg.SSH.UsesAPI() {
		return func() {} // over ssh a connection knows its own jobs alone
	}
	o.watchMu.Lock()
	defer o.watchMu.Unlock()
	watch := o.watches[runner]
	if watch == nil {
		ctx, stop := context.WithCancel(o.ctx)
		watch = &builderWatch{jobs: map[string]*remoteStatus{}, stop: stop}
		if o.watches == nil {
			o.watches = map[string]*builderWatch{}
		}
		o.watches[runner] = watch
		go o.followUsage(ctx, runner, watch)
	}
	watch.jobs[id] = status
	return func() {
		o.watchMu.Lock()
		defer o.watchMu.Unlock()
		delete(watch.jobs, id)
		if len(watch.jobs) == 0 && o.watches[runner] == watch {
			watch.stop()
			delete(o.watches, runner)
		}
	}
}

func (o *remoteOffload) followUsage(ctx context.Context, runner string, watch *builderWatch) {
	for {
		select {
		case <-time.After(jobUsagePause):
		case <-ctx.Done():
			return
		}
		running, err := o.usage.Jobs(ctx, runner)
		if err != nil {
			logger.V(1).Infof("%s: what its jobs use: %v", runner, err)
			continue
		}
		o.watchMu.Lock()
		watched := maps.Clone(watch.jobs)
		o.watchMu.Unlock()
		for _, job := range running {
			if status := watched[job.ID]; status != nil {
				status.uses(job)
			}
		}
	}
}

// uses notes what the builder tells of the work's job. An answer that was on its
// way as the job ended does not replace the job's last word.
func (s *remoteStatus) uses(job client.Job) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.measured || job.ID != s.work.Job {
		return
	}
	s.measured = job.Done()
	if job.Usage != nil {
		s.work.Usage = job.Usage
	}
	if job.Trace {
		s.offload.setTrace(s.work.ID, s.offload.dashboard(s.work.Runner).Job(job.ID))
	}
	s.publish()
}

// usedAI has the run count what the work's calls to models used in all so far.
// Work that is placed again is work of its own: what it used before was real.
func (s *remoteStatus) usedAI(totals []client.AIUsage) {
	if len(totals) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.meterID == "" {
		s.meterID = "remote work " + uuid.NewString()
	}
	aiuse.From(s.offload.ctx).Report(s.meterID, totals)
	s.work.AI = totals
	s.publish()
}

func (s *remoteStatus) publish() {
	if s.work.State != "" {
		s.offload.setWork(s.work)
	}
}

func (o *remoteOffload) dashboard(runner string) provision.PrivateURL {
	if o.runners == nil {
		return ""
	}
	cfg, err := o.runners.Config(runner)
	if err != nil || cfg.SSH == nil {
		return ""
	}
	return provision.PrivateURL(cfg.SSH.Dashboard)
}

// setTrace tells the live page alone where the builder's dashboard shows the work.
func (o *remoteOffload) setTrace(id string, address provision.PrivateURL) {
	if o.ui == nil || address == "" {
		return
	}
	o.workMu.Lock()
	defer o.workMu.Unlock()
	if o.traces == nil {
		o.traces = map[string]string{}
	}
	if o.traces[id] != string(address) {
		o.traces[id] = string(address)
		o.ui.SetRemoteTraces(o.traces)
	}
}
