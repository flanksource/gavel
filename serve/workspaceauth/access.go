package workspaceauth

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/flanksource/gavel/budget"
	"github.com/flanksource/gavel/internal/proxygrant"

	"github.com/flanksource/gavel/api"
	"github.com/flanksource/gavel/sandbox"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service struct {
	Plans                                 budget.Plans
	RunLifetime                           time.Duration
	DB                                    *gorm.DB
	Members                               *api.Members
	Access                                *api.AccessTokenVerifier
	Issuer                                string
	Sources                               *sandbox.Sources
	Key                                   ed25519.PrivateKey
	ServiceToken, URL, Audience, ProxyURL string
	Client                                *http.Client
	// CachesOnly says gavel-proxy serves only runs' caches, which don't count towards an
	// organization's storage budget. It keeps one storage limit for caches and SSH workspaces.
	CachesOnly bool
}

type credential struct {
	Fingerprint string
	TokenID     uuid.UUID
}
type grant struct {
	Workspace                  string
	ID, OrgID, RepoID, UserID  uuid.UUID
	Subject, Repository, Rules string
	ExpiresAt                  time.Time
	Policy                     Policy `gorm:"-"`
}

func (s *Service) grants(ctx context.Context, c credential, r Request) ([]grant, error) {
	if (c.TokenID == uuid.Nil) == (c.Fingerprint == "") {
		return nil, errDenied
	}
	query := s.DB.WithContext(ctx).Table("workspace_access a").
		Select("a.id,a.org_id,a.repo_id,a.user_id,a.expires_at,a.workspace,a.policy::text AS rules,u.clerk_user_id AS subject,lower(CASE WHEN r.source='push' THEN o.slug || '/' || r.name ELSE r.name END) AS repository").
		Joins("JOIN users u ON u.id=a.user_id JOIN orgs o ON o.id=a.org_id AND o.issuer=u.issuer JOIN repos r ON r.id=a.repo_id AND r.org_id=o.id").
		Where("a.expires_at>now() AND u.issuer=? AND (r.source='push' OR (r.source='github' AND EXISTS (SELECT FROM github_installations i WHERE i.id=r.installation_id AND i.org_id=o.id AND i.suspended_at IS NULL)))", s.Issuer)
	if c.TokenID != uuid.Nil {
		query = query.Where("a.id=? AND a.key_id IS NULL", c.TokenID)
	} else {
		query = query.Joins("JOIN user_ssh_keys k ON k.id=a.key_id AND k.user_id=u.id").Where("k.fingerprint=?", c.Fingerprint)
	}

	var all, allowed []grant
	if err := query.Scan(&all).Error; err != nil {
		return nil, err
	}
	for _, g := range all {
		if r.Repo != "" && g.Repository != r.Repo {
			continue
		}
		orgs, err := s.Members.Orgs(ctx, g.Subject)
		if err != nil {
			return nil, err
		}
		for _, org := range orgs {
			if org.ID == g.OrgID {
				if err := json.Unmarshal([]byte(g.Rules), &g.Policy); err != nil {
					return nil, err
				}
				allowed = append(allowed, g)
			}
		}
	}
	return allowed, nil
}

type Issue struct {
	Workspace string     `json:"workspace,omitempty"`
	RepoID    uuid.UUID  `json:"repoId"`
	UserID    uuid.UUID  `json:"userId"`
	KeyID     *uuid.UUID `json:"keyId,omitempty"`
	ExpiresAt time.Time  `json:"expiresAt"`
	Policy    Policy     `json:"policy"`
}

