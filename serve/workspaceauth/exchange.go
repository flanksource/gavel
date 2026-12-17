package workspaceauth

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	commonsgit "github.com/flanksource/commons-db/git"
	"github.com/flanksource/gavel/internal/proxygrant"
	"github.com/flanksource/gavel/sandbox"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func (p Policy) scopes() []string {
	out := []string{"workspace:list"}
	if p.Worker {
		out = append(out, "workspace:worker", "workspace:sync:up", "workspace:sync:down")
		if p.Sticky {
			out = append(out, "workspace:sticky")
		}
		if len(p.Ports) > 0 {
			out = append(out, "workspace:connect")
		}
	}
	if p.Create {
		out = append(out, "workspace:create")
	}
	if p.Shell {
		out = append(out, "workspace:shell")
	}
	if p.Remove {
		out = append(out, "workspace:remove")
	}
	if p.Exec {
		out = append(out, "workspace:exec:any")
	}
	if len(p.Commands) > 0 {
		out = append(out, "workspace:exec:restricted")
	}
	return out
}
func (s *Service) Exchange(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodPost || !proxygrant.ServiceAuthorized(r, s.ServiceToken) {
		http.Error(w, "service authentication required", http.StatusUnauthorized)
		return
	}
	var q Exchange
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32768))
	dec.DisallowUnknownFields()
	if dec.Decode(&q) != nil || dec.Decode(new(json.RawMessage)) != io.EOF || (q.Fingerprint == "") == (q.Token == "") {
		http.Error(w, "invalid exchange", http.StatusBadRequest)
		return
	}
	out, err := s.exchange(r.Context(), q, r.URL.Path == "/api/proxy/ssh/lookup")
	if err != nil {
		http.Error(w, "workspace access denied", http.StatusForbidden)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(out); err != nil {
		return
	}
}

type Identity struct {
	UserID       uuid.UUID `json:"userId"`
	Repositories []string  `json:"repositories"`
}

