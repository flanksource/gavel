package sandbox

import (
	"context"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/google/uuid"
)

type StickyRequest struct {
	ID, Org, Lease                uuid.UUID
	Name, Template, Action, Epoch string
	Version                       int64
	Hosts                         []string
}
type StickyProxy interface {
	Sticky(context.Context, StickyRequest) error
}

func (s *StickySandboxes) createRemote(ctx context.Context, b StickySandbox, t OrgTemplate) error {
	q := StickyRequest{Action: "create", Org: b.OrgID, ID: b.ID, Name: b.Name, Template: t.Name, Hosts: EgressHosts(s.Egress)}
	if err := s.Proxy.Sticky(ctx, q); err != nil {
		return err
	}
	return s.DB.WithContext(ctx).Exec("UPDATE sticky_sandboxes SET template=?,cpu_millicores=?,memory_bytes=?,status='ready' WHERE id=?", t.Name, t.Size.CPUMillicores, t.Size.MemoryBytes, b.ID).Error
}
func (s *StickySandboxes) acquireRemote(ctx context.Context, b StickySandbox, l *StickyLease) error {
	q := StickyRequest{Action: "acquire", Org: b.OrgID, ID: b.ID, Template: b.Template, Lease: uuid.New()}
	if err := s.Proxy.Sticky(ctx, q); err != nil {
		return err
	}
	stop := make(chan struct{})
	done := make(chan struct{})
	l.closeRemote = func() {
		close(stop)
		<-done
		q.Action = "release"
		cleanup, end := context.WithTimeout(context.Background(), 15*time.Second)
		defer end()
		if err := s.Proxy.Sticky(cleanup, q); err != nil {
			logger.Errorf("release sticky lease %s: %v", q.Lease, err)
		}
	}
	go func() {
		defer close(done)
		tick := time.NewTicker(15 * time.Second)
		defer tick.Stop()
		q.Action = "renew"
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				check, end := context.WithTimeout(context.Background(), 10*time.Second)
				err := s.Proxy.Sticky(check, q)
				end()
				if err != nil {
					s.stopRun(b.ID, err)
					return
				}
			}
		}
	}()
	return nil
}
