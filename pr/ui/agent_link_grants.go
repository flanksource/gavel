package ui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/flanksource/captain/pkg/mcpauth"
	dbcontext "github.com/flanksource/commons-db/context"
	"github.com/flanksource/commons-db/secret"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// The states of a link's sign-in to its MCP server.
const (
	agentSignInRequired  = "required"
	agentSignInDone      = "signed_in"
	agentSignInNotNeeded = "not_needed"
)

// agentSignInTime is how long a user has to sign in to an MCP server.
const agentSignInTime = 10 * time.Minute

var errSignInUnknown = errors.New("no such sign-in is under way")

// agentLinkOwner is whose secret a ciphertext is and for which app and server, encrypted with it, so
// one copied into another link's row opens nothing there.
type agentLinkOwner struct {
	User   uuid.UUID `json:"user"`
	Client string    `json:"client"`
	MCPURL string    `json:"mcpUrl"`
}

func (l agentLink) owner() agentLinkOwner {
	return agentLinkOwner{User: l.UserID, Client: l.ClientID, MCPURL: l.MCPURL}
}

type sealedForLink struct {
	Owner agentLinkOwner  `json:"owner"`
	Value json.RawMessage `json:"value"`
}

// sealForLink encrypts value as personal model keys are, for owner alone.
func sealForLink(ctx context.Context, owner agentLinkOwner, value any) ([]byte, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	if encoded, err = json.Marshal(sealedForLink{Owner: owner, Value: encoded}); err != nil {
		return nil, err
	}
	ciphertext, err := secret.Encrypt(dbcontext.NewContext(ctx), secret.Sensitive(encoded))
	if err != nil {
		return nil, fmt.Errorf("encrypt the sign-in to the MCP server: %w", err)
	}
	return []byte(ciphertext), nil
}

func openForLink(ctx context.Context, owner agentLinkOwner, ciphertext []byte, into any) error {
	decrypted, err := secret.Decrypt(dbcontext.NewContext(ctx), secret.Ciphertext(ciphertext))
	if err != nil {
		return fmt.Errorf("decrypt the sign-in to the MCP server; if GAVEL_SECRET_KEY changed, the user must sign in again: %w", err)
	}
	defer decrypted.Clear()
	var sealed sealedForLink
	if err := json.Unmarshal([]byte(decrypted.PlainText()), &sealed); err != nil {
		return errors.New("the stored sign-in to the MCP server is unreadable")
	}
	if sealed.Owner != owner {
		return errors.New("the stored sign-in to the MCP server was encrypted for another link")
	}
	if err := json.Unmarshal(sealed.Value, into); err != nil {
		return errors.New("the stored sign-in to the MCP server is unreadable")
	}
	return nil
}

// signInState is how link stands with its MCP server.
func (s agentLinks) signInState(ctx context.Context, link agentLink) (string, error) {
	var states []string
	if err := s.DB.WithContext(ctx).Raw(`SELECT status FROM agent_link_sign_ins WHERE user_id = ? AND client_id = ?`, link.UserID, link.ClientID).Scan(&states).Error; err != nil {
		return "", fmt.Errorf("read the sign-in to the MCP server: %w", err)
	}
	if len(states) == 0 {
		return agentSignInRequired, nil
	}
	return states[0], nil
}

