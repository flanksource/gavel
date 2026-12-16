package workspacessh

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/flanksource/gavel/api"
	"github.com/flanksource/gavel/sandbox"
	"github.com/gliderlabs/ssh"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	gossh "golang.org/x/crypto/ssh"
	"gorm.io/gorm"
)

type Service struct {
	DB        *gorm.DB
	Members   *api.Members
	Access    *api.AccessTokenVerifier
	Issuer    string
	Sources   *sandbox.Sources
	Templates *sandbox.OrgTemplates
	Admission *sandbox.Admission
	Timeout   time.Duration
}

type credential struct {
	Fingerprint string
	TokenID     uuid.UUID
}
type tokenKey struct{}

const workspaceTokenPrefix = "gws_"

func WorkspaceLogin(user string) bool {
	return user == "ws" || strings.HasPrefix(user, "ws-")
}

func (s *Service) Password(ctx ssh.Context, password string) bool {
	if !WorkspaceLogin(ctx.User()) || !strings.HasPrefix(password, workspaceTokenPrefix) {
		return false
	}
	rawID, secret, ok := strings.Cut(strings.TrimPrefix(password, workspaceTokenPrefix), ".")
	if !ok || len(secret) != base64.RawURLEncoding.EncodedLen(32) {
		return false
	}
	id, err := uuid.Parse(rawID)
	if err != nil || id.String() != rawID {
		return false
	}
	var digest string
	row := s.DB.WithContext(ctx).Raw("SELECT digest FROM workspace_access WHERE id=? AND key_id IS NULL AND expires_at>now()", id).Scan(&digest)
	if row.Error != nil || row.RowsAffected != 1 || bcrypt.CompareHashAndPassword([]byte(digest), []byte(secret)) != nil {
		return false
	}
	ctx.SetValue(tokenKey{}, id)
	return true
}

func identity(sess ssh.Session) credential {
	if key := sess.PublicKey(); key != nil {
		return credential{Fingerprint: gossh.FingerprintSHA256(key)}
	}
	id, _ := sess.Context().Value(tokenKey{}).(uuid.UUID)
	return credential{TokenID: id}
}

type grant struct {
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
		Select("a.id,a.org_id,a.repo_id,a.user_id,a.expires_at,a.policy::text AS rules,u.clerk_user_id AS subject,lower(CASE WHEN r.source='push' THEN o.slug || '/' || r.name ELSE r.name END) AS repository").
		Joins("JOIN users u ON u.id=a.user_id JOIN orgs o ON o.id=a.org_id AND o.issuer=u.issuer JOIN repos r ON r.id=a.repo_id AND r.org_id=o.id").
		Where("a.expires_at>now() AND u.issuer=? AND (r.source='push' OR (r.source='github' AND EXISTS (SELECT FROM github_installations i WHERE i.id=r.installation_id AND i.org_id=o.id AND i.suspended_at IS NULL)))", s.Issuer)
	if c.TokenID != uuid.Nil {
		query = query.Where("a.id=? AND a.key_id IS NULL AND a.digest IS NOT NULL", c.TokenID)
	} else {
		query = query.Joins("JOIN user_ssh_keys k ON k.id=a.key_id AND k.user_id=u.id").Where("k.fingerprint=? AND a.digest IS NULL", c.Fingerprint)
	}
	if r.Login != "" {
		query = query.Joins("JOIN ssh_workspaces w ON w.user_id=u.id AND w.repo_id=r.id AND w.org_id=o.id").Where("w.id::text=?", r.Login)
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
	for _, cmd := range req.Policy.Commands {
		if _, ok := commands[cmd]; !ok {
			http.Error(w, "unsupported restricted command", http.StatusBadRequest)
			return
		}
	}
	id, secret, err := issue(db, scope.OrgID, req)
	if err != nil {
		http.Error(w, "workspace access refused or already granted", http.StatusConflict)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]string{"id": id.String(), "token": secret}); err != nil {
		return
	}
}

func issue(db *gorm.DB, org uuid.UUID, r Issue) (uuid.UUID, string, error) {
	id := uuid.New()
	var secret string
	var hash *string
	if r.KeyID == nil {
		data := make([]byte, 32)
		if _, err := rand.Read(data); err != nil {
			return uuid.Nil, "", err
		}
		value := base64.RawURLEncoding.EncodeToString(data)
		encoded, err := bcrypt.GenerateFromPassword([]byte(value), bcrypt.DefaultCost)
		if err != nil {
			return uuid.Nil, "", err
		}
		secret = workspaceTokenPrefix + id.String() + "." + value
		h := string(encoded)
		hash = &h
	}
	rules, err := json.Marshal(r.Policy)
	if err != nil {
		return uuid.Nil, "", err
	}
	result := db.Exec(`INSERT INTO workspace_access(id,org_id,repo_id,user_id,key_id,digest,policy,expires_at)
 SELECT ?,m.org_id,r.id,m.user_id,?,?,?::jsonb,? FROM org_memberships m JOIN repos r ON r.org_id=m.org_id
 WHERE m.org_id=? AND r.id=? AND m.user_id=? AND (?::uuid IS NULL OR EXISTS(SELECT FROM user_ssh_keys k WHERE k.id=? AND k.user_id=m.user_id))`, id, r.KeyID, hash, string(rules), r.ExpiresAt, org, r.RepoID, r.UserID, r.KeyID, r.KeyID)
	if result.Error != nil {
		return uuid.Nil, "", result.Error
	}
	if result.RowsAffected != 1 {
		return uuid.Nil, "", errors.New("unknown credential owner or repository")
	}
	return id, secret, nil
}
