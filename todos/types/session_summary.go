package types

import "time"

// SessionSummary is the list projection of the active run's monitored thread.
type SessionSummary struct {
	Found      bool      `json:"found"`
	InProgress bool      `json:"inProgress"`
	State      string    `json:"state"`
	DurationMS int64     `json:"durationMs"`
	CostUSD    float64   `json:"costUsd"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// RunTotals is what every run of a TODO came to, unlike SessionSummary, which
// describes the active run alone.
type RunTotals struct {
	Runs       int     `json:"runs"`
	CostUSD    float64 `json:"costUsd"`
	DurationMS int64   `json:"durationMs"`
}
