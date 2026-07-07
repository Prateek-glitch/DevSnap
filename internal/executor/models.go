package executor

import (
	"context"
	"log/slog"
	"time"

	"github.com/devsnap-io/devsnap/pkg/types"
)

type Metrics struct {
	ExecutionTime   time.Duration
	PluginDurations map[string]time.Duration
	RetryCount      int
	Failures        int
	SkippedSteps    int
	SuccessCount    int
	IsCancelled     bool
}

type ExecutionReport struct {
	ExecutionID    string
	CompletedSteps []string
	FailedSteps    []string
	SkippedSteps   []string
	Warnings       []string
	Metrics        Metrics
	Duration       time.Duration
	Success        bool
}

type ExecutionPolicy string

const (
	PolicyFailFast       ExecutionPolicy = "FailFast"
	PolicyContinueOnError ExecutionPolicy = "ContinueOnError"
	PolicyBestEffort     ExecutionPolicy = "BestEffort"
	PolicyDryRun         ExecutionPolicy = "DryRun"
)

type ExecutionContext struct {
	Context          context.Context
	ExecutionID      string
	PlanID           string
	Reporter         types.ProgressReporter
	Logger           *slog.Logger
	Workspace        string
	Configuration    map[string]string
	DryRun           bool
	Timeout          time.Duration
	RollbackEnabled  bool
	Policy           ExecutionPolicy
}

type StepAction func(ctx context.Context, plugin types.Plugin) error

type ActionHook struct {
	Description string
	Action      func(ctx context.Context) error
}
