package cli

import (
	"fmt"
	"os"

	"github.com/devsnap-io/devsnap/internal/engine"
	"github.com/devsnap-io/devsnap/internal/snapshot"
	"github.com/spf13/cobra"
)

// NewCaptureCmd creates the capture command.
func NewCaptureCmd() *cobra.Command {
	var tags []string
	var notes string
	var onlyPlugins []string

	cmd := &cobra.Command{
		Use:   "capture",
		Short: "Capture the current workstation state into a snapshot",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, err := setupContext(cmd)
			if err != nil {
				return err
			}

			snapManager := snapshot.NewManager(ctx.config.SnapshotDir)
			captureService := engine.NewCaptureService(
				ctx.registry,
				snapManager,
				ctx.platform,
				ctx.config,
				ctx.logger,
			)

			verbose, _ := cmd.Flags().GetBool("verbose")

			opts := engine.CaptureOptions{
				Tags:        tags,
				Notes:       notes,
				OnlyPlugins: onlyPlugins,
				Verbose:     verbose,
			}

			report, err := captureService.Execute(cmd.Context(), opts)
			if err != nil {
				return fmt.Errorf("capture failed: %w", err)
			}

			if report.ExitStatus != 0 {
				os.Exit(report.ExitStatus)
			}

			return nil
		},
	}

	cmd.Flags().StringSliceVarP(&tags, "tag", "t", nil, "Add tags to the snapshot")
	cmd.Flags().StringVarP(&notes, "notes", "n", "", "Add notes to the snapshot")
	cmd.Flags().StringSliceVarP(&onlyPlugins, "plugin", "p", nil, "Only capture specific plugins (e.g., git,shell)")

	return cmd
}
