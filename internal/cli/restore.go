package cli

import (
	"fmt"

	"github.com/devsnap-io/devsnap/internal/engine"
	"github.com/devsnap-io/devsnap/internal/planner"
	"github.com/devsnap-io/devsnap/internal/snapshot"
	"github.com/devsnap-io/devsnap/internal/executor"
	"github.com/spf13/cobra"
)

// NewRestoreCmd creates the restore command.
func NewRestoreCmd() *cobra.Command {
	var dryRun bool
	var yes bool
	var onlyPlugins []string
	var policy string

	cmd := &cobra.Command{
		Use:   "restore [snapshot-id]",
		Short: "Restore workstation state from a snapshot",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			snapshotID := args[0]
			ctx, err := setupContext(cmd)
			if err != nil {
				return err
			}

			snapManager := snapshot.NewManager(ctx.config.SnapshotDir)

			plannerService := planner.New(
				ctx.registry,
				snapManager,
				ctx.platform,
				ctx.logger,
				ctx.config.Capture.MaxConcurrency,
			)

			// Configurable retry strategy could come from config, using FixedRetry for now
			exec := executor.NewExecutor(ctx.registry, &executor.FixedRetry{MaxAttempts: 3, Interval: 0})

			restoreEngine := engine.NewRestoreEngine(
				ctx.registry,
				snapManager,
				ctx.platform,
				ctx.config,
				ctx.logger,
				plannerService,
				exec,
			)

			verbose, _ := cmd.Flags().GetBool("verbose")

			opts := engine.RestoreOptions{
				SnapshotID:  snapshotID,
				DryRun:      dryRun,
				Force:       yes,
				Verbose:     verbose,
				Policy:      executor.ExecutionPolicy(policy),
			}

			_, err = restoreEngine.Execute(cmd.Context(), opts)
			if err != nil {
				return fmt.Errorf("restore failed: %w", err)
			}

			return nil
		},
	}

	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Simulate restore without making changes")
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "Bypass confirmation prompt")
	cmd.Flags().StringVar(&policy, "policy", "FailFast", "Execution policy (FailFast, ContinueOnError, BestEffort)")
	cmd.Flags().StringSliceVarP(&onlyPlugins, "plugin", "p", nil, "Only restore specific plugins (e.g., git,shell)")

	return cmd
}
