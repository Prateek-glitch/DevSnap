package diff

import (
	"context"
	"fmt"
	"time"

	"github.com/devsnap-io/devsnap/internal/inspector"
	"github.com/devsnap-io/devsnap/internal/plugin"
	"github.com/devsnap-io/devsnap/pkg/types"
)

// Engine compares two environments and produces a structured DiffReport.
type Engine struct {
	registry  *plugin.Registry
	inspector *inspector.MachineInspector
}

// NewEngine creates a DiffEngine.
func NewEngine(registry *plugin.Registry, insp *inspector.MachineInspector) *Engine {
	return &Engine{
		registry:  registry,
		inspector: insp,
	}
}

// CompareSnapshots diffs Snapshot A against Snapshot B.
func (e *Engine) CompareSnapshots(ctx context.Context, source *types.Snapshot, target *types.Snapshot) (*DiffReport, error) {
	// Reconstruct map[string]*types.CaptureResult for target
	targetMap := make(map[string]*types.CaptureResult)
	for _, entry := range target.Plugins {
		// Mock CaptureResult from entry for demonstration
		targetMap[entry.Name] = &types.CaptureResult{
			PluginName: entry.Name,
			Data:       make(map[string]any),
		}
	}
	return e.compare(ctx, source, targetMap)
}

// CompareCurrent diffs Snapshot A against the live workstation.
func (e *Engine) CompareCurrent(ctx context.Context, source *types.Snapshot) (*DiffReport, error) {
	plugins := e.registry.All()
	// Mock platformOS
	targetMap, err := e.inspector.Inspect(ctx, "linux", plugins)
	if err != nil {
		return nil, fmt.Errorf("failed to inspect current machine: %w", err)
	}
	return e.compare(ctx, source, targetMap)
}

func (e *Engine) compare(ctx context.Context, source *types.Snapshot, targetMap map[string]*types.CaptureResult) (*DiffReport, error) {
	start := time.Now()
	
	report := &DiffReport{
		PluginBreakdown:    make(map[string][]DiffItem),
		SeverityTotals:     make(map[DiffSeverity]int),
		ExecutionMetrics:   make(map[string]any),
	}

	sourceMap := make(map[string]*types.CaptureResult)
	for _, p := range source.Plugins {
		sourceMap[p.Name] = &types.CaptureResult{
			PluginName: p.Name,
			Data:       make(map[string]any),
		}
	}

	// Find removed/modified plugins
	for name, sourceRes := range sourceMap {
		targetRes, exists := targetMap[name]
		if !exists {
			item := DiffItem{
				Plugin:      name,
				Category:    CategoryPlugin,
				ChangeType:  ChangeRemoved,
				Severity:    SeverityMajor,
				Description: "Plugin is missing in target environment",
			}
			e.addItem(report, item)
			continue
		}

		// Both exist. Ask the plugin if it implements Differ
		p, err := e.registry.Get(name)
		if err == nil {
			if differ, ok := p.(types.Differ); ok {
				diffRes, diffErr := differ.Diff(ctx, sourceRes, targetRes)
				if diffErr == nil && diffRes != nil {
					for _, d := range diffRes.Differences {
						ct := ChangeUnknown
						switch d.ChangeType {
						case "Added": ct = ChangeAdded
						case "Removed": ct = ChangeRemoved
						case "Modified": ct = ChangeModified
						}
						
						item := DiffItem{
							Plugin:        name,
							Category:      CategorySoftware,
							PreviousValue: d.Previous,
							CurrentValue:  d.Current,
							ChangeType:    ct,
							Severity:      SeverityMinor,
							Description:   fmt.Sprintf("%s changed", d.Name),
						}
						e.addItem(report, item)
					}
					if len(diffRes.Differences) == 0 {
						e.addItem(report, DiffItem{Plugin: name, Category: CategoryPlugin, ChangeType: ChangeUnchanged, Severity: SeverityInfo})
					}
					continue
				}
			}
		}
		
		// Fallback generic diff: compare Data maps
		diffItems := e.genericDiff(name, sourceRes.Data, targetRes.Data)
		if len(diffItems) == 0 {
			e.addItem(report, DiffItem{Plugin: name, Category: CategoryPlugin, ChangeType: ChangeUnchanged, Severity: SeverityInfo})
		} else {
			for _, item := range diffItems {
				e.addItem(report, item)
			}
		}
	}

	// Find added plugins
	for name := range targetMap {
		if _, exists := sourceMap[name]; !exists {
			item := DiffItem{
				Plugin:      name,
				Category:    CategoryPlugin,
				ChangeType:  ChangeAdded,
				Severity:    SeverityMinor,
				Description: "Plugin found in target but not in source",
			}
			e.addItem(report, item)
		}
	}

	report.Duration = time.Since(start)
	return report, nil
}

func (e *Engine) addItem(r *DiffReport, item DiffItem) {
	r.PluginBreakdown[item.Plugin] = append(r.PluginBreakdown[item.Plugin], item)
	r.SeverityTotals[item.Severity]++
	
	switch item.ChangeType {
	case ChangeAdded:
		r.Summary.TotalAdded++
	case ChangeRemoved:
		r.Summary.TotalRemoved++
	case ChangeModified:
		r.Summary.TotalModified++
	case ChangeUnchanged:
		r.Summary.TotalUnchanged++
	}

	switch item.Category {
	case CategoryConfig:
		r.ConfigurationChanges = append(r.ConfigurationChanges, item)
	case CategoryEnvironment:
		r.EnvironmentChanges = append(r.EnvironmentChanges, item)
	default:
		r.SoftwareChanges = append(r.SoftwareChanges, item)
	}
}

// genericDiff compares two maps and generates DiffItems for differences.
func (e *Engine) genericDiff(pluginName string, source, target map[string]any) []DiffItem {
	var items []DiffItem

	// Check for removed or modified
	for k, srcVal := range source {
		tgtVal, exists := target[k]
		if !exists {
			items = append(items, DiffItem{
				Plugin:        pluginName,
				Category:      CategorySoftware, // default fallback category
				PreviousValue: srcVal,
				ChangeType:    ChangeRemoved,
				Severity:      SeverityMinor,
				Description:   fmt.Sprintf("Property %q removed", k),
			})
			continue
		}

		if fmt.Sprintf("%v", srcVal) != fmt.Sprintf("%v", tgtVal) {
			items = append(items, DiffItem{
				Plugin:        pluginName,
				Category:      CategorySoftware,
				PreviousValue: srcVal,
				CurrentValue:  tgtVal,
				ChangeType:    ChangeModified,
				Severity:      SeverityMinor,
				Description:   fmt.Sprintf("Property %q modified", k),
			})
		}
	}

	// Check for added
	for k, tgtVal := range target {
		if _, exists := source[k]; !exists {
			items = append(items, DiffItem{
				Plugin:       pluginName,
				Category:     CategorySoftware,
				CurrentValue: tgtVal,
				ChangeType:   ChangeAdded,
				Severity:     SeverityMinor,
				Description:  fmt.Sprintf("Property %q added", k),
			})
		}
	}

	return items
}
