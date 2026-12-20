package fixtures

import (
	"slices"
	"sort"
	"strings"
	"sync"
)

// maskReplacement is what a masked value is written as.
const maskReplacement = "***"

// maskSet is the values `::add-mask::` registered in one fixture scope.
type maskSet struct {
	mu       sync.RWMutex
	values   []string
	replacer *strings.Replacer
}

// AddMask registers value (each of its lines) to be written as *** from now on,
// in every step of the scope, as a GitHub mask hides it for the rest of a job.
func (s *StepScope) AddMask(value string) {
	s.masks.add(value)
}

func (m *maskSet) add(value string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, line := range strings.Split(strings.ReplaceAll(value, "\r", ""), "\n") {
		if line != "" && !slices.Contains(m.values, line) {
			m.values = append(m.values, line)
		}
	}
	longestFirst := slices.Clone(m.values)
	sort.SliceStable(longestFirst, func(i, j int) bool { return len(longestFirst[i]) > len(longestFirst[j]) })
	pairs := make([]string, 0, 2*len(longestFirst))
	for _, v := range longestFirst {
		pairs = append(pairs, v, maskReplacement)
	}
	m.replacer = strings.NewReplacer(pairs...)
}

// Mask is text with every registered value replaced by ***; text itself for a
// nil scope or one with no masks.
func (s *StepScope) Mask(text string) string {
	if s == nil || text == "" {
		return text
	}
	s.masks.mu.RLock()
	defer s.masks.mu.RUnlock()
	if s.masks.replacer == nil {
		return text
	}
	return s.masks.replacer.Replace(text)
}

// hasMasks is whether any value is registered in the scope.
func (s *StepScope) hasMasks() bool {
	if s == nil {
		return false
	}
	s.masks.mu.RLock()
	defer s.masks.mu.RUnlock()
	return len(s.masks.values) > 0
}
