package slots

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	// HeldEnv lists inherited pools. "1" represents the shared project/global
	// lease. Reacquiring a parent's slot could deadlock a nested gavel command.
	HeldEnv = "GAVEL_SLOT_HELD"
	// CountEnv is how many slots the inherited shared lease holds in each of
	// its pools. It means nothing unless HeldEnv lists that lease.
	CountEnv = "GAVEL_SLOT_COUNT"

	sharedMarker = "1"
)

func inherits(marker string) bool {
	return slices.Contains(strings.Split(os.Getenv(HeldEnv), ","), marker)
}

// Inherited is how many slots the shared lease this process runs under holds:
// 0 when it runs under none, or under a gavel too old to say.
func Inherited() (int, error) {
	raw := os.Getenv(CountEnv)
	if raw == "" || !inherits(sharedMarker) {
		return 0, nil
	}
	count, err := strconv.Atoi(raw)
	if err != nil || count < 1 {
		return 0, fmt.Errorf("%s=%q: expected a positive number", CountEnv, raw)
	}
	return count, nil
}

// Env is the environment a subprocess started under this lease must carry.
func (l *Lease) Env() map[string]string {
	if l == nil || l.heldEnv == "" {
		return nil
	}
	env := map[string]string{HeldEnv: l.heldEnv}
	if l.shared > 0 {
		env[CountEnv] = strconv.Itoa(l.shared)
	}
	return env
}
