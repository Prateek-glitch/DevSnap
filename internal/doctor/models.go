package doctor

import (
	"time"

	"github.com/devsnap-io/devsnap/pkg/types"
)

type Severity string

const (
	SeverityInfo     Severity = "Info"
	SeverityWarning  Severity = "Warning"
	SeverityError    Severity = "Error"
	SeverityCritical Severity = "Critical"
	SeverityFatal    Severity = "Fatal"
)

type Recommendation struct {
	Action string `json:"action"`
	Command string `json:"command,omitempty"`
}

type Finding struct {
	Severity       Severity        `json:"severity"`
	Category       string          `json:"category"`
	Plugin         string          `json:"plugin,omitempty"`
	Message        string          `json:"message"`
	Recommendation *Recommendation `json:"recommendation,omitempty"`
}

type DriftType string

const (
	DriftAdded    DriftType = "Added"
	DriftRemoved  DriftType = "Removed"
	DriftModified DriftType = "Modified" // Version drift, Config drift
)

type DriftItem struct {
	Type     DriftType `json:"type"`
	Category string    `json:"category"` // e.g., "Software", "Configuration", "Plugin"
	Name     string    `json:"name"`
	Details  string    `json:"details"`
}

type DriftSummary struct {
	TotalAdded    int         `json:"total_added"`
	TotalRemoved  int         `json:"total_removed"`
	TotalModified int         `json:"total_modified"`
	Items         []DriftItem `json:"items"`
}

type Report struct {
	HealthScore      int                               `json:"health_score"` // 0-100
	OverallSeverity  Severity                          `json:"overall_severity"`
	Warnings         []Finding                         `json:"warnings"`
	CriticalIssues   []Finding                         `json:"critical_issues"`
	Drift            DriftSummary                      `json:"drift_summary"`
	PluginHealth     map[string]*types.HealthResult    `json:"plugin_health"`
	Recommendations  []Recommendation                  `json:"recommendations"`
	ExecutionMetrics map[string]interface{}            `json:"execution_metrics"`
	Duration         time.Duration                     `json:"duration"`
}
