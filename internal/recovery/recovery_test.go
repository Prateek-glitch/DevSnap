package recovery

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/devsnap-io/devsnap/internal/executor"
	"github.com/stretchr/testify/assert"
)

func TestJournalAndManager(t *testing.T) {
	dir := t.TempDir()
	journal, err := NewFileJournal(dir)
	assert.NoError(t, err)

	execID := "exec-test-1"

	// 1. Write an incomplete execution
	err = journal.Append(JournalEntry{
		ExecutionID: execID,
		StepID:      "step-1",
		StepStatus:  "Succeeded",
		Timestamp:   time.Now(),
	})
	assert.NoError(t, err)

	err = journal.Append(JournalEntry{
		ExecutionID: execID,
		StepID:      "step-2",
		StepStatus:  "Failed",
		Timestamp:   time.Now(),
	})
	assert.NoError(t, err)

	manager := NewManager(journal)

	// 2. Test GetIncompleteExecutions
	incomplete, err := manager.GetIncompleteExecutions()
	assert.NoError(t, err)
	assert.Contains(t, incomplete, execID)

	// 3. Test Inspect
	report, err := manager.Inspect(execID)
	assert.NoError(t, err)
	assert.Equal(t, "exec-test-1", report.ExecutionID)
	assert.Contains(t, report.CompletedSteps, "step-1")
	assert.Contains(t, report.RemainingPendingSteps, "step-2")

	// 4. Test Rollback ordering
	var rollbackOrder []string
	hooks := []executor.ActionHook{
		{
			Description: "hook-1",
			Action: func(ctx context.Context) error {
				rollbackOrder = append(rollbackOrder, "hook-1")
				return nil
			},
		},
		{
			Description: "hook-2",
			Action: func(ctx context.Context) error {
				rollbackOrder = append(rollbackOrder, "hook-2")
				return nil
			},
		},
	}

	rbReport := manager.Rollback(context.Background(), execID, hooks)
	assert.Equal(t, "RolledBack", rbReport.FinalStatus)
	assert.Equal(t, []string{"hook-2", "hook-1"}, rollbackOrder) // Reverse order

	// 5. Test journal updated with rollback status
	entries, _ := journal.ReadExecution(execID)
	assert.Equal(t, "rollback", entries[len(entries)-1].StepID)
	assert.Equal(t, "RolledBack", entries[len(entries)-1].StepStatus)
}

func TestCorruptedJournal(t *testing.T) {
	dir := t.TempDir()
	journal, _ := NewFileJournal(dir)
	
	f, _ := os.Create(filepath.Join(dir, "exec-corrupt.journal"))
	f.Write([]byte("invalid json"))
	f.Close()

	_, err := journal.ReadExecution("exec-corrupt")
	assert.Error(t, err)
}
