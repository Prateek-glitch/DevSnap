package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/devsnap-io/devsnap/internal/config"
	"github.com/devsnap-io/devsnap/internal/platform"
	"github.com/devsnap-io/devsnap/internal/plugin"
	"github.com/devsnap-io/devsnap/internal/snapshot"
	"github.com/devsnap-io/devsnap/pkg/types"
)

// Reporter abstracts progress and status logging.
type Reporter interface {
	Info(format string, args ...any)
	Success(format string, args ...any)
	Warn(format string, args ...any)
	Error(format string, args ...any)
	Debug(format string, args ...any)
	Step(format string, args ...any)
	Header(format string, args ...any)
	Blank()
	PluginResult(name string, status string, duration time.Duration, err error)
}

// CaptureOptions controls the behavior of a capture operation.
type CaptureOptions struct {
	Tags        []string
	Notes       string
	OnlyPlugins []string
	Verbose     bool
}

// CaptureReport holds the execution results to be returned to the CLI.
type CaptureReport struct {
	SuccessfulPlugins []string
	FailedPlugins     []string
	SkippedPlugins    []string
	Warnings          []string
	Duration          time.Duration
	SnapshotPath      string
	ExitStatus        int
}

// CaptureService orchestrates the end-to-end capture workflow.
type CaptureService struct {
	registry    *plugin.Registry
	snapManager *snapshot.Manager
	platform    *platform.Info
	config      *config.Config
	reporter    Reporter
}

// NewCaptureService creates a CaptureService with all required dependencies.
func NewCaptureService(
	registry *plugin.Registry,
	snapManager *snapshot.Manager,
	platform *platform.Info,
	cfg *config.Config,
	reporter Reporter,
) *CaptureService {
	return &CaptureService{
		registry:    registry,
		snapManager: snapManager,
		platform:    platform,
		config:      cfg,
		reporter:    reporter,
	}
}

// Execute runs a full capture operation.
func (s *CaptureService) Execute(ctx context.Context, opts CaptureOptions) (*CaptureReport, error) {
	start := time.Now()

	s.reporter.Header("DevSnap Capture")
	s.reporter.Info("Platform: %s/%s %s", s.platform.OS, s.platform.Arch, s.platform.Distro)
	s.reporter.Info("Hostname: %s", s.platform.Hostname)
	s.reporter.Blank()

	// 1. Resolve Plugins
	plugins := s.resolvePlugins(opts)
	if len(plugins) == 0 {
		return nil, fmt.Errorf("no applicable plugins found for platform %s", s.platform.OS)
	}

	s.reporter.Step("Scanning with %d plugins...", len(plugins))
	s.reporter.Blank()

	// 2. Build and Validate DAG
	dag := NewDAG(plugins)
	if err := dag.Validate(); err != nil {
		return nil, fmt.Errorf("plugin dependency error: %w", err)
	}

	// 3. Execute plugins concurrently (best effort, collects errors without panicking)
	// Passing a nil logger for now to executor if it's coupled, but let's assume it accepts the callback for reporting.
	executor := plugin.NewExecutor(s.registry, nil, s.config.Capture.MaxConcurrency)
	execResult := executor.CaptureAll(ctx, plugins, s.platform.OS, func(name string, result *types.CaptureResult, duration time.Duration, err error) {
		if err != nil {
			s.reporter.PluginResult(name, "failed", duration, err)
		} else if result == nil {
			s.reporter.PluginResult(name, "skipped", duration, nil)
		} else {
			s.reporter.PluginResult(name, "captured", duration, nil)
		}
	})

	s.reporter.Blank()

	// 4. Create snapshot domain object and persist it
	snap, err := s.snapManager.Create(ctx, s.platform, execResult, opts.Tags, opts.Notes)
	if err != nil {
		return nil, fmt.Errorf("creating snapshot: %w", err)
	}

	totalDuration := time.Since(start)

	// 5. Build Capture Report
	report := &CaptureReport{
		Duration:     totalDuration,
		SnapshotPath: fmt.Sprintf("%s/%s", s.config.SnapshotDir, snap.ID),
		ExitStatus:   0,
	}

	for name := range execResult.Results {
		report.SuccessfulPlugins = append(report.SuccessfulPlugins, name)
	}
	for name := range execResult.Errors {
		report.FailedPlugins = append(report.FailedPlugins, name)
	}
	for name := range execResult.Skipped {
		report.SkippedPlugins = append(report.SkippedPlugins, name)
	}

	if len(report.FailedPlugins) > 0 {
		report.ExitStatus = 1
	}

	s.printSummary(report)

	return report, nil
}

// resolvePlugins determines which plugins to run based on configuration
func (s *CaptureService) resolvePlugins(opts CaptureOptions) []types.Plugin {
	var plugins []types.Plugin
	if len(opts.OnlyPlugins) > 0 {
		for _, name := range opts.OnlyPlugins {
			p, err := s.registry.Get(name)
			if err != nil {
				s.reporter.Warn("Plugin %q not found, skipping", name)
				continue
			}
			plugins = append(plugins, p)
		}
	} else {
		plugins = s.registry.FilterByPlatform(s.platform.OS)
		if len(s.config.Capture.ExcludePlugins) > 0 {
			plugins = s.registry.Exclude(s.config.Capture.ExcludePlugins)
		}
	}
	return plugins
}

func (s *CaptureService) printSummary(report *CaptureReport) {
	s.reporter.Header("Capture Complete")
	s.reporter.Info("Snapshot ID:  %s", report.SnapshotPath)
	s.reporter.Info("Captured:     %d plugins", len(report.SuccessfulPlugins))
	s.reporter.Info("Skipped:      %d plugins", len(report.SkippedPlugins))
	s.reporter.Info("Failed:       %d plugins", len(report.FailedPlugins))
	s.reporter.Info("Duration:     %v", report.Duration)
	s.reporter.Blank()
	if len(report.FailedPlugins) > 0 {
		s.reporter.Warn("Some plugins failed. Run 'devsnap doctor' for diagnostics.")
	}
}