func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok {
		http.Error(w, "OAuth token required", http.StatusUnauthorized)
		return
	}
	sub, err := s.Access.Verify(r.Context(), raw)
	if err != nil {
		http.Error(w, "invalid access token", http.StatusUnauthorized)
		return
	}
	scope, err := s.Members.ForAccessToken(r.Context(), sub, r.Header.Get("X-Gavel-Org"))
	if err != nil || !scope.IsAdmin() {
		http.Error(w, "organization administrator required", http.StatusForbidden)
		return
	}
	db := s.DB.WithContext(r.Context())
	if r.Method == http.MethodDelete {
		id, err := uuid.Parse(r.URL.Query().Get("id"))
		if err != nil {
			http.Error(w, "invalid credential id", http.StatusBadRequest)
			return
		}
		result := db.Exec("DELETE FROM workspace_access WHERE org_id=? AND id=?", scope.OrgID, id)
		if result.Error != nil {
			http.Error(w, "revocation failed", http.StatusInternalServerError)
			return
		}
		if result.RowsAffected != 1 {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "POST or DELETE required", http.StatusMethodNotAllowed)
		return
	}
	var req Issue
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	dec.DisallowUnknownFields()
	if dec.Decode(&req) != nil || dec.Decode(new(json.RawMessage)) != io.EOF || !req.ExpiresAt.After(time.Now()) {
		http.Error(w, "invalid grant or expiry", http.StatusBadRequest)
		return
	}
	if !req.Policy.Worker && (req.Policy.Sticky || len(req.Policy.Ports) > 0) || slices.ContainsFunc(req.Policy.Ports, func(port int) bool { return port < 1 || port > 65535 }) {
		http.Error(w, "invalid worker permissions", http.StatusBadRequest)
		return
	}
	for _, cmd := range req.Policy.Commands {
		if _, ok := commands[cmd]; !ok {
			http.Error(w, "unsupported restricted command", http.StatusBadRequest)
			return
		}
	}
	id, secret, err := s.issue(db, scope.OrgID, req)
	if err != nil {
		http.Error(w, "workspace access refused or already granted", http.StatusConflict)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{"id": id.String(), "token": secret}); err != nil {
		return
	}
}

func (s *Service) issue(db *gorm.DB, org uuid.UUID, r Issue) (uuid.UUID, string, error) {
	id := uuid.New()
	if reqName := r.Workspace; reqName != "" && !proxygrant.NamePattern.MatchString(reqName) {
		return uuid.Nil, "", errDenied
	}
	rules, err := json.Marshal(r.Policy)
	if err != nil {
		return uuid.Nil, "", err
	}
	var secret string
	if r.KeyID == nil {
		var owner struct{ Subject, Repository string }
		row := db.Raw(`SELECT u.clerk_user_id AS subject,lower(CASE WHEN r.source='push' THEN o.slug || '/' || r.name ELSE r.name END) AS repository
 FROM users u JOIN orgs o ON o.issuer=u.issuer JOIN repos r ON r.org_id=o.id
 WHERE u.id=? AND u.issuer=? AND o.id=? AND r.id=? AND (r.source='push' OR (r.source='github' AND EXISTS(SELECT FROM github_installations i WHERE i.id=r.installation_id AND i.org_id=o.id AND i.suspended_at IS NULL)))`, r.UserID, s.Issuer, org, r.RepoID).Scan(&owner)
		if row.Error != nil {
			return uuid.Nil, "", row.Error
		}
		if row.RowsAffected != 1 {
			return uuid.Nil, "", errDenied
		}
		orgs, err := s.Members.Orgs(db.Statement.Context, owner.Subject)
		if err != nil {
			return uuid.Nil, "", err
		}
		if !slices.ContainsFunc(orgs, func(o api.MemberOrg) bool { return o.ID == org }) {
			return uuid.Nil, "", errDenied
		}
		g := grant{ID: id, RepoID: r.RepoID, UserID: r.UserID, OrgID: org, Repository: owner.Repository, Policy: r.Policy, ExpiresAt: r.ExpiresAt}
		reply, err := s.sign(db.Statement.Context, g, Exchange{Workspace: r.Workspace}, bearerType)
		if err != nil {
			return uuid.Nil, "", err
		}
		secret = reply.Token
	}
	result := db.Exec(`INSERT INTO workspace_access(id,org_id,repo_id,user_id,key_id,workspace,policy,expires_at)
 SELECT ?,m.org_id,r.id,m.user_id,?,?,?::jsonb,? FROM org_memberships m JOIN repos r ON r.org_id=m.org_id
 WHERE m.org_id=? AND r.id=? AND m.user_id=? AND (?::uuid IS NULL OR EXISTS(SELECT FROM user_ssh_keys k WHERE k.id=? AND k.user_id=m.user_id))`, id, r.KeyID, r.Workspace, string(rules), r.ExpiresAt, org, r.RepoID, r.UserID, r.KeyID, r.KeyID)
	if result.Error != nil {
		return uuid.Nil, "", result.Error
	}
	if result.RowsAffected != 1 {
		return uuid.Nil, "", errors.New("unknown credential owner or repository")
	}
	return id, secret, nil
}
