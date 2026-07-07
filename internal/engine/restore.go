package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/devsnap-io/devsnap/internal/config"
	"github.com/devsnap-io/devsnap/internal/platform"
	"github.com/devsnap-io/devsnap/internal/plugin"
	"github.com/devsnap-io/devsnap/internal/snapshot"
	"github.com/devsnap-io/devsnap/internal/ui"
	"github.com/devsnap-io/devsnap/internal/planner"
	"github.com/devsnap-io/devsnap/internal/executor"
	"github.com/devsnap-io/devsnap/pkg/types"
)

// RestoreOptions controls the behavior of a restore operation.
type RestoreOptions struct {
	SnapshotID string
	DryRun     bool
	Force      bool // Skip confirmation
	Verbose    bool
	Policy     executor.ExecutionPolicy
}

// RestoreEngine orchestrates the restoration of a snapshot.
type RestoreEngine struct {
	registry    *plugin.Registry
	snapManager *snapshot.Manager
	platform    *platform.Info
	config      *config.Config
	logger      *ui.Logger
	planner     *planner.PlannerService
	executor    *executor.Executor
}

func NewRestoreEngine(
	registry *plugin.Registry,
	snapManager *snapshot.Manager,
	platform *platform.Info,
	cfg *config.Config,
	logger *ui.Logger,
	plannerService *planner.PlannerService,
	exec *executor.Executor,
) *RestoreEngine {
	return &RestoreEngine{
		registry:    registry,
		snapManager: snapManager,
		platform:    platform,
		config:      cfg,
		logger:      logger,
		planner:     plannerService,
		executor:    exec,
	}
}

func (e *RestoreEngine) Execute(ctx context.Context, opts RestoreOptions) (*executor.ExecutionReport, error) {
	e.logger.Header("DevSnap Restore Execution")
	
	// 1. Generate Restore Plan
	plan, err := e.planner.Plan(ctx, opts.SnapshotID)
	if err != nil {
		return nil, fmt.Errorf("planning failed: %w", err)
	}

	if len(plan.Steps) == 0 {
		e.logger.Info("Nothing to restore. System is up to date.")
		return &executor.ExecutionReport{Success: true}, nil
	}

	// 2. Interactive Confirmation
	if !opts.Force && !opts.DryRun {
		e.logger.Warn("You are about to modify your system.")
		e.logger.Info("Are you sure you want to proceed? (yes/no)")
		
		// In a real CLI, we would read from os.Stdin
		// For this implementation, assume it's rejected unless forced or handled by higher CLI layer.
		// For testing simplicity, if not force, we abort.
		return nil, fmt.Errorf("user confirmation required (use --yes to bypass)")
	}

	// 3. Execution Policy Selection
	policy := opts.Policy
	if policy == "" {
		policy = executor.PolicyFailFast
	}
	if opts.DryRun {
		policy = executor.PolicyDryRun
	}

	e.logger.Step("Beginning execution (Policy: %s)", policy)

	// 4. Set up Execution Context
	execCtx := executor.ExecutionContext{
		Context:         ctx,
		ExecutionID:     fmt.Sprintf("exec-%d", time.Now().Unix()),
		PlanID:          plan.PlanID,
		Reporter:        &uiReporter{logger: e.logger},
		Workspace:       e.config.DataDir,
		DryRun:          opts.DryRun,
		Policy:          policy,
		RollbackEnabled: false, // Sprint 6 explicit requirement: out of scope
	}

	// 5. Invoke Execution Engine
	report, err := e.executor.ExecutePlan(execCtx, plan, types.CapabilityRestore)
	if err != nil {
		return nil, fmt.Errorf("execution engine failure: %w", err)
	}

	// 6. Produce Restore Report
	e.printReport(report, opts.DryRun)

	return report, nil
}

func (e *RestoreEngine) printReport(report *executor.ExecutionReport, dryRun bool) {
	e.logger.Blank()
	if dryRun {
		e.logger.Header("Dry Run Complete")
	} else {
		e.logger.Header("Restore Complete")
	}

	table := ui.NewTable("Metric", "Value")
	table.AddRow("Status", func() string {
		if report.Success {
			return ui.SuccessBold.Sprint("SUCCESS")
		}
		return ui.ErrorBold.Sprint("FAILED")
	}())
	table.AddRow("Duration", ui.Duration(report.Duration))
	table.AddRow("Completed Steps", fmt.Sprintf("%d", len(report.CompletedSteps)))
	table.AddRow("Failed Steps", fmt.Sprintf("%d", len(report.FailedSteps)))
	table.AddRow("Skipped Steps", fmt.Sprintf("%d", len(report.SkippedSteps)))
	table.AddRow("Retries", fmt.Sprintf("%d", report.Metrics.RetryCount))
	table.Render()

	if len(report.FailedSteps) > 0 {
		e.logger.Blank()
		e.logger.Warn("Failed Steps:")
		for _, step := range report.FailedSteps {
			e.logger.Info("  - %s", step)
		}
	}
}

// uiReporter implements types.ProgressReporter
type uiReporter struct {
	logger *ui.Logger
}

func (u *uiReporter) Report(message string, percentage int) {
	// Use carriage return to overwrite line for progress
	fmt.Printf("\r\033[K[%3d%%] %s", percentage, message)
	if percentage >= 100 {
		fmt.Println()
	}
}
