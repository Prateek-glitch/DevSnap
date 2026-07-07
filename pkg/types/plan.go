package types

import "time"

// RestorePlan represents an execution plan for restoring a snapshot.
type RestorePlan struct {
	PlanID           string
	SnapshotID       string
	GeneratedTime    time.Time
	Platform         PlatformInfo
	Steps            []PlanStep
	Dependencies     []string
	Warnings         []string
	Conflicts        []Conflict
	EstimatedDuration time.Duration
	ApprovalRequired bool
}

// PlanStep represents a single step in the execution plan.
type PlanStep struct {
	ID       string
	Plugin   string
	Action   string // e.g. "Install", "Downgrade", "Restore"
	Description string
}

// ComparisonResult holds the differences between the snapshot and current machine.
type ComparisonResult struct {
	Matches     []string
	Missing     []string
	Mismatches  []string
	Unsupported []string
}

// Conflict represents a structural blocker or unsafe state.
type Conflict struct {
	Type        string
	Description string
	Fatal       bool
}

// RestoreReport contains operational metadata about the planning phase.
type RestoreReport struct {
	PlanGenerated    bool
	Warnings         int
	Conflicts        int
	SkippedSteps     int
	EstimatedTime    time.Duration
	ApprovalRequired bool
}
