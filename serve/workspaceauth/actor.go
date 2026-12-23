// Registers a run's Substrate actor with gavel-proxy, whose CSI controller creates the actor's
// cache volume from the grant it is sent here.
package workspaceauth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/flanksource/gavel/internal/proxygrant"
)

// RegisterActor signs grant and gives it to gavel-proxy, which then serves the cache volume of the
// actor grant names. The actor can't start without it.
func (s *Service) RegisterActor(ctx context.Context, grant proxygrant.WorkspaceGrant) error {
	if grant.Actor == nil {
		return errors.New("register an actor with gavel-proxy: the grant names no actor")
	}
	fail := func(err error) error { return fmt.Errorf("register actor %s: %w", grant.Actor.UID, err) }
	signed, err := proxygrant.SignWorkspaceGrant(proxygrant.WorkspaceGrantOptions{Key: s.Key, Issuer: s.URL, Audience: s.Audience, Grant: grant})
	if err != nil {
		return fail(err)
	}
	body, err := json.Marshal(map[string]any{"grants": map[string]string{proxygrant.ProfileCache: signed}})
	if err != nil {
		return fail(err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.ProxyURL+"/internal/actors/"+grant.Actor.UID, bytes.NewReader(body))
	if err != nil {
		return fail(err)
	}
	req.Header.Set("Authorization", "Bearer "+s.ServiceToken)
	req.Header.Set("Content-Type", "application/json")
	res, err := s.Client.Do(req)
	if err != nil {
		return fail(err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		reason, _ := io.ReadAll(io.LimitReader(res.Body, 1<<10))
		return fail(fmt.Errorf("gavel-proxy answered %s: %s", res.Status, strings.TrimSpace(string(reason))))
	}
	return nil
}
