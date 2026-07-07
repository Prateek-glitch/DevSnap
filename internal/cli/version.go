package cli

import (
	"fmt"

	"github.com/devsnap-io/devsnap/internal/buildinfo"
	"github.com/spf13/cobra"
)

// NewVersionCmd creates the version command.
func NewVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version of DevSnap",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("DevSnap version %s (commit: %s, date: %s)\n",
				buildinfo.Version, buildinfo.Commit, buildinfo.BuildTime)
		},
	}
}
