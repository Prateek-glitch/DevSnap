package validator

import (
	"context"
	"fmt"
	"time"

	"github.com/devsnap-io/devsnap/pkg/types"
)

// ValidationReport contains the results of a snapshot validation.
type ValidationReport struct {
	Valid      bool
	Errors     []string
	Warnings   []string
	Duration   time.Duration
	SnapshotID string
}

// Validator validates the schema and logical correctness of a Snapshot.
type Validator struct{}

// New creates a new Validator.
func New() *Validator {
	return &Validator{}
}

// Verify inspects a Snapshot domain object for schema compliance and metadata correctness.
// It does NOT verify file integrity (checksums); that is handled by the integrity layer.
func (v *Validator) Verify(ctx context.Context, snap *types.Snapshot) (*ValidationReport, error) {
	start := time.Now()
	report := &ValidationReport{
		Valid:      true,
		SnapshotID: snap.ID,
	}

	// 1. Schema Validation
	if snap.Version != "1" {
		report.Errors = append(report.Errors, fmt.Sprintf("unsupported snapshot version: %q", snap.Version))
	}
	if snap.SchemaVersion == "" {
		report.Errors = append(report.Errors, "schema_version is missing")
	} else if snap.SchemaVersion != "v1" {
		report.Warnings = append(report.Warnings, fmt.Sprintf("unknown schema version: %q", snap.SchemaVersion))
	}
	if snap.ID == "" {
		report.Errors = append(report.Errors, "snapshot ID is missing")
	}

	// 2. Metadata Validation
	if snap.CreatedAt.IsZero() {
		report.Errors = append(report.Errors, "creation timestamp is missing")
	}
	if snap.Platform.OS == "" {
		report.Errors = append(report.Errors, "platform OS is missing")
	}
	if snap.GeneratorVersion == "" {
		report.Warnings = append(report.Warnings, "generator_version is missing")
	}

	// 3. Plugin Validation
	if len(snap.Plugins) == 0 {
		report.Warnings = append(report.Warnings, "snapshot contains no plugins")
	}
	for _, p := range snap.Plugins {
		if p.Name == "" {
			report.Errors = append(report.Errors, "plugin entry missing name")
		}
		if p.Status != types.PluginStatusCaptured && p.Status != types.PluginStatusFailed && p.Status != types.PluginStatusSkipped {
			report.Errors = append(report.Errors, fmt.Sprintf("plugin %q has invalid status: %q", p.Name, p.Status))
		}
	}

	if len(report.Errors) > 0 {
		report.Valid = false
	}

	report.Duration = time.Since(start)
	return report, nil
}