func (s *Service) exchange(ctx context.Context, q Exchange, lookup bool) (any, error) {
	c := credential{Fingerprint: q.Fingerprint}
	kind := keyType
	if q.Token != "" {
		a, err := verify(q.Token, bearerType, s.Key.Public().(ed25519.PublicKey), s.URL, s.Audience)
		if err != nil {
			return nil, err
		}
		c.TokenID = a.Credential
		kind = bearerType
		if q.Repository != "" && q.Repository != a.Repository {
			return nil, errDenied
		}
	}
	gs, err := s.grants(ctx, c, Request{Repo: q.Repository})
	if err != nil || len(gs) == 0 {
		return nil, errDenied
	}
	if lookup {
		identity := Identity{UserID: gs[0].UserID}
		for _, g := range gs {
			if g.UserID != identity.UserID {
				return nil, errDenied
			}
			identity.Repositories = append(identity.Repositories, g.Repository)
		}
		return identity, nil
	}
	if len(gs) != 1 || len(strings.Fields(q.Scope)) != 1 || strings.TrimSpace(q.Scope) != q.Scope || q.Repository == "" {
		return nil, errDenied
	}
	g := gs[0]
	if q.Owner != "" && q.Owner != g.UserID.String() {
		return nil, errDenied
	}
	if q.WorkspaceID != "" {
		if _, err := uuid.Parse(q.WorkspaceID); err != nil || q.Owner == "" {
			return nil, errDenied
		}
	}
	if q.Scope != "workspace:list" && (!proxygrant.NamePattern.MatchString(q.Workspace) || g.Workspace != "" && g.Workspace != q.Workspace) {
		return nil, errDenied
	}
	if q.Scope == "workspace:list" {
		q.Workspace = g.Workspace
	}
	if q.Scope == "workspace:worker" {
		if q.Worker == nil || !g.Policy.Worker || q.Worker.Sticky && !g.Policy.Sticky || !proxygrant.NamePattern.MatchString(q.Worker.Runner) {
			return nil, errDenied
		}
		id, err := uuid.Parse(q.Worker.Run)
		if err != nil || id == uuid.Nil || id.String() != q.Worker.Run {
			return nil, errDenied
		}
		hash, err := hex.DecodeString(q.Worker.SHA)
		if err != nil || len(hash) != 20 && len(hash) != 32 {
			return nil, errDenied
		}
	} else if q.Worker != nil || slices.Contains([]string{"workspace:sync:up", "workspace:sync:down", "workspace:connect", "workspace:sticky"}, q.Scope) {
		return nil, errDenied
	}
	if q.Actor != "" {
		if q.WorkspaceID == "" || q.Ref == "" || !slices.Contains([]string{"workspace:worker", "workspace:shell", "workspace:exec:any", "workspace:exec:restricted"}, q.Scope) {
			return nil, errDenied
		}
		if _, err := uuid.Parse(q.Actor); err != nil {
			return nil, errDenied
		}
	}
	return s.sign(ctx, g, q, kind)
}
func (s *Service) sign(ctx context.Context, g grant, q Exchange, kind string) (Reply, error) {
	scope := strings.Join(g.Policy.scopes(), " ")
	if q.Scope != "" {
		for _, v := range strings.Fields(q.Scope) {
			if !slices.Contains(g.Policy.scopes(), v) {
				return Reply{}, errDenied
			}
		}
		scope = q.Scope
	}
	if q.Token != "" { // Revalidation must never turn a channel check into a new bearer credential.
		kind = "gavel-workspace-channel+jwt"
	}
	snap, err := s.balance(ctx, g.OrgID)
	if err != nil {
		return Reply{}, err
	}
	now := time.Now()
	until := g.ExpiresAt
	if q.Scope != "" && until.After(now.Add(5*time.Minute)) {
		until = now.Add(5 * time.Minute)
	}
	claims := Access{Worker: q.Worker, Ports: g.Policy.Ports, RegisteredClaims: jwt.RegisteredClaims{ID: uuid.NewString(), Issuer: s.URL, Audience: jwt.ClaimStrings{s.Audience}, Subject: g.UserID.String(), IssuedAt: jwt.NewNumericDate(now), NotBefore: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(until)}, OrgID: g.OrgID, RepoID: g.RepoID, Credential: g.ID, Repository: g.Repository, Fingerprint: q.Fingerprint, Workspace: q.Workspace, WorkspaceID: q.WorkspaceID, Scope: scope, Version: snap.Version, Budget: snap}
	if slices.Contains(strings.Fields(scope), "workspace:exec:restricted") {
		claims.Commands = g.Policy.Commands
	}
	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
	token.Header["kid"] = keyID(s.Key.Public().(ed25519.PublicKey))
	token.Header["typ"] = kind
	raw, err := token.SignedString(s.Key)
	if err != nil {
		return Reply{}, err
	}
	out := Reply{Token: raw, TokenType: "Bearer", Expires: int64(until.Sub(now).Seconds()), Scope: scope}
	if q.Scope == "workspace:create" || q.Scope == "workspace:worker" && q.WorkspaceID == "" && q.Actor == "" {
		repo, err := sandbox.LoadRepo(ctx, s.DB, g.OrgID, g.RepoID)
		if err != nil {
			return Reply{}, err
		}
		out.Ref = q.Ref
		if out.Ref == "" {
			out.Ref = repo.DefaultBranch
		}
		if !refPattern.MatchString(out.Ref) || strings.Contains(out.Ref, "..") {
			return Reply{}, errDenied
		}
		dir, err := s.Sources.GitDir(ctx, repo)
		if err != nil {
			return Reply{}, err
		}
		out.SHA, err = (&commonsgit.Bare{Dir: dir}).Resolve(ctx, out.Ref)
		if err != nil {
			return Reply{}, err
		}
	}
	if q.Actor != "" {
		out.Volumes = map[string]string{}
		for _, profile := range []string{proxygrant.ProfileWorkspace, proxygrant.ProfileCache} {
			grant := proxygrant.WorkspaceGrant{Org: g.OrgID.String(), Repo: g.Repository, Ref: q.Ref, Profile: profile, Actor: &proxygrant.WorkspaceActor{UID: q.Actor}}
			out.Volumes[profile], err = proxygrant.SignWorkspaceGrant(proxygrant.WorkspaceGrantOptions{Key: s.Key, Issuer: s.URL, Audience: s.Audience, Now: now, Grant: grant})
			if err != nil {
				return Reply{}, err
			}
		}
	}
	return out, nil
}
