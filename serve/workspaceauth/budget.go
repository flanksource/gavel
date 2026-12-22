package workspaceauth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"

	"github.com/flanksource/gavel/budget"
	"github.com/google/uuid"
)

type Limit struct {
	Resource  string `json:"resource"`
	Kind      string `json:"kind"`
	Window    string `json:"window,omitempty"`
	Unit      string `json:"unit"`
	Amount    int64  `json:"amount,omitempty"`
	Remaining int64  `json:"remaining"`
}
type BudgetPolicy struct {
	RunSeconds int64   `json:"runSeconds,omitempty"`
	Version    int64   `json:"policyVersion"`
	Limits     []Limit `json:"limits"`
}
type Snapshot struct {
	AsOf     int64   `json:"asOf"`
	Epoch    string  `json:"ledgerEpoch"`
	Sequence int64   `json:"sequence"`
	Version  int64   `json:"policyVersion"`
	Buckets  []Limit `json:"buckets"`
}

// Sync gives gavel-proxy org's limits, without which it serves org no volume.
func (s *Service) Sync(ctx context.Context, org uuid.UUID) error {
	if _, err := s.balance(ctx, org); err != nil {
		return fmt.Errorf("give gavel-proxy the limits of organization %s: %w", org, err)
	}
	return nil
}

func (s *Service) balance(ctx context.Context, org uuid.UUID) (Snapshot, error) {
	var snap Snapshot
	bs, err := (budget.Store{DB: s.DB}).List(ctx, org)
	if err != nil {
		return snap, err
	}
	var runSeconds int64
	if s.Plans != nil {
		plans, err := s.Plans.Budgets(ctx, org, s.RunLifetime)
		if err != nil {
			return snap, err
		}
		for _, plan := range plans {
			b := plan.Budget
			if b.Resource == budget.Minutes {
				b.Window = "lifetime"
				if plan.Since != nil {
					b.Window = plan.Since.UTC().Format(time.RFC3339Nano)
				}
				used := math.Ceil(plan.Used * 60)
				if math.IsNaN(used) || used < 0 || used >= math.Exp2(63) {
					return snap, fmt.Errorf("invalid run usage")
				}
				runSeconds = int64(used)
			}
			bs = append(bs, b)
		}
	}
	limits := []Limit{}
	for _, b := range bs {
		if b.Model != "" || s.CachesOnly && b.Resource == budget.Storage {
			continue
		}
		l := Limit{Kind: string(b.Kind), Resource: string(b.Resource), Window: b.Window}
		factor := float64(1)
		switch b.Resource {
		case budget.StickySandboxes:
			l.Unit = "slots"
		case budget.Minutes:
			l.Unit = "seconds"
			factor = 60
		case budget.CPU:
			l.Unit = "core_seconds"
			factor = 3600
			if b.Kind == budget.Concurrent {
				l.Unit = "millicores"
				factor = 1000
			}
		case budget.Memory:
			l.Unit = "gib_seconds"
			factor = 3600
			if b.Kind == budget.Concurrent {
				l.Unit = "memory_bytes"
				factor = 1 << 30
			}
		case budget.Storage:
			l.Unit = "bytes"
			factor = 1 << 30
		case budget.USD:
			l.Unit = "micro_usd"
			factor = 1e6
		case budget.Tokens:
			continue
		default:
			return snap, fmt.Errorf("unknown budget resource %s", b.Resource)
		}
		scaled := math.Floor(b.Amount * factor)
		if math.IsNaN(scaled) || scaled < 0 || scaled >= math.Exp2(63) {
			return Snapshot{}, fmt.Errorf("invalid %s budget in %s", b.Resource, l.Unit)
		}
		l.Amount = int64(scaled)
		limits = append(limits, l)
	}
	raw, err := json.Marshal(limits)
	if err != nil {
		return snap, err
	}
	var version int64
	err = s.DB.WithContext(ctx).Raw(`INSERT INTO proxy_budget_versions(org_id,limits,revision) VALUES(?,?::jsonb,1)
 ON CONFLICT(org_id) DO UPDATE SET limits=excluded.limits,revision=proxy_budget_versions.revision+(proxy_budget_versions.limits<>excluded.limits)::int RETURNING revision`, org, string(raw)).Scan(&version).Error
	if err != nil {
		return snap, err
	}
	body, err := json.Marshal(BudgetPolicy{RunSeconds: runSeconds, Version: version, Limits: limits})
	if err != nil {
		return snap, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.ProxyURL+"/internal/budget/"+org.String(), bytes.NewReader(body))
	if err != nil {
		return snap, err
	}
	req.Header.Set("Authorization", "Bearer "+s.ServiceToken)
	req.Header.Set("Content-Type", "application/json")
	res, err := s.Client.Do(req)
	if err != nil {
		return snap, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return snap, fmt.Errorf("proxy balance: %s", res.Status)
	}
	err = json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&snap)
	if err != nil || snap.Epoch == "" || snap.Version != version || snap.Buckets == nil || len(snap.Buckets) != len(limits) {
		return Snapshot{}, fmt.Errorf("invalid proxy budget response")
	}
	var cursor struct {
		Epoch    string
		Sequence int64
	}
	if err := s.DB.WithContext(ctx).Table("proxy_usage_checkpoints").Where("org_id=?", org).Scan(&cursor).Error; err != nil {
		return Snapshot{}, err
	}
	if cursor.Epoch != "" && (cursor.Epoch != snap.Epoch || cursor.Sequence > snap.Sequence) {
		return Snapshot{}, fmt.Errorf("proxy ledger behind persisted history")
	}
	return snap, nil
}
