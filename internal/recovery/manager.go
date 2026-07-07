package recovery

import (
	"context"
	"fmt"
	"time"

	"github.com/devsnap-io/devsnap/internal/executor"
)

type Manager struct {
	journal Journal
}

func NewManager(journal Journal) *Manager {
	return &Manager{
		journal: journal,
	}
}

func (m *Manager) GetIncompleteExecutions() ([]string, error) {
	execs, err := m.journal.ListExecutions()
	if err != nil {
		return nil, err
	}

	var incomplete []string
	for _, id := range execs {
		entries, err := m.journal.ReadExecution(id)
		if err != nil || len(entries) == 0 {
			continue
		}
		
		// Check if the last entry indicates completion (e.g., StepStatus "ExecutionCompleted")
		completed := false
		for _, e := range entries {
			if e.StepStatus == "ExecutionCompleted" {
				completed = true
				break
			}
		}
		if !completed {
			incomplete = append(incomplete, id)
		}
	}
	return incomplete, nil
}

func (m *Manager) Inspect(executionID string) (*RecoveryReport, error) {
	entries, err := m.journal.ReadExecution(executionID)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("execution %s not found", executionID)
	}

	report := &RecoveryReport{
		JournalID:   executionID, // one journal per execution
		ExecutionID: executionID,
		FinalStatus: "Incomplete",
	}

	stepMap := make(map[string]string)
	for _, e := range entries {
		stepMap[e.StepID] = e.StepStatus
	}

	for id, status := range stepMap {
		if status == "Succeeded" {
			report.CompletedSteps = append(report.CompletedSteps, id)
		} else if status == "Pending" || status == "Started" || status == "Failed" {
			report.RemainingPendingSteps = append(report.RemainingPendingSteps, id)
		}
	}

	return report, nil
}

// In-process Rollback executes in-memory hooks
func (m *Manager) Rollback(ctx context.Context, execID string, hooks []executor.ActionHook) *RecoveryReport {
	start := time.Now()
	report := &RecoveryReport{
		ExecutionID: execID,
		FinalStatus: "RolledBack",
	}

	// Reverse order
	for i := len(hooks) - 1; i >= 0; i-- {
		hook := hooks[i]
		if err := hook.Action(ctx); err != nil {
			report.FailedRollbacks = append(report.FailedRollbacks, hook.Description)
			report.FinalStatus = "RollbackFailed"
		} else {
			report.RolledBackSteps = append(report.RolledBackSteps, hook.Description)
		}
	}
	
	report.RecoveryDuration = time.Since(start)
	
	m.journal.Append(JournalEntry{
		ExecutionID: execID,
		StepID:      "rollback",
		StepStatus:  report.FinalStatus,
		Timestamp:   time.Now(),
	})
	
	return report
}
