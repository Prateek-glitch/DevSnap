package cli

import (
	"encoding/json"
	"fmt"

	"github.com/devsnap-io/devsnap/internal/diff"
	"github.com/devsnap-io/devsnap/internal/doctor"
	"github.com/devsnap-io/devsnap/internal/inspector"
	"github.com/devsnap-io/devsnap/pkg/types"
	"github.com/spf13/cobra"
)

func NewDoctorCmd() *cobra.Command {
	var snapshotID string
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Check system health, plugin prerequisites and drift",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, err := setupContext(cmd)
			if err != nil {
				return err
			}

			// In a full implementation, we'd load the trustedSnapshot from storage using snapshotID.
			// For this phase, we mock a trusted snapshot if the flag is provided to demonstrate the engine.
			var trusted *types.Snapshot
			if snapshotID != "" {
				trusted = &types.Snapshot{
					ID: snapshotID,
					Plugins: []types.PluginEntry{},
				}
			}

			insp := inspector.New(ctx.registry, 4)
			diffEng := diff.NewEngine(ctx.registry, insp)
			doctorEngine := doctor.NewEngine(ctx.registry, insp, diffEng)

			if !jsonOutput {
				ctx.logger.Header("DevSnap Doctor")
				ctx.logger.Info("Running diagnostics...")
			}

			report, err := doctorEngine.Run(cmd.Context(), trusted)
			if err != nil {
				return err
			}

			if jsonOutput {
				data, _ := json.MarshalIndent(report, "", "  ")
				fmt.Println(string(data))
				return nil
			}

			// Console output
			ctx.logger.Blank()
			ctx.logger.Step("Health Score: %d/100", report.HealthScore)
			
			if len(report.Warnings) > 0 {
				ctx.logger.Warn("Warnings: %d", len(report.Warnings))
			}
			if len(report.CriticalIssues) > 0 {
				ctx.logger.Error("Critical Issues: %d", len(report.CriticalIssues))
			}
			if trusted != nil {
				ctx.logger.Info("Drift Detected: +%d/-%d/~%d", report.Drift.TotalAdded, report.Drift.TotalRemoved, report.Drift.TotalModified)
			}

			if len(report.Recommendations) > 0 {
				ctx.logger.Blank()
				ctx.logger.Header("Recommendations")
				for _, rec := range report.Recommendations {
					ctx.logger.Info("- %s", rec.Action)
					if rec.Command != "" {
						ctx.logger.Info("  Run: %s", rec.Command)
					}
				}
			}

			return nil
		},
	}

	cmd.Flags().StringVar(&snapshotID, "snapshot", "", "Compare current state against a trusted snapshot ID")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output results as JSON")

	return cmd
}
