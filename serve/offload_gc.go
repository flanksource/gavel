package serve

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	commonsgit "github.com/flanksource/commons-db/git"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/remote"
	"github.com/gofrs/flock"
)

const (
	offloadGCInterval   = 24 * time.Hour
	offloadRefLifetime  = 48 * time.Hour
	offloadBaseLifetime = 14 * 24 * time.Hour
	offloadGCStateFile  = "gavel-offload-gc.json"
)

type offloadGCState struct {
	Swept     time.Time                      `json:"swept"`
	Ephemeral map[string]offloadRefFirstSeen `json:"ephemeral"`
	Pressure  bool                           `json:"pressure,omitempty"`
}

type offloadRefFirstSeen struct {
	SHA string    `json:"sha"`
	At  time.Time `json:"at"`
}

type offloadRef struct {
	name string
	sha  string
	age  time.Time
}

type offloadRefPlan struct {
	managed    bool
	expired    []offloadRef
	candidates []offloadRef
	kept       []offloadRef
}

// A shared lease covers receive-pack and every checkout that uses its refs.
// Maintenance can only expire refs while no operation is using the target.
func leaseOffloadRepo(ctx context.Context, repo string, maintain bool, maxBytes int64) (*flock.Flock, error) {
	lock := flock.New(filepath.Join(repo, "gavel-offload.lock"))
	if maintain {
		exclusive, err := lock.TryLock()
		if err != nil {
			return nil, fmt.Errorf("lock offload repository for maintenance: %w", err)
		}
		if exclusive {
			if err := collectOffloadRefs(ctx, repo, time.Now(), maxBytes); err != nil {
				logger.Warnf("offload repository maintenance in %s: %v", repo, err)
			}
			if err := lock.Unlock(); err != nil {
				return nil, fmt.Errorf("unlock offload repository after maintenance: %w", err)
			}
		}
	}
	acquired, err := lock.TryRLockContext(ctx, 50*time.Millisecond)
	if err != nil {
		return nil, fmt.Errorf("lock offload repository: %w", err)
	}
	if !acquired {
		return nil, errors.New("could not acquire offload repository lease")
	}
	return lock, nil
}

func releaseOffloadRepo(lock *flock.Flock) {
	if err := lock.Unlock(); err != nil {
		logger.Warnf("release offload repository: %v", err)
	}
}

