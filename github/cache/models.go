package cache

import (
	"time"

	"github.com/google/uuid"
)

// WorkflowRunCache stores completed GitHub Actions workflow runs. Non-completed
// rows carry only the observation time to fence older concurrent writes.
type WorkflowRunCache struct {
	OrgID      uuid.UUID  `gorm:"primaryKey;type:uuid"`
	UserID     *uuid.UUID `gorm:"type:uuid"`
	ReadScope  string     `gorm:"primaryKey"`
	Repo       string     `gorm:"primaryKey;index;size:255"`
	RunID      int64      `gorm:"primaryKey;autoIncrement:false"`
	Status     string     `gorm:"size:32"`
	Conclusion string     `gorm:"size:32"`
	// Payload is the JSON-encoded *github.WorkflowRun including its jobs and
	// steps. Stored as JSON so the github package can stay free of
	// cache-specific types.
	Payload []byte
	// FetchedAt is when the upstream request started.
	FetchedAt time.Time
}

// WorkflowDefCache stores the YAML definition of a workflow at a specific
// commit SHA. The definition at a given SHA is immutable forever.
type WorkflowDefCache struct {
	OrgID      uuid.UUID  `gorm:"primaryKey;type:uuid"`
	UserID     *uuid.UUID `gorm:"type:uuid"`
	ReadScope  string     `gorm:"primaryKey"`
	Repo       string     `gorm:"primaryKey;size:255"`
	WorkflowID int64      `gorm:"primaryKey;autoIncrement:false"`
	SHA        string     `gorm:"primaryKey;size:64"`
	Path       string     `gorm:"size:512"`
	YAML       string
	FetchedAt  time.Time
}
