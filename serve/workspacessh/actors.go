package workspacessh

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/flanksource/captain/pkg/substrate"
	commonsgit "github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/sandbox"
	"github.com/flanksource/gavel/serve/csicontroller"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type workspace struct {
	ID                    uuid.UUID
	Name, Ref, SHA, State string
	ActorUID              *uuid.UUID
}

func (w workspace) actor() string { return "ws-" + w.ID.String() }

func (s *Service) lookup(ctx context.Context, g grant, r Request) (workspace, error) {
	var w workspace
	db := s.DB.WithContext(ctx).Table("ssh_workspaces").Where("org_id=? AND repo_id=? AND user_id=?", g.OrgID, g.RepoID, g.UserID)
	if r.Login != "" {
		db = db.Where("id::text=?", r.Login)
	} else {
		db = db.Where("name=?", r.Name)
	}
	err := db.Take(&w).Error
	if errors.Is(err, gorm.ErrRecordNotFound) && r.Login == "" && r.Op == "shell" && g.Policy.Create {
		return s.seed(ctx, g, r)
	}
	if err != nil {
		return w, fmt.Errorf("lookup workspace: %w", err)
	}
	if r.Ref != "" && r.Ref != w.Ref {
		return w, errors.New("workspace already exists at another seed ref")
	}
	return w, nil
}

func (s *Service) seed(ctx context.Context, g grant, r Request) (workspace, error) {
	w := workspace{ID: uuid.New(), Name: r.Name, Ref: r.Ref, State: "creating"}
	repo, err := sandbox.LoadRepo(ctx, s.DB, g.OrgID, g.RepoID)
	if err != nil {
		return w, err
	}
	if w.Ref == "" {
		w.Ref = repo.DefaultBranch
	}
	if !refPattern.MatchString(w.Ref) || strings.Contains(w.Ref, "..") {
		return w, errors.New("invalid or missing seed ref")
	}
	dir, err := s.Sources.GitDir(ctx, repo)
	if err != nil {
		return w, err
	}
	w.SHA, err = (&commonsgit.Bare{Dir: dir}).Resolve(ctx, w.Ref)
	if err != nil {
		return w, fmt.Errorf("resolve seed ref %s: %w", w.Ref, err)
	}
	err = s.DB.WithContext(ctx).Exec(`INSERT INTO ssh_workspaces(id,org_id,repo_id,user_id,name,ref,sha,state)
 VALUES(?,?,?,?,?,?,?,?)`, w.ID, g.OrgID, g.RepoID, g.UserID, w.Name, w.Ref, w.SHA, w.State).Error
	return w, err
}

type lease struct {
	workspace
	id uuid.UUID
}

func (l lease) rows(db *gorm.DB) *gorm.DB {
	return db.Table("ssh_workspaces").Where("id=? AND lease=?", l.ID, l.id)
}

func (s *Service) claim(ctx context.Context, g grant, r Request) (lease, error) {
	w, err := s.lookup(ctx, g, r)
	if err != nil {
		return lease{}, err
	}
	l := lease{workspace: w, id: uuid.New()}
	result := s.DB.WithContext(ctx).Raw(`UPDATE ssh_workspaces SET lease=?,expires_at=now()+interval '2 minutes'
 WHERE id=? AND (lease IS NULL OR expires_at<now()) RETURNING *`, l.id, w.ID).Scan(&l.workspace)
	if result.Error != nil {
		return l, result.Error
	}
	if result.RowsAffected != 1 {
		return l, errors.New("workspace busy")
	}
	return l, nil
}

func (s *Service) open(ctx context.Context, l *lease, g grant, t sandbox.OrgTemplate) (*substrate.Env, error) {
	c := s.Templates.Client
	opts := substrate.Environment{ID: l.actor(), Template: t.Name}
	if l.ActorUID == nil {
		if !g.Policy.Create || l.State != "creating" {
			return nil, errDenied
		}
		opts.BeforeResume = func(ctx context.Context, uid string) error {
			return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
				spec := sandbox.WorkspaceSpec{Org: g.OrgID, RepoID: g.RepoID, Ref: l.SHA, Interactive: true}
				if err := (csicontroller.Registry{DB: tx}).Register(ctx, uid, spec); err != nil {
					return err
				}
				res := l.rows(tx).Update("actor_uid", uid)
				if res.Error != nil {
					return res.Error
				}
				if res.RowsAffected != 1 {
					return errors.New("workspace lease lost")
				}
				actor := uuid.MustParse(uid)
				l.ActorUID = &actor
				return nil
			})
		}
		return c.Create(ctx, opts)
	}
	if l.State == "deleting" {
		return nil, errors.New("workspace deletion pending")
	}
	actor, err := c.GetActor(ctx, opts.ID)
	if err != nil {
		return nil, err
	}
	if actor.UID != l.ActorUID.String() {
		return nil, errors.New("workspace actor UID changed")
	}
	if actor.State == "suspended" {
		if err := c.Resume(ctx, opts.ID); err != nil {
			return nil, err
		}
	}
	return c.Open(ctx, opts)
}

func (s *Service) ready(ctx context.Context, l lease) (string, error) {
	c := s.Templates.Client
	for {
		actor, err := c.GetActor(ctx, l.actor())
		if err != nil {
			return "", err
		}
		if l.ActorUID == nil || actor.UID != l.ActorUID.String() {
			return "", errors.New("workspace actor UID mismatch")
		}
		switch actor.State {
		case "running":
			var shell string
			result := s.DB.WithContext(ctx).Raw(`SELECT w.shell FROM workspace_volumes w JOIN workspace_volumes c ON w.actor_uid=c.actor_uid AND w.node=c.node
 WHERE w.actor_uid=? AND w.profile='workspace' AND c.profile='cache' AND w.deleted_at IS NULL AND c.deleted_at IS NULL AND w.shell IS NOT NULL AND w.node=?`, actor.UID, actor.AssignedNode).Scan(&shell)
			if result.Error != nil {
				return "", result.Error
			}
			if result.RowsAffected != 1 || actor.AssignedNode == "" {
				return "", errors.New("interactive workspace and cache must be staged on the assigned node with a shell")
			}
			if l.State == "creating" {
				if err := c.PinToNode(ctx, l.actor(), map[string]string{sandbox.WorkspaceNodeLabel: actor.AssignedNode}); err != nil {
					return "", err
				}
			}
			res := l.rows(s.DB.WithContext(ctx)).Update("state", "ready")
			if res.Error != nil {
				return "", res.Error
			}
			if res.RowsAffected != 1 {
				return "", errors.New("workspace lease lost")
			}
			return shell, nil
		case "suspended", "resuming":
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(time.Second):
			}
		default:
			return "", fmt.Errorf("actor state %s requires recovery", actor.State)
		}
	}
}

func (s *Service) remove(ctx context.Context, l lease) error {
	db := s.DB.WithContext(ctx)
	if l.ActorUID != nil {
		c := s.Templates.Client
		actor, err := c.GetActor(ctx, l.actor())
		if err != nil {
			return err
		}
		if actor.UID != l.ActorUID.String() {
			return errors.New("workspace actor UID changed")
		}
		env, err := c.Open(ctx, substrate.Environment{ID: l.actor()})
		if err != nil {
			return err
		}
		res := l.rows(db).Update("state", "deleting")
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != 1 {
			return errors.New("workspace lease lost")
		}
		if err := env.Delete(ctx); err != nil {
			return err
		}
	}
	return db.Exec("DELETE FROM ssh_workspaces WHERE id=? AND lease=?", l.ID, l.id).Error
}
