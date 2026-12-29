// Agent links: which apps may run agent sessions as a user, and where. An app asks for its link with
// the user's access token; only the user, in the dashboard, approves it and picks the organization
// and repository its agents run in (see agent_link_approval.go).
package ui

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode"

	captaindb "github.com/flanksource/captain/pkg/database"
	"github.com/flanksource/captain/pkg/mcpauth"
	"github.com/flanksource/gavel/sandbox/agent"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	agentLinkPending  = "pending"
	agentLinkApproved = "approved"

	// agentAuthToken lets turns in to the MCP server with a token the app sends, agentAuthOAuth with
	// the user's own sign-in to it.
	agentAuthToken = "token"
	agentAuthOAuth = "oauth"

	agentLinkNameMax = 80
	agentLinkURLMax  = 2048
	// agentLinksPendingMax bounds the links one user has waiting for them.
	agentLinksPendingMax = 10
	// agentLinkStopTimeout bounds waiting for the environments of a link's stopped turns to go.
	agentLinkStopTimeout = 30 * time.Second
)

var (
	errNotLinked      = errors.New("the app is not linked")
	errLinkChanged    = errors.New("the link changed")
	errLinkNameFixed  = errors.New("an approved link keeps its name")
	errTooManyPending = errors.New("too many links wait for approval")
)

// agentLink lets the app of an OAuth client run agent turns as a user.
type agentLink struct {
	UserID   uuid.UUID
	ClientID string
	// Name is what the app calls itself.
	Name string
	// MCPURL is the app's MCP server, whose tools its turns get.
	MCPURL string `gorm:"column:mcp_url"`
	// MCPAuth is agentAuthToken or agentAuthOAuth.
	MCPAuth string `gorm:"column:mcp_auth"`
	Status  string
	// OrgID and Workspace (repo:<uuid>) are where its turns run, once approved.
	OrgID      *uuid.UUID
	Workspace  *string
	CreatedAt  time.Time
	ApprovedAt *time.Time
}

func (l agentLink) approved() bool { return l.Status == agentLinkApproved }

// same reports whether other is this approval of the same app, organization and workspace.
func (l agentLink) same(other agentLink) bool {
	return l.approved() && other.approved() && l.UserID == other.UserID && l.ClientID == other.ClientID && l.MCPURL == other.MCPURL && l.MCPAuth == other.MCPAuth &&
		*l.OrgID == *other.OrgID && *l.Workspace == *other.Workspace && l.ApprovedAt.Equal(*other.ApprovedAt)
}

// agentLinks stores links.
type agentLinks struct{ DB *gorm.DB }

func (s agentLinks) get(ctx context.Context, user uuid.UUID, client string) (agentLink, error) {
	return readAgentLink(s.DB.WithContext(ctx), user, client, "")
}

func readAgentLink(db *gorm.DB, user uuid.UUID, client, lock string) (agentLink, error) {
	var links []agentLink
	if err := db.Raw(`SELECT * FROM agent_links WHERE user_id = ? AND client_id = ? `+lock, user, client).Scan(&links).Error; err != nil {
		return agentLink{}, fmt.Errorf("read the app's link: %w", err)
	}
	if len(links) == 0 {
		return agentLink{}, errNotLinked
	}
	return links[0], nil
}

func (s agentLinks) list(ctx context.Context, user uuid.UUID) ([]agentLink, error) {
	links := []agentLink{}
	if err := s.DB.WithContext(ctx).Raw(`SELECT * FROM agent_links WHERE user_id = ? ORDER BY created_at DESC, client_id`, user).Scan(&links).Error; err != nil {
		return nil, fmt.Errorf("list the user's linked apps: %w", err)
	}
	return links, nil
}

// request records that client asks to run agents as user, with the tools asked names. A link approved
// for others waits for approval again, and grant is the sign-in it had.
func (s agentLinks) request(ctx context.Context, user uuid.UUID, client string, asked agentLinkRequest) (link agentLink, grant *mcpauth.Grant, err error) {
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// One request of a user at a time, so the count of waiting links holds.
		if err := tx.Exec(`SELECT 1 FROM users WHERE id = ? FOR UPDATE`, user).Error; err != nil {
			return err
		}
		known, err := readAgentLink(tx, user, client, "FOR UPDATE")
		if err != nil && !errors.Is(err, errNotLinked) {
			return err
		}
		if known.approved() && known.Name != asked.Name {
			return errLinkNameFixed
		}
		if known.approved() && known.MCPURL == asked.MCPURL && known.MCPAuth == asked.MCPAuth {
			link = known
			return nil
		}
		if known.Status != agentLinkPending {
			var pending int64
			if err := tx.Raw(`SELECT count(*) FROM agent_links WHERE user_id = ? AND status = 'pending'`, user).Scan(&pending).Error; err != nil {
				return err
			}
			if pending >= agentLinksPendingMax {
				return errTooManyPending
			}
		}
		if known.approved() {
			if grant, err = dropSignIn(ctx, tx, known); err != nil {
				return err
			}
		}
		return tx.Raw(`INSERT INTO agent_links (user_id, client_id, name, mcp_url, mcp_auth) VALUES (?, ?, ?, ?, ?)
			ON CONFLICT (user_id, client_id) DO UPDATE SET name = EXCLUDED.name, mcp_url = EXCLUDED.mcp_url, mcp_auth = EXCLUDED.mcp_auth,
				status = 'pending', org_id = NULL, workspace = NULL, approved_at = NULL
			RETURNING *`, user, client, asked.Name, asked.MCPURL, asked.MCPAuth).Scan(&link).Error
	})
	return link, grant, err
}

