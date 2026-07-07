package engine

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/devsnap-io/devsnap/internal/platform"
	"github.com/devsnap-io/devsnap/internal/plugin"
	"github.com/devsnap-io/devsnap/internal/ui"
	"github.com/devsnap-io/devsnap/pkg/types"
)

// DoctorEngine performs diagnostic checks on the system and all plugins.
//
// It reports on:
//   - Plugin health (binary availability, config files, etc.)
//   - PATH correctness
//   - Missing dependencies
//   - Version conflicts (future)
type DoctorEngine struct {
	registry *plugin.Registry
	platform *platform.Info
	logger   *ui.Logger
}

// NewDoctorEngine creates a doctor engine.
func NewDoctorEngine(
	registry *plugin.Registry,
	platform *platform.Info,
	logger *ui.Logger,
) *DoctorEngine {
	return &DoctorEngine{
		registry: registry,
		platform: platform,
		logger:   logger,
	}
}

// DiagnosticReport holds the complete results of a doctor run.
type DiagnosticReport struct {
	// SystemChecks are checks on the overall system health.
	SystemChecks []types.HealthCheck `yaml:"system_checks" json:"system_checks"`

	// PluginHealth maps plugin name to its health result.
	PluginHealth map[string]*types.HealthResult `yaml:"plugin_health" json:"plugin_health"`

	// OverallStatus is the worst status across all checks.
	OverallStatus types.HealthStatus `yaml:"overall_status" json:"overall_status"`

	// Duration is how long the doctor run took.
	Duration time.Duration `yaml:"duration" json:"duration"`
}

// Run executes all diagnostic checks and returns a comprehensive report.
func (e *DoctorEngine) Run(ctx context.Context) (*DiagnosticReport, error) {
	start := time.Now()

	e.logger.Header("DevSnap Doctor")
	e.logger.Info("Running diagnostics...")
	e.logger.Blank()

	report := &DiagnosticReport{
		PluginHealth:  make(map[string]*types.HealthResult),
		OverallStatus: types.HealthStatusHealthy,
	}

	// System-level checks
	e.logger.Step("System checks")
	report.SystemChecks = e.runSystemChecks()
	for _, check := range report.SystemChecks {
		e.printHealthCheck(check)
		report.OverallStatus = worstStatus(report.OverallStatus, check.Status)
	}

	e.logger.Blank()

	// Plugin health checks
	e.logger.Step("Plugin health")
	plugins := e.registry.FilterByPlatform(e.platform.OS)
	for _, p := range plugins {
		doctor, ok := p.(types.Doctor)
		if !ok {
			continue
		}
		health, err := doctor.Health(ctx)
		if err != nil {
			health = &types.HealthResult{
				PluginName: p.Name(),
				Status:     types.HealthStatusUnhealthy,
				Checks: []types.HealthCheck{
					{
						Name:    "health_check",
						Status:  types.HealthStatusUnhealthy,
						Message: fmt.Sprintf("Health check failed: %v", err),
					},
				},
			}
		}

		report.PluginHealth[p.Name()] = health
		report.OverallStatus = worstStatus(report.OverallStatus, health.Status)

		// Print plugin health
		symbol := ui.SymbolSuccess
		symbolColor := ui.Success
		if health.Status == types.HealthStatusDegraded {
			symbol = ui.SymbolWarning
			symbolColor = ui.Warning
		} else if health.Status == types.HealthStatusUnhealthy {
			symbol = ui.SymbolFailure
			symbolColor = ui.Error
		}

		e.logger.Info("%s %s (%s)",
			symbolColor.Sprint(symbol),
			p.Metadata().DisplayName,
			health.Status,
		)

		// Print individual checks if not healthy
		if health.Status != types.HealthStatusHealthy {
			for _, check := range health.Checks {
				if check.Status != types.HealthStatusHealthy {
					e.printHealthCheck(check)
				}
			}
		}
	}

	report.Duration = time.Since(start)

	// Summary
	e.logger.Blank()
	e.printSummary(report)

	return report, nil
}

// runSystemChecks performs system-level diagnostic checks.
func (e *DoctorEngine) runSystemChecks() []types.HealthCheck {
	var checks []types.HealthCheck

	// Check PATH
	checks = append(checks, e.checkPATH())

	// Check common dev directories
	checks = append(checks, e.checkDevDirectories()...)

	// Check essential tools
	checks = append(checks, e.checkEssentialTools()...)

	return checks
}

