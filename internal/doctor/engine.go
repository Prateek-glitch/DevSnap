package doctor

import (
	"context"
	"fmt"
	"time"

	"github.com/devsnap-io/devsnap/internal/diff"
	"github.com/devsnap-io/devsnap/internal/inspector"
	"github.com/devsnap-io/devsnap/internal/plugin"
	"github.com/devsnap-io/devsnap/pkg/types"
)

type Engine struct {
	registry   *plugin.Registry
	inspector  *inspector.MachineInspector
	drift      *DriftDetectionEngine
	recommender *RecommendationEngine
}

func NewEngine(registry *plugin.Registry, insp *inspector.MachineInspector, differ *diff.Engine) *Engine {
	return &Engine{
		registry:   registry,
		inspector:  insp,
		drift:      NewDriftDetectionEngine(differ),
		recommender: NewRecommendationEngine(),
	}
}

func (e *Engine) Run(ctx context.Context, trustedSnapshot *types.Snapshot) (*Report, error) {
	start := time.Now()

	report := &Report{
		PluginHealth:   make(map[string]*types.HealthResult),
		OverallSeverity: SeverityInfo,
		HealthScore:    100,
	}

	// 2. Drift Detection
	if trustedSnapshot != nil {
		drift, err := e.drift.Detect(ctx, trustedSnapshot)
		if err != nil {
			return nil, fmt.Errorf("failed to detect drift: %w", err)
		}
		report.Drift = *drift
	}

	// 3. Plugin Health Checks (Doctor Capability)
	var allFindings []Finding
	docPlugins := e.registry.FilterByCapability(types.CapabilityDoctor)
	for _, p := range docPlugins {
		doc := p.(types.Doctor)
		health, err := doc.Health(ctx)
		
		if err != nil {
			report.HealthScore -= 10
			f := Finding{
				Severity: SeverityError,
				Category: "Plugin",
				Plugin:   p.Name(),
				Message:  fmt.Sprintf("Health check failed: %v", err),
			}
			allFindings = append(allFindings, f)
			report.Warnings = append(report.Warnings, f)
			continue
		}

		report.PluginHealth[p.Name()] = health

		for _, check := range health.Checks {
			if check.Status != types.HealthStatusHealthy {
				severity := SeverityWarning
				if check.Status == types.HealthStatusUnhealthy {
					severity = SeverityError
					report.HealthScore -= 10
				} else {
					report.HealthScore -= 5
				}

				var rec *Recommendation
				if check.Fix != "" {
					rec = &Recommendation{Action: check.Fix}
				}

				f := Finding{
					Severity:       severity,
					Category:       "System",
					Plugin:         p.Name(),
					Message:        check.Message,
					Recommendation: rec,
				}

				allFindings = append(allFindings, f)
				if severity == SeverityError || severity == SeverityCritical || severity == SeverityFatal {
					report.CriticalIssues = append(report.CriticalIssues, f)
					report.OverallSeverity = SeverityError
				} else {
					report.Warnings = append(report.Warnings, f)
					if report.OverallSeverity != SeverityError {
						report.OverallSeverity = SeverityWarning
					}
				}
			}
		}
	}

	// 4. Recommendation Engine
	report.Recommendations = e.recommender.Generate(allFindings, &report.Drift)

	if report.HealthScore < 0 {
		report.HealthScore = 0
	}

	report.Duration = time.Since(start)
	return report, nil
}
