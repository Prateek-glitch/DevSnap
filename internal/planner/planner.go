package planner

import (
	"context"
	"fmt"

	"github.com/devsnap-io/devsnap/internal/compare"
	"github.com/devsnap-io/devsnap/internal/inspector"
	"github.com/devsnap-io/devsnap/internal/plan"
	"github.com/devsnap-io/devsnap/internal/platform"
	"github.com/devsnap-io/devsnap/internal/plugin"
	"github.com/devsnap-io/devsnap/internal/snapshot"
	"github.com/devsnap-io/devsnap/internal/validator"
	"github.com/devsnap-io/devsnap/pkg/types"
)

// Reporter defines the interface for progress logging.
type Reporter interface {
	Header(format string, args ...any)
	Info(format string, args ...any)
	Step(format string, args ...any)
	Warn(format string, args ...any)
	Blank()
}

// PlannerService orchestrates the planning pipeline.
type PlannerService struct {
	registry    *plugin.Registry
	snapManager *snapshot.Manager
	platform    *platform.Info
	reporter    Reporter
	validator   *validator.Validator
	inspector   *inspector.MachineInspector
	compare     *compare.Engine
	detector    *compare.ConflictDetector
	generator   *plan.Generator
}

// New creates a PlannerService.
func New(
	registry *plugin.Registry,
	snapManager *snapshot.Manager,
	platform *platform.Info,
	reporter Reporter,
	maxConcurrency int,
) *PlannerService {
	return &PlannerService{
		registry:    registry,
		snapManager: snapManager,
		platform:    platform,
		reporter:    reporter,
		validator:   validator.New(),
		inspector:   inspector.New(registry, maxConcurrency),
		compare:     compare.NewEngine(),
		detector:    compare.NewConflictDetector(),
		generator:   plan.NewGenerator(),
	}
}

// Plan builds a RestorePlan for the given snapshot.
func (s *PlannerService) Plan(ctx context.Context, snapshotID string) (*types.RestorePlan, error) {
	s.reporter.Header("Restore Planning")
	s.reporter.Info("Snapshot ID: %s", snapshotID)
	s.reporter.Info("Target OS: %s", s.platform.OS)
	s.reporter.Blank()

	// 1. Load Snapshot
	s.reporter.Step("Loading snapshot manifest...")
	snap, _, err := s.snapManager.Load(ctx, snapshotID)
	if err != nil {
		return nil, fmt.Errorf("loading snapshot: %w", err)
	}

	// 2. Verify Snapshot
	s.reporter.Step("Verifying snapshot integrity...")
	valReport, err := s.validator.Verify(ctx, snap)
	if err != nil || !valReport.Valid {
		return nil, fmt.Errorf("snapshot is invalid or corrupted")
	}

	// 3. Inspect Current Machine
	s.reporter.Step("Inspecting current machine state...")
	plugins := s.registry.FilterByPlatform(s.platform.OS)
	currentResults, err := s.inspector.Inspect(ctx, s.platform.OS, plugins)
	if err != nil {
		return nil, fmt.Errorf("inspecting machine: %w", err)
	}

	// 4. Compare
	s.reporter.Step("Comparing snapshot vs current state...")
	diff, err := s.compare.Diff(snap, currentResults)
	if err != nil {
		return nil, fmt.Errorf("comparing states: %w", err)
	}

	// 5. Detect Conflicts
	conflicts := s.detector.Detect(diff, snap.Platform.OS, s.platform.OS)

	// 6. Generate Plan
	s.reporter.Step("Generating execution plan...")
	execPlan, err := s.generator.Generate(diff, conflicts)
	if err != nil {
		return nil, fmt.Errorf("generating plan: %w", err)
	}
	execPlan.SnapshotID = snapshotID
	execPlan.Platform = s.platform.PlatformInfo

	s.printPlan(execPlan)

	return execPlan, nil
}

func (s *PlannerService) printPlan(plan *types.RestorePlan) {
	s.reporter.Blank()
	s.reporter.Header("Execution Plan")

	for _, step := range plan.Steps {
		s.reporter.Info("%s. %s", step.ID, step.Description)
	}

	s.reporter.Blank()
	s.reporter.Info("Warnings:         %d", len(plan.Warnings))
	s.reporter.Info("Conflicts:        %d", len(plan.Conflicts))
	s.reporter.Info("Estimated Time:   %v", plan.EstimatedDuration)
	if plan.ApprovalRequired {
		s.reporter.Warn("Approval Required: YES")
	} else {
		s.reporter.Info("Approval Required: NO")
	}
	s.reporter.Blank()
	s.reporter.Info("No changes have been made.")
}