// checkPATH validates that the PATH environment variable is well-formed.
func (e *DoctorEngine) checkPATH() types.HealthCheck {
	pathEnv := os.Getenv("PATH")
	if pathEnv == "" {
		return types.HealthCheck{
			Name:    "path_set",
			Status:  types.HealthStatusUnhealthy,
			Message: "PATH environment variable is empty",
			Fix:     "Check your shell configuration (.bashrc, .zshrc)",
		}
	}

	paths := strings.Split(pathEnv, ":")
	var missing []string
	for _, p := range paths {
		if _, err := os.Stat(p); os.IsNotExist(err) {
			missing = append(missing, p)
		}
	}

	if len(missing) > 0 {
		return types.HealthCheck{
			Name:    "path_valid",
			Status:  types.HealthStatusDegraded,
			Message: fmt.Sprintf("PATH contains %d non-existent directories", len(missing)),
			Fix:     fmt.Sprintf("Remove or create: %s", strings.Join(missing, ", ")),
		}
	}

	return types.HealthCheck{
		Name:    "path_valid",
		Status:  types.HealthStatusHealthy,
		Message: fmt.Sprintf("PATH contains %d valid directories", len(paths)),
	}
}

// checkDevDirectories checks for common development directories.
func (e *DoctorEngine) checkDevDirectories() []types.HealthCheck {
	var checks []types.HealthCheck

	// Check home directory is accessible
	if _, err := os.Stat(e.platform.HomeDir); err != nil {
		checks = append(checks, types.HealthCheck{
			Name:    "home_dir",
			Status:  types.HealthStatusUnhealthy,
			Message: fmt.Sprintf("Home directory not accessible: %s", e.platform.HomeDir),
		})
	} else {
		checks = append(checks, types.HealthCheck{
			Name:    "home_dir",
			Status:  types.HealthStatusHealthy,
			Message: fmt.Sprintf("Home directory: %s", e.platform.HomeDir),
		})
	}

	return checks
}

// checkEssentialTools checks for tools that DevSnap depends on.
func (e *DoctorEngine) checkEssentialTools() []types.HealthCheck {
	var checks []types.HealthCheck

	essentials := []struct {
		name string
		fix  string
	}{
		{"git", "Install git: sudo apt install git"},
		{"curl", "Install curl: sudo apt install curl"},
	}

	for _, tool := range essentials {
		_, err := exec.LookPath(tool.name)
		if err != nil {
			checks = append(checks, types.HealthCheck{
				Name:    fmt.Sprintf("tool_%s", tool.name),
				Status:  types.HealthStatusDegraded,
				Message: fmt.Sprintf("%s is not installed", tool.name),
				Fix:     tool.fix,
			})
		} else {
			checks = append(checks, types.HealthCheck{
				Name:    fmt.Sprintf("tool_%s", tool.name),
				Status:  types.HealthStatusHealthy,
				Message: fmt.Sprintf("%s is installed", tool.name),
			})
		}
	}

	return checks
}

// printHealthCheck prints a single health check result.
func (e *DoctorEngine) printHealthCheck(check types.HealthCheck) {
	switch check.Status {
	case types.HealthStatusHealthy:
		e.logger.Success("%s: %s", check.Name, check.Message)
	case types.HealthStatusDegraded:
		e.logger.Warn("%s: %s", check.Name, check.Message)
		if check.Fix != "" {
			e.logger.Info("  Fix: %s", check.Fix)
		}
	case types.HealthStatusUnhealthy:
		e.logger.Error("%s: %s", check.Name, check.Message)
		if check.Fix != "" {
			e.logger.Info("  Fix: %s", check.Fix)
		}
	}
}

// printSummary outputs the doctor result summary.
func (e *DoctorEngine) printSummary(report *DiagnosticReport) {
	e.logger.Header("Diagnosis")

	switch report.OverallStatus {
	case types.HealthStatusHealthy:
		e.logger.Success("All checks passed! Your system is healthy.")
	case types.HealthStatusDegraded:
		e.logger.Warn("Some issues detected. Review warnings above.")
	case types.HealthStatusUnhealthy:
		e.logger.Error("Critical issues detected. Fix errors above before using DevSnap.")
	}

	e.logger.Info("Completed in %s", ui.Duration(report.Duration))
	e.logger.Blank()
}

// worstStatus returns the worse of two health statuses.
func worstStatus(a, b types.HealthStatus) types.HealthStatus {
	order := map[types.HealthStatus]int{
		types.HealthStatusHealthy:   0,
		types.HealthStatusUnknown:   1,
		types.HealthStatusDegraded:  2,
		types.HealthStatusUnhealthy: 3,
	}

	if order[b] > order[a] {
		return b
	}
	return a
}