func collectOffloadRefs(ctx context.Context, repo string, now time.Time, maxBytes int64) error {
	root, err := os.OpenRoot(repo)
	if err != nil {
		return err
	}
	defer root.Close()
	bare := &commonsgit.Bare{Dir: repo}
	var previous offloadGCState
	data, err := root.ReadFile(offloadGCStateFile)
	switch {
	case err == nil:
		if err := json.Unmarshal(data, &previous); err != nil {
			return fmt.Errorf("read offload maintenance state: %w", err)
		}
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	var used int64
	if maxBytes > 0 {
		if used, err = bare.ObjectBytes(ctx); err != nil {
			return err
		}
	}
	policy := offloadPolicy(used, maxBytes)
	if now.Sub(previous.Swept) < policy.interval && (!policy.underPressure || previous.Pressure) {
		return nil
	}

	list := commonsgit.BareRefsOptions{OldestFirst: policy.underPressure}
	if !policy.underPressure {
		list.Prefixes = []string{remote.OffloadRefPrefix, remote.HTTPSRunRefPrefix, remote.BaseRefPrefix}
	}
	refs, err := bare.Refs(ctx, list)
	if err != nil {
		return err
	}
	state := offloadGCState{Swept: now, Ephemeral: make(map[string]offloadRefFirstSeen), Pressure: policy.underPressure}
	plan := planOffloadRefs(refs, previous, &state, policy)
	if !plan.managed && previous.Swept.IsZero() {
		return nil
	}
	var gc commonsgit.GCOptions
	if policy.underPressure {
		victims, err := offloadPressureRefs(ctx, bare, plan, policy.targetBytes)
		if err != nil {
			return err
		}
		plan.expired = append(plan.expired, victims...)
		gc.PruneBefore = now.Add(-offloadMinimumAge)
	}
	if err := expireOffloadRefs(ctx, root, plan.expired, &state); err != nil {
		return err
	}
	if err := bare.GC(ctx, gc); err != nil {
		return err
	}
	if policy.underPressure {
		remaining, err := bare.ObjectBytes(ctx)
		if err != nil {
			return err
		}
		if remaining > policy.targetBytes {
			logger.Warnf("offload cache in %s: Git GC left %d bytes (started at %d, target %d)", repo, remaining, used, policy.targetBytes)
		}
	}
	return writeOffloadGCState(root, state)
}

func planOffloadRefs(refs []commonsgit.BareRef, previous offloadGCState, state *offloadGCState, policy offloadGCPolicy) offloadRefPlan {
	latestBaseDay := make(map[string]time.Time)
	latestBase := make(map[string]string)
	for _, ref := range refs {
		if scope, day, ok := offloadBaseDate(ref.Name); ok && !day.Before(latestBaseDay[scope]) {
			latestBaseDay[scope] = day
			latestBase[scope] = ref.Name
		}
	}
	var plan offloadRefPlan
	baseCutoff := state.Swept.UTC().Truncate(24 * time.Hour).Add(-policy.baseLifetime)
	for _, tip := range refs {
		name, sha := tip.Name, tip.SHA
		ref := offloadRef{name: name, sha: sha}
		if scope, day, ok := offloadBaseDate(name); ok {
			plan.managed = true
			ref.age = day
			protected := name == latestBase[scope] || (!policy.underPressure && day.Equal(latestBaseDay[scope]))
			plan.add(ref, policy, protected, day.Before(baseCutoff))
		} else if ephemeralOffloadRef(name) {
			plan.managed = true
			seen := previous.Ephemeral[name]
			if seen.SHA != sha || seen.At.IsZero() {
				seen = offloadRefFirstSeen{SHA: sha, At: state.Swept}
			}
			state.Ephemeral[name] = seen
			ref.age = seen.At
			age := state.Swept.Sub(seen.At)
			plan.add(ref, policy, age < offloadMinimumAge, age >= policy.jobLifetime)
		} else {
			plan.kept = append(plan.kept, ref)
		}
	}
	slices.SortStableFunc(plan.candidates, func(a, b offloadRef) int { return a.age.Compare(b.age) })
	return plan
}

func (p *offloadRefPlan) add(ref offloadRef, policy offloadGCPolicy, protected, expired bool) {
	switch {
	case !protected && expired:
		p.expired = append(p.expired, ref)
	case !protected && policy.underPressure:
		p.candidates = append(p.candidates, ref)
	default:
		p.kept = append(p.kept, ref)
	}
}

func expireOffloadRefs(ctx context.Context, root *os.Root, expired []offloadRef, state *offloadGCState) error {
	if len(expired) == 0 {
		return nil
	}
	deletes := make([]commonsgit.BareRef, len(expired))
	for i, ref := range expired {
		deletes[i] = commonsgit.BareRef{Name: ref.name, SHA: ref.sha}
	}
	if err := (&commonsgit.Bare{Dir: root.Name()}).DeleteRefs(ctx, deletes); err != nil {
		return fmt.Errorf("expire offload refs: %w", err)
	}
	for _, ref := range expired {
		delete(state.Ephemeral, ref.name)
		if strings.HasPrefix(ref.name, remote.OffloadRefPrefix) {
			if err := root.Remove(offloadEnvPath(".", ref.name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return fmt.Errorf("remove expired %s environment: %w", ref.name, err)
			}
		}
	}
	return nil
}

func offloadBaseDate(ref string) (string, time.Time, bool) {
	rest, ok := strings.CutPrefix(ref, remote.BaseRefPrefix)
	if !ok {
		return "", time.Time{}, false
	}
	parts := strings.Split(rest, "/")
	if len(parts) != 3 || (parts[0] != "checkout" && parts[0] != "main") {
		return "", time.Time{}, false
	}
	day, err := time.Parse(time.DateOnly, parts[1])
	return parts[0], day, err == nil
}

func ephemeralOffloadRef(ref string) bool {
	if id, ok := strings.CutPrefix(ref, remote.OffloadRefPrefix); ok {
		return offloadIDPattern.MatchString(id)
	}
	id, ok := strings.CutPrefix(ref, remote.HTTPSRunRefPrefix)
	return ok && httpRunID.MatchString(id)
}

func writeOffloadGCState(root *os.Root, state offloadGCState) error {
	name := ".gavel-offload-gc-" + rand.Text()
	file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	defer func() {
		if err := root.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			logger.Warnf("remove temporary offload maintenance state: %v", err)
		}
	}()
	writeErr := json.NewEncoder(file).Encode(state)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	return root.Rename(name, offloadGCStateFile)
}
