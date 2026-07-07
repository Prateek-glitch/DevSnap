package cli

import (
	"encoding/json"
	"fmt"

	"github.com/devsnap-io/devsnap/internal/diff"
	"github.com/devsnap-io/devsnap/internal/inspector"
	"github.com/devsnap-io/devsnap/internal/snapshot"
	"github.com/spf13/cobra"
)

func NewDiffCmd() *cobra.Command {
	var current bool
	var jsonOutput bool
	var pluginFilter string
	var summaryOnly bool
	var severityFilter string

	cmd := &cobra.Command{
		Use:   "diff [snapshotA] [snapshotB]",
		Short: "Compare two snapshots or a snapshot with the current machine",
		Args: func(cmd *cobra.Command, args []string) error {
			if current {
				if len(args) != 1 {
					return fmt.Errorf("requires exactly 1 argument (snapshotA) when using --current")
				}
				return nil
			}
			if len(args) != 2 {
				return fmt.Errorf("requires exactly 2 arguments (snapshotA snapshotB)")
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, err := setupContext(cmd)
			if err != nil {
				return err
			}

			snapManager := snapshot.NewManager(ctx.config.SnapshotDir)

			// Load Snapshot A
			snapA, _, err := snapManager.Load(cmd.Context(), args[0])
			if err != nil {
				return fmt.Errorf("loading snapshot A: %w", err)
			}

			insp := inspector.New(ctx.registry, ctx.config.Capture.MaxConcurrency)
			diffEngine := diff.NewEngine(ctx.registry, insp)

			var report *diff.DiffReport

			if current {
				if !jsonOutput {
					ctx.logger.Info("Comparing Snapshot %s against Current Machine...", args[0])
				}
				report, err = diffEngine.CompareCurrent(cmd.Context(), snapA)
			} else {
				if !jsonOutput {
					ctx.logger.Info("Comparing Snapshot %s against Snapshot %s...", args[0], args[1])
				}
				snapB, _, loadErr := snapManager.Load(cmd.Context(), args[1])
				if loadErr != nil {
					return fmt.Errorf("loading snapshot B: %w", loadErr)
				}
				report, err = diffEngine.CompareSnapshots(cmd.Context(), snapA, snapB)
			}

			if err != nil {
				return err
			}

			// Format Output
			if jsonOutput {
				data, _ := json.MarshalIndent(report, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			// Console Output
			ctx.logger.Blank()
			ctx.logger.Header("Diff Summary")
			ctx.logger.Info("Added:    %d", report.Summary.TotalAdded)
			ctx.logger.Info("Removed:  %d", report.Summary.TotalRemoved)
			ctx.logger.Info("Modified: %d", report.Summary.TotalModified)
			
			if summaryOnly {
				return nil
			}

			ctx.logger.Blank()
			for pluginName, items := range report.PluginBreakdown {
				if pluginFilter != "" && pluginName != pluginFilter {
					continue
				}

				hasChanges := false
				for _, item := range items {
					if severityFilter != "" && string(item.Severity) != severityFilter {
						continue
					}
					if item.ChangeType != diff.ChangeUnchanged {
						hasChanges = true
						break
					}
				}

				if !hasChanges {
					continue
				}

				ctx.logger.Header("Plugin: %s", pluginName)
				for _, item := range items {
					if severityFilter != "" && string(item.Severity) != severityFilter {
						continue
					}
					if item.ChangeType == diff.ChangeUnchanged {
						continue
					}
					
					var valStr string
					if item.ChangeType == diff.ChangeModified {
						valStr = fmt.Sprintf("%v -> %v", item.PreviousValue, item.CurrentValue)
					} else if item.ChangeType == diff.ChangeRemoved {
						valStr = fmt.Sprintf("%v", item.PreviousValue)
					} else if item.ChangeType == diff.ChangeAdded {
						valStr = fmt.Sprintf("%v", item.CurrentValue)
					}
					
					ctx.logger.Info("[%s] [%s] %s %s: %s", item.Severity, item.ChangeType, item.Category, item.Description, valStr)
				}
				ctx.logger.Blank()
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&current, "current", false, "Compare against the current machine")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output results as JSON")
	cmd.Flags().StringVarP(&pluginFilter, "plugin", "p", "", "Filter differences by plugin name")
	cmd.Flags().BoolVar(&summaryOnly, "summary-only", false, "Only show the summary")
	cmd.Flags().StringVarP(&severityFilter, "severity", "s", "", "Filter differences by severity (Info, Minor, Major, Critical)")

	return cmd
}
