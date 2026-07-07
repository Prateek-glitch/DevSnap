package cli

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "devsnap",
	Short: "Snapshot and restore your developer workstation",
	Long: `DevSnap captures everything about your developer workstation into a 
portable, human-readable snapshot — and restores it on any compatible machine.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Root flags
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "Enable verbose output")
	rootCmd.PersistentFlags().StringP("config", "c", "", "Config file (default is $HOME/.devsnap/config.yaml)")

	// Add subcommands
	rootCmd.AddCommand(NewCaptureCmd())
	rootCmd.AddCommand(NewRestoreCmd())
	rootCmd.AddCommand(NewDoctorCmd())
	rootCmd.AddCommand(NewPluginsCmd())
	rootCmd.AddCommand(NewVersionCmd())
	rootCmd.AddCommand(NewVerifyCmd())
	rootCmd.AddCommand(NewDiagnoseCmd())
	rootCmd.AddCommand(NewRecoverCmd())
	rootCmd.AddCommand(NewDiffCmd())
	rootCmd.AddCommand(NewServeCmd())
	rootCmd.AddCommand(NewPluginCmd())
}
