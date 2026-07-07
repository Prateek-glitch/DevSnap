package recovery

import (
	"time"

	"github.com/devsnap-io/devsnap/pkg/types"
)

type RecoveryPolicy string

const (
	PolicyAutomaticRollback RecoveryPolicy = "AutomaticRollback"
	PolicyManualRollback    RecoveryPolicy = "ManualRollback"
	PolicyResume            RecoveryPolicy = "Resume"
	PolicyPromptUser        RecoveryPolicy = "PromptUser"
	PolicyReadOnlyInspect   RecoveryPolicy = "ReadOnlyInspect"
)

type JournalEntry struct {
	ExecutionID   string            `json:"execution_id"`
	PlanID        string            `json:"plan_id"`
	Plugin        string            `json:"plugin"`
	Capability    types.Capability  `json:"capability"`
	StepID        string            `json:"step_id"`
	PreviousState map[string]any    `json:"previous_state,omitempty"`
	NewState      map[string]any    `json:"new_state,omitempty"`
	Timestamp     time.Time         `json:"timestamp"`
	StepStatus    string            `json:"step_status"` // e.g. Started, Succeeded, Failed
}

type RecoveryReport struct {
	JournalID             string
	ExecutionID           string
	CompletedSteps        []string
	RolledBackSteps       []string
	FailedRollbacks       []string
	RemainingPendingSteps []string
	RecoveryDuration      time.Duration
	FinalStatus           string
}

type Journal interface {
	Append(entry JournalEntry) error
	ReadExecution(executionID string) ([]JournalEntry, error)
	ListExecutions() ([]string, error)
}
