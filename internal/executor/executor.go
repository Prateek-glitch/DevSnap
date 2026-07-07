package executor

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/devsnap-io/devsnap/internal/plugin"
	"github.com/devsnap-io/devsnap/pkg/types"
)

type Executor struct {
	registry *plugin.Registry
	strategy RetryStrategy
}

func NewExecutor(registry *plugin.Registry, strategy RetryStrategy) *Executor {
	if strategy == nil {
		strategy = &NoRetry{}
	}
	return &Executor{
		registry: registry,
		strategy: strategy,
	}
}

func (e *Executor) ExecutePlan(execCtx ExecutionContext, plan *types.RestorePlan, capability types.Capability) (*ExecutionReport, error) {
	start := time.Now()

	ctx := execCtx.Context
	if execCtx.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, execCtx.Timeout)
		defer cancel()
	}

	report := &ExecutionReport{
		ExecutionID: execCtx.ExecutionID,
		Metrics: Metrics{
			PluginDurations: make(map[string]time.Duration),
		},
	}

	var rollbacks []ActionHook
	defer func() {
		// Sprint 6 will consume these rollbacks if required
		_ = rollbacks
	}()

	for _, step := range plan.Steps {
		if err := ctx.Err(); err != nil {
			report.Metrics.IsCancelled = true
			break
		}

		err := e.executeStep(ctx, execCtx, step, capability, report, &rollbacks)
		if err != nil {
			report.FailedSteps = append(report.FailedSteps, step.ID)
			report.Metrics.Failures++
			
			if execCtx.Policy == PolicyFailFast || execCtx.Policy == "" {
				break
			}
			// PolicyContinueOnError or PolicyBestEffort continue to next step
		}
	}

	report.Duration = time.Since(start)
	report.Metrics.ExecutionTime = report.Duration
	report.Success = report.Metrics.Failures == 0 && !report.Metrics.IsCancelled

	return report, nil
}

func (e *Executor) executeStep(ctx context.Context, execCtx ExecutionContext, step types.PlanStep, cap types.Capability, report *ExecutionReport, rollbacks *[]ActionHook) error {
	sm := NewStateMachine()
	sm.Transition(StateReady)

	p, err := e.registry.Get(step.Plugin)
	if err != nil {
		sm.Transition(StateFailed)
		return fmt.Errorf("plugin %q not found", step.Plugin)
	}

	if !plugin.SupportsCapability(p, cap) {
		sm.Transition(StateSkipped)
		report.SkippedSteps = append(report.SkippedSteps, step.ID)
		report.Metrics.SkippedSteps++
		return nil
	}

	var attempt int
	for {
		attempt++
		sm.Transition(StateRunning)

		start := time.Now()
		stepErr := e.runPluginLifecycle(ctx, execCtx, p, step, cap, rollbacks)
		duration := time.Since(start)

		report.Metrics.PluginDurations[step.Plugin] += duration

		if stepErr == nil {
			sm.Transition(StateSucceeded)
			report.CompletedSteps = append(report.CompletedSteps, step.ID)
			report.Metrics.SuccessCount++
			return nil
		}

		if !IsRetryable(stepErr) {
			sm.Transition(StateFailed)
			return stepErr
		}

		backoff, canRetry := e.strategy.NextBackoff(attempt)
		if !canRetry {
			sm.Transition(StateFailed)
			return stepErr
		}

		report.Metrics.RetryCount++
		report.Warnings = append(report.Warnings, fmt.Sprintf("Step %s failed, retrying in %s (attempt %d)", step.ID, backoff, attempt+1))
		sm.Transition(StateReady)
		
		if err := SleepWithContext(ctx, backoff); err != nil {
			sm.Transition(StateCancelled)
			return err
		}
	}
}

func (e *Executor) runPluginLifecycle(ctx context.Context, execCtx ExecutionContext, p types.Plugin, step types.PlanStep, cap types.Capability, rollbacks *[]ActionHook) error {
	if err := p.Initialize(ctx); err != nil {
		return &NonRetryableError{Err: fmt.Errorf("initialization failed: %w", err)}
	}
	defer p.Cleanup(context.Background())

	// Example execution logic for known capability Restore.
	// For other capabilities, similar assertions would be used.
	if restorer, ok := p.(types.Restorer); ok && cap == types.CapabilityRestore {
		*rollbacks = append(*rollbacks, ActionHook{
			Description: fmt.Sprintf("Rollback step %s", step.ID),
			Action: func(c context.Context) error { return nil },
		})
		
		rCtx := types.RestoreContext{
			Context: ctx,
			Workspace: execCtx.Workspace,
			Configuration: execCtx.Configuration,
			Logger: execCtx.Logger,
			ProgressReporter: execCtx.Reporter,
			DryRun: execCtx.DryRun,
		}
		
		res, err := restorer.Restore(ctx, rCtx)
		if err != nil {
			return err
		}
		if res.Status == types.RestoreStatusFailed {
			return errors.New("restore returned failed status")
		}
	}

	return nil
}
