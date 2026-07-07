package cli

import (
	"path/filepath"

	"github.com/devsnap-io/devsnap/internal/observability"
	"github.com/spf13/cobra"
)

func NewDiagnoseCmd() *cobra.Command {
	var output string

	cmd := &cobra.Command{
		Use:   "diagnose",
		Short: "Generate a diagnostic bundle for troubleshooting",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, err := setupContext(cmd)
			if err != nil {
				return err
			}

			logDir := filepath.Join(ctx.config.DataDir, "logs")
			diagnoser := observability.NewDiagnoser(
				ctx.registry,
				ctx.config,
				ctx.platform,
				logDir,
			)

			ctx.logger.Step("Generating diagnostic bundle...")
			
			if output == "" {
				output = "devsnap-support-bundle.zip"
			}

			if err := diagnoser.GenerateBundle(cmd.Context(), output); err != nil {
				ctx.logger.Error("Failed to generate bundle: %v", err)
				return err
			}

			ctx.logger.Success("Diagnostic bundle saved to: %s", output)
			return nil
		},
	}

	cmd.Flags().StringVarP(&output, "output", "o", "", "Output path for the diagnostic bundle (e.g., support.zip)")

	return cmd
}
