package provision

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/dustin/go-humanize"

	"github.com/flanksource/gavel/builder/client"
)

// using is what a job uses, for its line. What is not known is not said.
func (j BuilderJob) using() []string {
	var parts []string
	if j.Usage != nil && j.Usage.CPUPercent > 0 {
		parts = append(parts, percent(j.Usage.CPUPercent)+" CPU")
	}
	if j.Usage != nil && j.Usage.MemoryBytes > 0 {
		parts = append(parts, humanize.IBytes(j.Usage.MemoryBytes))
	}
	tokens := 0
	for _, used := range j.AI {
		tokens += used.InputTokens + used.OutputTokens + used.CacheReadTokens + used.CacheWriteTokens
	}
	if tokens > 0 {
		parts = append(parts, shortCount(tokens)+" tokens")
	}
	return parts
}

// usageDetails is all that is known of what a job uses, a line for each kind, and
// where its trace is.
func (j BuilderJob) usageDetails() []string {
	var lines []string
	add := func(name string, parts ...string) {
		if len(parts) > 0 {
			lines = append(lines, name+" "+strings.Join(parts, ", "))
		}
	}
	if used := j.Usage; used != nil {
		var cpu, memory []string
		if used.CPUPercent > 0 {
			cpu = append(cpu, percent(used.CPUPercent)+" now")
		}
		if used.CPUSeconds > 0 {
			cpu = append(cpu, time.Duration(used.CPUSeconds*float64(time.Second)).Round(100*time.Millisecond).String()+" in all")
		}
		if used.MemoryBytes > 0 {
			memory = append(memory, humanize.IBytes(used.MemoryBytes)+" now")
		}
		if used.MemoryPeakBytes > 0 {
			memory = append(memory, humanize.IBytes(used.MemoryPeakBytes)+" at most")
		}
		add("cpu", cpu...)
		add("memory", memory...)
	}
	for _, used := range j.AI {
		add(used.Model, modelDetails(used)...)
	}
	if j.TraceURL != "" {
		add("trace", j.TraceURL.String())
	}
	return lines
}

func modelDetails(used client.AIUsage) []string {
	var parts []string
	for _, count := range []struct {
		tokens int
		name   string
	}{{used.InputTokens, "input"}, {used.OutputTokens, "output"}, {used.CacheReadTokens, "cache read"}, {used.CacheWriteTokens, "cache write"}} {
		if count.tokens > 0 {
			parts = append(parts, humanize.Comma(int64(count.tokens))+" "+count.name+" tokens")
		}
	}
	if used.CostUSD > 0 {
		parts = append(parts, fmt.Sprintf("$%.4f", used.CostUSD))
	}
	return parts
}

func percent(value float64) string { return fmt.Sprintf("%.0f%%", value) }

// shortCount is 950, 1.2k, 120k or 1.3M.
func shortCount(n int) string {
	switch {
	case n < 1000:
		return strconv.Itoa(n)
	case n < 10_000:
		return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(n)/1000), ".0") + "k"
	case n < 999_500:
		return fmt.Sprintf("%.0fk", float64(n)/1000)
	}
	return strings.TrimSuffix(fmt.Sprintf("%.1f", float64(n)/1e6), ".0") + "M"
}