// noSignIn records that link's MCP server asks for none, or, with needed, that it does after all.
func (s agentLinks) noSignIn(ctx context.Context, link agentLink, needed bool) error {
	if needed {
		return s.DB.WithContext(ctx).Exec(`UPDATE agent_link_sign_ins SET status = ?, updated_at = now()
			WHERE user_id = ? AND client_id = ? AND status = ? AND (flow_state_hash IS NULL OR flow_expires_at <= clock_timestamp())
			AND EXISTS (SELECT 1 FROM agent_links WHERE user_id = ? AND client_id = ? AND approved_at = ?)`,
			agentSignInRequired, link.UserID, link.ClientID, agentSignInNotNeeded, link.UserID, link.ClientID, link.ApprovedAt).Error
	}
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now, err := readAgentLink(tx, link.UserID, link.ClientID, "FOR UPDATE")
		if err != nil {
			return err
		}
		if !now.same(link) {
			return errLinkChanged
		}
		return tx.Exec(`INSERT INTO agent_link_sign_ins (user_id, client_id, status) VALUES (?, ?, ?)
			ON CONFLICT (user_id, client_id) DO UPDATE SET status = EXCLUDED.status, grant_ciphertext = NULL, flow_ciphertext = NULL,
				flow_state_hash = NULL, flow_expires_at = NULL, updated_at = now()`, link.UserID, link.ClientID, agentSignInNotNeeded).Error
	})
}

func hashState(state string) string {
	sum := sha256.Sum256([]byte(state))
	return hex.EncodeToString(sum[:])
}

// beginSignIn keeps flow for link, in place of one under way. An earlier grant stays in use.
func (s agentLinks) beginSignIn(ctx context.Context, link agentLink, flow mcpauth.Flow) error {
	sealed, err := sealForLink(ctx, link.owner(), flow)
	if err != nil {
		return err
	}
	return s.DB.WithContext(ctx).Exec(`INSERT INTO agent_link_sign_ins (user_id, client_id, flow_ciphertext, flow_state_hash, flow_expires_at)
		VALUES (?, ?, ?, ?, clock_timestamp() + make_interval(secs => ?))
		ON CONFLICT (user_id, client_id) DO UPDATE SET flow_ciphertext = EXCLUDED.flow_ciphertext, flow_state_hash = EXCLUDED.flow_state_hash,
			flow_expires_at = EXCLUDED.flow_expires_at, updated_at = now()`,
		link.UserID, link.ClientID, sealed, hashState(flow.State), agentSignInTime.Seconds()).Error
}

// takeSignIn returns the sign-in of user that state belongs to, and forgets it: an answer is taken
// once. Its link must still be the approved one it was begun for.
func (s agentLinks) takeSignIn(ctx context.Context, user uuid.UUID, state string) (link agentLink, flow mcpauth.Flow, err error) {
	var taken []struct {
		ClientID string
		Flow     []byte
	}
	// Reading the row locked makes one of two answers with the same state the first.
	if err := s.DB.WithContext(ctx).Raw(`WITH known AS (
			SELECT user_id, client_id, flow_ciphertext, flow_expires_at FROM agent_link_sign_ins WHERE user_id = ? AND flow_state_hash = ? FOR UPDATE)
		UPDATE agent_link_sign_ins kept SET flow_ciphertext = NULL, flow_state_hash = NULL, flow_expires_at = NULL, updated_at = now()
		FROM known WHERE kept.user_id = known.user_id AND kept.client_id = known.client_id AND kept.flow_state_hash IS NOT NULL
		RETURNING kept.client_id, CASE WHEN known.flow_expires_at > clock_timestamp() THEN known.flow_ciphertext END AS flow`, user, hashState(state)).Scan(&taken).Error; err != nil {
		return link, flow, fmt.Errorf("read the sign-in under way: %w", err)
	}
	if len(taken) == 0 || taken[0].Flow == nil {
		return link, flow, errSignInUnknown
	}
	if link, err = s.get(ctx, user, taken[0].ClientID); err != nil {
		return link, flow, err
	}
	if !link.approved() || link.MCPAuth != agentAuthOAuth {
		return link, flow, errLinkChanged
	}
	// A flow for another MCP URL than the link's is sealed for another owner, and doesn't open.
	err = openForLink(ctx, link.owner(), taken[0].Flow, &flow)
	return link, flow, err
}

