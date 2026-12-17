package workspaceauth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/flanksource/gavel/sandbox"
)

func (s *Service) Sticky(ctx context.Context, q sandbox.StickyRequest) error {
	snap, err := s.balance(ctx, q.Org)
	if err != nil {
		return err
	}
	q.Epoch, q.Version = snap.Epoch, snap.Version
	raw, err := json.Marshal(q)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.ProxyURL+"/internal/sticky", bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+s.ServiceToken)
	req.Header.Set("Content-Type", "application/json")
	res, err := s.Client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		return fmt.Errorf("proxy sticky %s: %s", q.Action, res.Status)
	}
	return nil
}
