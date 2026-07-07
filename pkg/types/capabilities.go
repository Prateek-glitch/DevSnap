package types

import (
	"context"
	"log/slog"
)

// Capability is an enum representing supported plugin actions.
type Capability string

const (
	CapabilityCapture Capability = "Capture"
	CapabilityRestore Capability = "Restore"
	CapabilityDoctor  Capability = "Doctor"
	CapabilityVerify  Capability = "Verify"
	CapabilityDiff    Capability = "Diff"
)

// ProgressReporter allows plugins to report granular progress during execution.
type ProgressReporter interface {
	Report(message string, percentage int)
}

// RestoreContext encapsulates all execution parameters passed to a plugin during restore.
// By passing a context object instead of individual arguments, we keep the plugin
// interface stable even as engine requirements evolve (e.g., adding rollback).
type RestoreContext struct {
	// Context is the cancellation context for the operation.
	Context context.Context
	
	// SnapshotID is the identifier of the snapshot being restored.
	SnapshotID string

	// Data contains the plugin-specific captured state.
	Data *CaptureResult

	// PlanStep contains the specific execution step planned by the engine.
	PlanStep *PlanStep

	// Workspace is the path to the working directory or snapshot temporary files.
	Workspace string

	// Configuration holds any global or plugin-specific settings.
	Configuration map[string]string

	// Logger provides structured logging scoped to this plugin execution.
	Logger *slog.Logger

	// ProgressReporter allows the plugin to report execution progress to the UI.
	ProgressReporter ProgressReporter

	// DryRun indicates if the plugin should only simulate the action.
	DryRun bool
	
	// RollbackMetadata will hold future state required to revert this restore.
	RollbackMetadata map[string]any
}

// Capturer implies the plugin can export state.
type Capturer interface {
	Plugin
	Capture(ctx context.Context) (*CaptureResult, error)
}

// Restorer implies the plugin can mutate the system to match a snapshot.
type Restorer interface {
	Plugin
	Restore(ctx context.Context, req RestoreContext) (*RestoreResult, error)
	Validate(ctx context.Context, data *CaptureResult) (*ValidationResult, error)
}

// Doctor implies the plugin can run health checks.
type Doctor interface {
	Plugin
	Health(ctx context.Context) (*HealthResult, error)
}

// Verifier implies the plugin can verify the integrity of the captured state.
type Verifier interface {
	Plugin
	Verify(ctx context.Context, data *CaptureResult) (*ValidationResult, error)
}

// Differ implies the plugin can compare captured state against another state.
type Differ interface {
	Plugin
	Diff(ctx context.Context, source *CaptureResult, target *CaptureResult) (*DiffResult, error)
}