// agentLinkApproval is what a user approved: the app as they saw it, and where its agents run.
type agentLinkApproval struct {
	Name         string    `json:"name"`
	MCPURL       string    `json:"mcpUrl"`
	MCPAuth      string    `json:"mcpAuth"`
	Organization uuid.UUID `json:"organization"`
	Workspace    string    `json:"workspace"`
}

// approve approves client's link, or moves an approved one. A link the app
// changed since the user saw it is errLinkChanged.
func (s agentLinks) approve(ctx context.Context, user uuid.UUID, client string, approval agentLinkApproval) (link agentLink, err error) {
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		known, err := readAgentLink(tx, user, client, "FOR UPDATE")
		if err != nil {
			return err
		}
		if known.Name != approval.Name || known.MCPURL != approval.MCPURL || known.MCPAuth != approval.MCPAuth {
			return errLinkChanged
		}
		if known.approved() && *known.OrgID == approval.Organization && *known.Workspace == approval.Workspace {
			link = known
			return nil
		}
		return tx.Raw(`UPDATE agent_links SET status = 'approved', org_id = ?, workspace = ?, approved_at = clock_timestamp()
			WHERE user_id = ? AND client_id = ? RETURNING *`, approval.Organization, approval.Workspace, user, client).Scan(&link).Error
	})
	return link, err
}

// remove deletes client's link, if there is one, and returns the sign-in it had.
func (s agentLinks) remove(ctx context.Context, user uuid.UUID, client string) (grant *mcpauth.Grant, err error) {
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		known, err := readAgentLink(tx, user, client, "FOR UPDATE")
		if errors.Is(err, errNotLinked) {
			return nil
		}
		if err != nil {
			return err
		}
		if grant, err = dropSignIn(ctx, tx, known); err != nil {
			return err
		}
		return tx.Exec(`DELETE FROM agent_links WHERE user_id = ? AND client_id = ?`, user, client).Error
	})
	if err != nil {
		return nil, fmt.Errorf("remove the app's link: %w", err)
	}
	return grant, nil
}

// Reconcile unfinished runs on every retry, excluding the current approval even if
// the user approved a new link while the previous request was stopping turns.
func (s agentLinks) stopTurns(ctx context.Context, user uuid.UUID, client string) error {
	stopCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), agentLinkStopTimeout)
	defer cancel()
	var runs []uuid.UUID
	if err := s.DB.WithContext(stopCtx).Raw(`SELECT id FROM captain_prompt_runs run WHERE origin = ? AND finished_at IS NULL
		AND metadata->>'initiator' = ? AND metadata->>'clientId' = ?
		AND NOT EXISTS (SELECT 1 FROM agent_links WHERE user_id = ? AND client_id = ? AND status = 'approved'
			AND approved_at = (run.metadata->>'linkApprovedAt')::timestamptz)`,
		agentSessionOrigin, user.String(), client, user, client).Scan(&runs).Error; err != nil {
		return fmt.Errorf("find the app's running turns: %w", err)
	}
	db, err := captaindb.Use(s.DB)
	if err != nil {
		return err
	}
	stopped := make(chan error, len(runs))
	for _, run := range runs {
		go func() {
			_, err := agent.RequestStop(stopCtx, db, run)
			stopped <- err
		}()
	}
	var problems []error
	for range runs {
		problems = append(problems, <-stopped)
	}
	if err := errors.Join(problems...); err != nil {
		return fmt.Errorf("stop the app's running turns: %w", err)
	}
	return nil
}

// checkAgentLinkName requires a short name of visible characters, since it is shown to the user who
// decides on the app: none that hide, reorder or break the text around them.
func checkAgentLinkName(name string) error {
	if name == "" || len([]rune(name)) > agentLinkNameMax || strings.TrimSpace(name) != name {
		return fmt.Errorf("name must be 1 to %d characters, without spaces around them", agentLinkNameMax)
	}
	if strings.ContainsFunc(name, func(r rune) bool { return !unicode.IsPrint(r) || r == unicode.ReplacementChar }) {
		return errors.New("name must hold only visible characters")
	}
	return nil
}

// checkAgentMCPURL requires a public https URL, as far as its text tells: agentDialControl checks
// the addresses its host has when it is called. allowLoopback adds http and https on this machine.
func checkAgentMCPURL(raw string, allowLoopback bool) error {
	if len(raw) > agentLinkURLMax {
		return fmt.Errorf("mcpUrl must be at most %d characters", agentLinkURLMax)
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.Hostname() == "" || u.Opaque != "" || u.User != nil || strings.Contains(raw, "#") || strings.ContainsFunc(raw, func(r rune) bool { return r <= ' ' || r > '~' }) {
		return errors.New("mcpUrl must be a URL like https://app.example.com/mcp, without credentials or a fragment, and with any international host name in its xn-- form")
	}
	if allowLoopback && loopbackHost(u.Hostname()) && (u.Scheme == "http" || u.Scheme == "https") {
		return nil
	}
	if u.Scheme != "https" {
		return errors.New("mcpUrl must be https")
	}
	return checkPublicHost(u.Hostname())
}
