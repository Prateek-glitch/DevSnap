package diff

import "time"

type ChangeType string

const (
	ChangeAdded       ChangeType = "Added"
	ChangeRemoved     ChangeType = "Removed"
	ChangeModified    ChangeType = "Modified"
	ChangeUnchanged   ChangeType = "Unchanged"
	ChangeUnsupported ChangeType = "Unsupported"
	ChangeUnknown     ChangeType = "Unknown"
)

type DiffSeverity string

const (
	SeverityInfo     DiffSeverity = "Info"
	SeverityMinor    DiffSeverity = "Minor"
	SeverityMajor    DiffSeverity = "Major"
	SeverityCritical DiffSeverity = "Critical"
)

type DiffCategory string

const (
	CategorySoftware    DiffCategory = "Software"
	CategoryConfig      DiffCategory = "Configuration"
	CategoryEnvironment DiffCategory = "Environment"
	CategoryPlugin      DiffCategory = "Plugin"
)

type DiffItem struct {
	Plugin        string       `json:"plugin"`
	Category      DiffCategory `json:"category"`
	PreviousValue any          `json:"previous_value,omitempty"`
	CurrentValue  any          `json:"current_value,omitempty"`
	ChangeType    ChangeType   `json:"change_type"`
	Severity      DiffSeverity `json:"severity"`
	Description   string       `json:"description,omitempty"`
}

type DiffSummary struct {
	TotalAdded     int `json:"total_added"`
	TotalRemoved   int `json:"total_removed"`
	TotalModified  int `json:"total_modified"`
	TotalUnchanged int `json:"total_unchanged"`
}

type DiffReport struct {
	Summary            DiffSummary            `json:"summary"`
	PluginBreakdown    map[string][]DiffItem  `json:"plugin_breakdown"`
	ConfigurationChanges []DiffItem           `json:"configuration_changes"`
	SoftwareChanges    []DiffItem             `json:"software_changes"`
	EnvironmentChanges []DiffItem             `json:"environment_changes"`
	SeverityTotals     map[DiffSeverity]int   `json:"severity_totals"`
	ExecutionMetrics   map[string]any         `json:"execution_metrics"`
	Duration           time.Duration          `json:"duration"`
}