// finishSignIn keeps grant for link, unless the link changed while the user signed in.
func (s agentLinks) finishSignIn(ctx context.Context, link agentLink, grant mcpauth.Grant) error {
	sealed, err := sealForLink(ctx, link.owner(), grant)
	if err != nil {
		return err
	}
	return s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now, err := readAgentLink(tx, link.UserID, link.ClientID, "FOR UPDATE")
		if err != nil {
			return err
		}
		if now.MCPAuth != agentAuthOAuth || !now.same(link) {
			return errLinkChanged
		}
		result := tx.Exec(`UPDATE agent_link_sign_ins SET status = ?, grant_ciphertext = ?, updated_at = now() WHERE user_id = ? AND client_id = ?`,
			agentSignInDone, sealed, link.UserID, link.ClientID)
		if result.Error == nil && result.RowsAffected == 0 {
			return errLinkChanged
		}
		return result.Error
	})
}

// dropSignIn forgets the sign-in of link in tx, and returns its grant for revoking.
func dropSignIn(ctx context.Context, tx *gorm.DB, link agentLink) (*mcpauth.Grant, error) {
	var rows []struct{ GrantCiphertext []byte }
	if err := tx.Raw(`DELETE FROM agent_link_sign_ins WHERE user_id = ? AND client_id = ? RETURNING grant_ciphertext`, link.UserID, link.ClientID).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("remove the sign-in to the MCP server: %w", err)
	}
	if len(rows) == 0 || rows[0].GrantCiphertext == nil {
		return nil, nil
	}
	grant := &mcpauth.Grant{}
	if err := openForLink(ctx, link.owner(), rows[0].GrantCiphertext, grant); err != nil {
		// It can't be revoked, which must not keep the user from unlinking the app.
		warnAgentLink("revoke its sign-in", link.ClientID, err)
		return nil, nil
	}
	return grant, nil
}

// agentGrantStore is mcpauth's store of one link's grant.
type agentGrantStore struct {
	db   *gorm.DB
	link agentLink
	// seen is told of each grant read or renewed, so its tokens can be kept out of logs.
	seen func(mcpauth.Grant)
}

func (s agentGrantStore) Load(ctx context.Context) (mcpauth.Grant, error) {
	return s.read(ctx, s.db.WithContext(ctx), "")
}

func (s agentGrantStore) read(ctx context.Context, db *gorm.DB, lock string) (mcpauth.Grant, error) {
	var grant mcpauth.Grant
	var rows []struct{ GrantCiphertext []byte }
	if err := db.Raw(`SELECT grant_ciphertext FROM agent_link_sign_ins WHERE user_id = ? AND client_id = ? `+lock, s.link.UserID, s.link.ClientID).Scan(&rows).Error; err != nil {
		return grant, fmt.Errorf("read the sign-in to the MCP server: %w", err)
	}
	if len(rows) == 0 || rows[0].GrantCiphertext == nil {
		return grant, nil
	}
	if err := openForLink(ctx, s.link.owner(), rows[0].GrantCiphertext, &grant); err != nil {
		return grant, err
	}
	s.seen(grant)
	return grant, nil
}

// Renew holds the row's lock while renew runs, so no two replicas spend one refresh token.
func (s agentGrantStore) Renew(ctx context.Context, renew func(context.Context, mcpauth.Grant) (mcpauth.Grant, error)) (mcpauth.Grant, error) {
	var renewed mcpauth.Grant
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		current, err := s.read(ctx, tx, "FOR UPDATE")
		if err != nil {
			return err
		}
		if renewed, err = renew(ctx, current); err != nil {
			return err
		}
		s.seen(renewed)
		sealed, err := sealForLink(ctx, s.link.owner(), renewed)
		if err != nil {
			return err
		}
		state := agentSignInDone
		if renewed.Ended() {
			state = agentSignInRequired
		}
		return tx.Exec(`UPDATE agent_link_sign_ins SET grant_ciphertext = ?, status = ?, updated_at = now() WHERE user_id = ? AND client_id = ?`,
			sealed, state, s.link.UserID, s.link.ClientID).Error
	})
	if err != nil {
		return mcpauth.Grant{}, err
	}
	return renewed, nil
}
