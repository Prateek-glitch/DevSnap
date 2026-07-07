package cli

import (
	"fmt"
	"os"

	"github.com/devsnap-io/devsnap/internal/engine"
	"github.com/devsnap-io/devsnap/internal/snapshot"
	"github.com/devsnap-io/devsnap/internal/validator"
	"github.com/spf13/cobra"
)

// NewVerifyCmd creates the verify command.
func NewVerifyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "verify [snapshot-id]",
		Short: "Verify the integrity and schema of a snapshot",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			snapshotID := args[0]
			ctx, err := setupContext(cmd)
			if err != nil {
				return err
			}

			snapManager := snapshot.NewManager(ctx.config.SnapshotDir)
			val := validator.New()
			verifyService := engine.NewVerifyService(
				snapManager,
				val,
				ctx.logger,
			)

			report, err := verifyService.Execute(cmd.Context(), snapshotID)
			if err != nil {
				return fmt.Errorf("verify failed: %w", err)
			}

			if !report.Valid {
				os.Exit(1)
			}

			return nil
		},
	}

	return cmd
}
