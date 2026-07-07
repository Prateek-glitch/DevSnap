package doctor

import (
	"context"

	"github.com/devsnap-io/devsnap/internal/diff"
	"github.com/devsnap-io/devsnap/pkg/types"
)

type DriftDetectionEngine struct {
	differ *diff.Engine
}

func NewDriftDetectionEngine(differ *diff.Engine) *DriftDetectionEngine {
	return &DriftDetectionEngine{
		differ: differ,
	}
}

func (d *DriftDetectionEngine) Detect(ctx context.Context, snapshot *types.Snapshot) (*DriftSummary, error) {
	report, err := d.differ.CompareCurrent(ctx, snapshot)
	if err != nil {
		return nil, err
	}

	summary := &DriftSummary{
		TotalAdded:    report.Summary.TotalAdded,
		TotalRemoved:  report.Summary.TotalRemoved,
		TotalModified: report.Summary.TotalModified,
	}

	for _, list := range report.PluginBreakdown {
		for _, item := range list {
			var dt DriftType
			switch item.ChangeType {
			case diff.ChangeAdded:
				dt = DriftAdded
			case diff.ChangeRemoved:
				dt = DriftRemoved
			case diff.ChangeModified:
				dt = DriftModified
			default:
				continue
			}

			summary.Items = append(summary.Items, DriftItem{
				Type:     dt,
				Category: string(item.Category),
				Name:     item.Plugin,
				Details:  item.Description,
			})
		}
	}

	return summary, nil
}
