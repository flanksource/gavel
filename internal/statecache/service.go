// Package statecache binds Clicky's SWR cache to Gavel's tenant and read policy.
package statecache

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"sync"
	"time"

	"github.com/flanksource/clicky/cache"
	"github.com/flanksource/clicky/cache/swr"
	clickyvalkey "github.com/flanksource/clicky/valkey"
	"github.com/flanksource/commons/logger"
	"github.com/flanksource/gavel/tenant"
	"github.com/google/uuid"
	"github.com/valkey-io/valkey-go"
)

type Domain string

const (
	Todo     Domain = "todo"
	Jira     Domain = "jira"
	PR       Domain = "pr"
	Git      Domain = "git"
	Session  Domain = "session"
	Terminal Domain = "terminal"
)

const readBudget = 100 * time.Millisecond

var namespacePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,47}$`)

type configuration struct {
	option    valkey.ClientOption
	namespace string
	secret    []byte
	local     uuid.UUID
}

type service struct {
	configuration
	shared cache.ConditionalStore
	mu     sync.Mutex
	caches map[Domain]*swr.Cache[json.RawMessage]
}

var process struct {
	sync.Mutex
	service *service
	retryAt time.Time
}

func Enabled() bool { return os.Getenv("GAVEL_STATE_CACHE_URL") != "" }

func readConfiguration() (configuration, error) {
	option, err := valkey.ParseURL(os.Getenv("GAVEL_STATE_CACHE_URL"))
	if err != nil {
		return configuration{}, fmt.Errorf("invalid GAVEL_STATE_CACHE_URL")
	}
	namespace := os.Getenv("GAVEL_STATE_CACHE_NAMESPACE")
	if !namespacePattern.MatchString(namespace) {
		return configuration{}, fmt.Errorf("GAVEL_STATE_CACHE_NAMESPACE must contain 1–48 lowercase letters, digits, hyphens or underscores")
	}
	secret, err := base64.StdEncoding.DecodeString(os.Getenv("GAVEL_STATE_CACHE_KEY_SECRET"))
	if err != nil || len(secret) != 32 {
		return configuration{}, fmt.Errorf("GAVEL_STATE_CACHE_KEY_SECRET must encode 32 bytes in base64")
	}
	var local uuid.UUID
	if value := os.Getenv("GAVEL_STATE_CACHE_LOCAL_ID"); value != "" {
		local, err = uuid.Parse(value)
		if err != nil || local == uuid.Nil {
			return configuration{}, fmt.Errorf("GAVEL_STATE_CACHE_LOCAL_ID must be an installation UUID")
		}
	}
	option.Dialer.Timeout = readBudget
	option.AlwaysPipelining = true
	option.DisableCache = true
	return configuration{option: option, namespace: namespace, secret: secret, local: local}, nil
}

func Validate() error {
	if !Enabled() {
		return nil
	}
	_, err := readConfiguration()
	return err
}

func current() (*service, error) {
	if !Enabled() {
		return nil, nil
	}
	process.Lock()
	defer process.Unlock()
	if process.service != nil || time.Now().Before(process.retryAt) {
		return process.service, nil
	}
	cfg, err := readConfiguration()
	if err != nil {
		return nil, err
	}
	client, err := valkey.NewClient(cfg.option)
	if err != nil {
		process.retryAt = time.Now().Add(5 * time.Second)
		logger.Warnf("state cache unavailable; reading from source")
		return nil, nil
	}
	store, ok := clickyvalkey.NewStore(client).(cache.ConditionalStore)
	if !ok {
		client.Close()
		return nil, fmt.Errorf("state cache requires Clicky conditional publication support")
	}
	process.service = &service{configuration: cfg, shared: store, caches: make(map[Domain]*swr.Cache[json.RawMessage])}
	return process.service, nil
}

func (s *service) scope(ctx context.Context, domain Domain, group string) (swr.Scope, error) {
	actor := tenant.FromContext(ctx)
	if actor.OrgID == uuid.Nil {
		return swr.Scope{}, fmt.Errorf("state cache requires an organization")
	}
	partition, viewer := "org-"+actor.OrgID.String(), "system"
	if actor.IsLocal() {
		if s.local == uuid.Nil {
			return swr.Scope{}, fmt.Errorf("local state cache requires GAVEL_STATE_CACHE_LOCAL_ID")
		}
		partition, viewer = "local-"+s.local.String(), "local"
	} else if actor.UserID != nil {
		viewer = actor.UserID.String()
	}
	// Jira rechecks visibility with the connection credentials bound into Group.
	if domain == Jira {
		viewer = "jira-connection"
	}
	return swr.Scope{
		Prefix: "gavel:state:v1:" + s.namespace + ":t:" + partition + ":" + string(domain),
		Group:  s.fingerprint(viewer, group),
	}, nil
}

func (s *service) fingerprint(parts ...string) string {
	data, _ := json.Marshal(parts)
	mac := hmac.New(sha256.New, s.secret)
	mac.Write(data)
	return hex.EncodeToString(mac.Sum(nil))
}

func Identity(value any) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		panic(fmt.Errorf("encode state cache identity: %w", err))
	}
	hash := sha256.Sum256(encoded)
	return hex.EncodeToString(hash[:])
}

func (s *service) family(domain Domain) (*swr.Cache[json.RawMessage], error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if family := s.caches[domain]; family != nil {
		return family, nil
	}
	policy, err := policyFor(domain)
	if err != nil {
		return nil, err
	}
	family, err := swr.New[json.RawMessage](swr.Config{Shared: s.shared, Policy: policy, LocalWeight: 16 << 20, ReadTimeout: readBudget})
	if err == nil {
		s.caches[domain] = family
	}
	return family, err
}

func policyFor(domain Domain) (swr.Policy, error) {
	p := swr.Policy{FreshFor: time.Minute, MaxFreshFor: 2 * time.Hour, StaleFor: 72 * time.Hour,
		MaxLocalAge: 2 * time.Hour, MaxSharedAge: 30 * 24 * time.Hour}
	p.Bands = []swr.Band{
		{QuietFor: time.Hour, Multiplier: 4, StaleFor: 7 * 24 * time.Hour},
		{QuietFor: 24 * time.Hour, Multiplier: 16, StaleFor: 14 * 24 * time.Hour},
		{QuietFor: 7 * 24 * time.Hour, Multiplier: 64, StaleFor: p.MaxSharedAge},
	}
	switch domain {
	case Todo, PR:
	case Jira:
		p.FreshFor, p.MaxFreshFor = 2*time.Minute, 6*time.Hour
	case Session:
		p.FreshFor, p.MaxFreshFor, p.Bands = 30*time.Second, 30*time.Second, nil
	case Git, Terminal:
		p.FreshFor, p.MaxFreshFor, p.MaxSharedAge = 72*time.Hour, 72*time.Hour, 72*time.Hour
		p.StaleFor, p.Bands = 0, nil
	default:
		return p, errors.New("unknown state cache domain")
	}
	return p, nil
}
