package workspacessh

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/sandbox"
	"github.com/gliderlabs/ssh"
)

func parse(sess ssh.Session) (Request, error) {
	raw := sess.RawCommand()
	var r Request
	if len(raw) > 65536 {
		return r, errDenied
	}
	if sess.User() == "ws" {
		body, ok := strings.CutPrefix(raw, "workspace-v1 ")
		if !ok {
			return r, errDenied
		}
		data, err := base64.RawURLEncoding.DecodeString(body)
		if err != nil || json.Unmarshal(data, &r) != nil {
			return r, errDenied
		}
		if r.Op != "list" && (r.Repo == "" || !namePattern.MatchString(r.Name)) {
			return r, errDenied
		}
		return r, nil
	}
	r.Login = strings.TrimPrefix(sess.User(), "ws-")
	if r.Login == "" {
		return r, errDenied
	}
	r.Op = "shell"
	if raw != "" {
		r.Op = "exec"
		r.Raw = raw
	}
	return r, nil
}

type Listing struct{ Repo, Name, Ref, Login string }

func (s *Service) list(sess ssh.Session, grants []grant) error {
	rows := []Listing{}
	for _, g := range grants {
		var group []Listing
		err := s.DB.WithContext(sess.Context()).Raw(`SELECT ?::text AS repo,name,ref,'ws-'||id AS login FROM ssh_workspaces WHERE user_id=? AND repo_id=? AND org_id=? ORDER BY name`, g.Repository, g.UserID, g.RepoID, g.OrgID).Scan(&group).Error
		if err != nil {
			return err
		}
		rows = append(rows, group...)
	}
	return json.NewEncoder(sess).Encode(rows)
}

func (s *Service) Handle(sess ssh.Session) {
	code, err := s.run(sess)
	if err != nil {
		logger.Warnf("workspace SSH session failed: %v", err)
		if errors.Is(err, errDenied) {
			fmt.Fprintln(sess.Stderr(), errDenied)
		} else {
			fmt.Fprintln(sess.Stderr(), "workspace session failed, check server logs")
		}
		code = 1
	}
	if err := sess.Exit(code); err != nil {
		logger.Warnf("workspace SSH exit: %v", err)
	}
}

func (s *Service) run(sess ssh.Session) (int, error) {
	r, err := parse(sess)
	if err != nil {
		return 1, err
	}
	creds := identity(sess)
	gs, err := s.grants(sess.Context(), creds, r)
	if err != nil {
		return 1, err
	}
	if r.Op == "list" {
		return 0, s.list(sess, gs)
	}
	if len(gs) != 1 {
		return 1, errDenied
	}
	g := gs[0]
	_, _, tty := sess.Pty()
	if r.Op == "remove" {
		if !g.Policy.Remove {
			return 1, errDenied
		}
	} else {
		if tty != (r.Op == "shell") {
			return 1, errors.New("shell requires a PTY and exec requires a non-PTY session")
		}
		if _, err := g.Policy.authorize(r); err != nil {
			return 1, err
		}
	}
	ctx, cancel := context.WithDeadline(sess.Context(), minTime(g.ExpiresAt, time.Now().Add(s.Timeout)))
	defer cancel()
	l, err := s.claim(ctx, g, r)
	if err != nil {
		return 1, err
	}
	logger.Infof("workspace SSH %s user=%s credential=%s repo=%s workspace=%s", r.Op, g.UserID, g.ID, g.RepoID, l.ID)
	defer s.release(l)
	go s.monitor(ctx, cancel, l, creds, g, r)
	if r.Op == "remove" {
		return 0, s.remove(ctx, l)
	}
	return s.attach(ctx, sess, l, g, r)
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

func (s *Service) monitor(ctx context.Context, cancel context.CancelFunc, l lease, c credential, g grant, r Request) {
	tick := time.NewTicker(15 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			check, done := context.WithTimeout(ctx, 10*time.Second)
			gs, err := s.grants(check, c, r)
			valid := err == nil && len(gs) == 1 && gs[0].ID == g.ID && reflect.DeepEqual(gs[0].Policy, g.Policy)
			if valid {
				res := l.rows(s.DB.WithContext(check)).Update("expires_at", time.Now().Add(2*time.Minute))
				valid = res.Error == nil && res.RowsAffected == 1
			}
			done()
			if !valid {
				cancel()
				return
			}
		}
	}
}

func (s *Service) release(l lease) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := l.rows(s.DB.WithContext(ctx)).Updates(map[string]any{"lease": nil, "expires_at": nil}).Error; err != nil {
		logger.Errorf("release workspace %s: %v", l.ID, err)
	}
}

func (s *Service) attach(ctx context.Context, sess ssh.Session, l lease, g grant, r Request) (code int, err error) {
	template, err := s.Templates.Resolve(ctx, g.OrgID)
	if err != nil {
		return 1, err
	}
	ticket, err := s.Admission.Enter(ctx, g.OrgID, sandbox.Demand{Size: template.Size})
	if err != nil {
		return 1, err
	}
	if err := ticket.Wait(ctx, func(message string) { logger.Infof("workspace %s admission: %s", l.ID, message) }); err != nil {
		return 1, err
	}
	defer ticket.Release()
	env, err := s.open(ctx, &l, g, template)
	if err != nil {
		return 1, err
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		var count int64
		if check := l.rows(s.DB.WithContext(cleanup)).Count(&count).Error; check != nil {
			err = errors.Join(err, check)
		} else if count == 1 {
			actor, lookupErr := s.Templates.Client.GetActor(cleanup, l.actor())
			switch {
			case lookupErr != nil:
				err = errors.Join(err, lookupErr)
			case l.ActorUID == nil || actor.UID != l.ActorUID.String():
				err = errors.Join(err, errors.New("refusing to suspend a different actor"))
			case actor.State == "running":
				err = errors.Join(err, s.Templates.Client.Suspend(cleanup, l.actor()))
			}
		}
	}()
	shell, err := s.ready(ctx, l)
	if err != nil {
		return 1, err
	}
	argv, err := g.Policy.command(r, shell)
	if err != nil {
		return 1, err
	}
	logger.Infof("workspace SSH attached workspace=%s actor=%s", l.ID, l.ActorUID)
	return stream(ctx, sess, env, argv)
}
