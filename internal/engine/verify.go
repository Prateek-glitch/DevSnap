package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/devsnap-io/devsnap/internal/snapshot"
	"github.com/devsnap-io/devsnap/internal/validator"
)

// VerifyReport holds the execution results to be returned to the CLI.
type VerifyReport struct {
	Valid          bool
	SnapshotID     string
	SchemaErrors   []string
	SchemaWarnings []string
	ChecksumErrors []string
	Duration       time.Duration
}

// VerifyService orchestrates the end-to-end verification workflow.
type VerifyService struct {
	snapManager *snapshot.Manager
	validator   *validator.Validator
	reporter    Reporter
}

// NewVerifyService creates a VerifyService with all required dependencies.
func NewVerifyService(
	snapManager *snapshot.Manager,
	val *validator.Validator,
	reporter Reporter,
) *VerifyService {
	return &VerifyService{
		snapManager: snapManager,
		validator:   val,
		reporter:    reporter,
	}
}

// Execute runs a full verification operation.
func (s *VerifyService) Execute(ctx context.Context, snapshotID string) (*VerifyReport, error) {
	start := time.Now()
	s.reporter.Header(fmt.Sprintf("DevSnap Verify: %s", snapshotID))
	s.reporter.Blank()

	report := &VerifyReport{
		Valid:      true,
		SnapshotID: snapshotID,
	}

	// 1. Load Snapshot (Parses Manifest and Plugin Data)
	s.reporter.Step("Loading snapshot manifest...")
	snap, _, err := s.snapManager.Load(ctx, snapshotID)
	if err != nil {
		s.reporter.Error("Failed to load snapshot: %v", err)
		return nil, fmt.Errorf("loading snapshot: %w", err)
	}

	// 2. Validate Schema
	s.reporter.Step("Validating schema and metadata...")
	valReport, err := s.validator.Verify(ctx, snap)
	if err != nil {
		s.reporter.Error("Validator error: %v", err)
		return nil, fmt.Errorf("validator error: %w", err)
	}

	report.SchemaErrors = valReport.Errors
	report.SchemaWarnings = valReport.Warnings

	for _, warn := range valReport.Warnings {
		s.reporter.Warn("Schema: %s", warn)
	}
	for _, err := range valReport.Errors {
		s.reporter.Error("Schema: %s", err)
		report.Valid = false
	}

	if valReport.Valid {
		s.reporter.Success("Manifest schema is valid.")
	}

	// 3. Verify Checksums
	s.reporter.Blank()
	s.reporter.Step("Verifying file checksums...")
	
	checksumErrors, err := s.snapManager.VerifyChecksums(ctx, snapshotID)
	if err != nil {
		s.reporter.Error("Checksum verification error: %v", err)
		return nil, fmt.Errorf("verifying checksums: %w", err)
	}

	for path, err := range checksumErrors {
		report.ChecksumErrors = append(report.ChecksumErrors, fmt.Sprintf("%s: %v", path, err))
		s.reporter.Error("Checksum mismatch: %s - %v", path, err)
		report.Valid = false
	}

	if len(checksumErrors) == 0 {
		s.reporter.Success("All file checksums match.")
	}

	report.Duration = time.Since(start)
	
	s.printSummary(report)

	return report, nil
}

func (s *VerifyService) printSummary(report *VerifyReport) {
	s.reporter.Blank()
	s.reporter.Header("Verification Complete")
	
	if report.Valid {
		s.reporter.Success("Snapshot is trusted and structurally sound.")
	} else {
		s.reporter.Error("Snapshot is CORRUPTED or INVALID.")
	}
	
	s.reporter.Info("Duration: %v", report.Duration)
	s.reporter.Blank()
}
