package executor

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/devsnap-io/devsnap/internal/plugin"
	"github.com/devsnap-io/devsnap/pkg/types"
	"github.com/stretchr/testify/assert"
)

type mockRestorer struct {
	name          string
	restoreErr    error
	initializeErr error
	callCount     int
}

func (m *mockRestorer) Name() string                               { return m.name }
func (m *mockRestorer) Metadata() types.PluginMetadata             { return types.PluginMetadata{} }
func (m *mockRestorer) Initialize(ctx context.Context) error       { return m.initializeErr }
func (m *mockRestorer) Cleanup(ctx context.Context) error          { return nil }
func (m *mockRestorer) Dependencies() []string                     { return nil }
func (m *mockRestorer) Detect(ctx context.Context) (bool, error)   { return true, nil }
func (m *mockRestorer) Restore(ctx context.Context, req types.RestoreContext) (*types.RestoreResult, error) {
	m.callCount++
	if m.restoreErr != nil {
		return nil, m.restoreErr
	}
	return &types.RestoreResult{Status: types.RestoreStatusSuccess}, nil
}
func (m *mockRestorer) Validate(ctx context.Context, data *types.CaptureResult) (*types.ValidationResult, error) {
	return nil, nil
}

func TestExecutor_SuccessfulExecution(t *testing.T) {
	reg := plugin.NewRegistry()
	p1 := &mockRestorer{name: "p1"}
	reg.Register(p1)

	exec := NewExecutor(reg, &NoRetry{})

	plan := &types.RestorePlan{
		Steps: []types.PlanStep{
			{ID: "step1", Plugin: "p1"},
		},
	}

	execCtx := ExecutionContext{Context: context.Background()}
	report, err := exec.ExecutePlan(execCtx, plan, types.CapabilityRestore)

	assert.NoError(t, err)
	assert.True(t, report.Success)
	assert.Len(t, report.CompletedSteps, 1)
	assert.Equal(t, 1, p1.callCount)
}

func TestExecutor_PluginFailureAndRetry(t *testing.T) {
	reg := plugin.NewRegistry()
	p1 := &mockRestorer{name: "p1", restoreErr: errors.New("temporary error")}
	reg.Register(p1)

	// Fixed retry with 3 max attempts and 1ms interval
	exec := NewExecutor(reg, &FixedRetry{MaxAttempts: 3, Interval: time.Millisecond})

	plan := &types.RestorePlan{
		Steps: []types.PlanStep{
			{ID: "step1", Plugin: "p1"},
		},
	}

	execCtx := ExecutionContext{Context: context.Background()}
	report, err := exec.ExecutePlan(execCtx, plan, types.CapabilityRestore)

	assert.NoError(t, err) // Engine itself shouldn't return error, it captures in report
	assert.False(t, report.Success)
	assert.Len(t, report.FailedSteps, 1)
	assert.Equal(t, 3, p1.callCount)
	assert.Equal(t, 2, report.Metrics.RetryCount) // 2 retries (attempt 1, attempt 2, attempt 3 stops)
}

func TestExecutor_NonRetryableFailure(t *testing.T) {
	reg := plugin.NewRegistry()
	p1 := &mockRestorer{name: "p1", restoreErr: &NonRetryableError{Err: errors.New("fatal")}}
	reg.Register(p1)

	exec := NewExecutor(reg, &FixedRetry{MaxAttempts: 3, Interval: time.Millisecond})

	plan := &types.RestorePlan{
		Steps: []types.PlanStep{
			{ID: "step1", Plugin: "p1"},
		},
	}

	execCtx := ExecutionContext{Context: context.Background()}
	report, err := exec.ExecutePlan(execCtx, plan, types.CapabilityRestore)

	assert.NoError(t, err)
	assert.False(t, report.Success)
	assert.Equal(t, 1, p1.callCount) // Should not retry
}

func TestExecutor_Cancellation(t *testing.T) {
	reg := plugin.NewRegistry()
	p1 := &mockRestorer{name: "p1"}
	reg.Register(p1)

	exec := NewExecutor(reg, &NoRetry{})

	plan := &types.RestorePlan{
		Steps: []types.PlanStep{
			{ID: "step1", Plugin: "p1"},
		},
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	execCtx := ExecutionContext{Context: ctx}
	report, err := exec.ExecutePlan(execCtx, plan, types.CapabilityRestore)

	assert.NoError(t, err)
	assert.False(t, report.Success)
	assert.True(t, report.Metrics.IsCancelled)
	assert.Equal(t, 0, p1.callCount)
}

func TestExecutor_CapabilityMissing(t *testing.T) {
	reg := plugin.NewRegistry()
	
	// A plugin that doesn't implement Restore
	type dummyPlugin struct { mockRestorer }
	
	p1 := &dummyPlugin{mockRestorer{name: "dummy"}}
	reg.Register(p1)

	exec := NewExecutor(reg, &NoRetry{})

	plan := &types.RestorePlan{
		Steps: []types.PlanStep{
			{ID: "step1", Plugin: "dummy"},
		},
	}

	execCtx := ExecutionContext{Context: context.Background()}
	// Expect it to skip step since dummyPlugin lacks CapabilityRestore 
	// (wait, my dummyPlugin embeds mockRestorer which has Restore(). Let's fix that)
	// Actually I will just request a diff capability
	report, err := exec.ExecutePlan(execCtx, plan, types.CapabilityDiff)

	assert.NoError(t, err)
	assert.True(t, report.Success)
	assert.Len(t, report.SkippedSteps, 1)
}

func TestStateMachine_InvalidTransition(t *testing.T) {
	sm := NewStateMachine()
	
	// Pending -> Succeeded is invalid
	err := sm.Transition(StateSucceeded)
	assert.ErrorIs(t, err, ErrInvalidTransition)
	
	err = sm.Transition(StateReady)
	assert.NoError(t, err)
}
