package cli

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/devsnap-io/devsnap/internal/plugin"
	"github.com/devsnap-io/devsnap/pkg/types"
	"github.com/spf13/cobra"
)

// NewPluginsCmd creates the plugins command.
func NewPluginsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "plugins",
		Short: "List registered plugins and their capabilities",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx, err := setupContext(cmd)
			if err != nil {
				return err
			}

			// Format with tabwriter
			w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
			fmt.Fprintln(w, "PLUGIN\tVERSION\tCAPTURE\tRESTORE\tDOCTOR\tVERIFY\tDIFF")
			fmt.Fprintln(w, "------\t-------\t-------\t-------\t------\t------\t----")

			for _, p := range ctx.registry.All() {
				meta := p.Metadata()
				name := p.Name()

				hasCapture := "✗"
				if plugin.SupportsCapability(p, types.CapabilityCapture) {
					hasCapture = "✓"
				}

				hasRestore := "✗"
				if plugin.SupportsCapability(p, types.CapabilityRestore) {
					hasRestore = "✓"
				}

				hasDoctor := "✗"
				if plugin.SupportsCapability(p, types.CapabilityDoctor) {
					hasDoctor = "✓"
				}

				hasVerify := "✗"
				if plugin.SupportsCapability(p, types.CapabilityVerify) {
					hasVerify = "✓"
				}

				hasDiff := "✗"
				if plugin.SupportsCapability(p, types.CapabilityDiff) {
					hasDiff = "✓"
				}

				fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", name, meta.Version, hasCapture, hasRestore, hasDoctor, hasVerify, hasDiff)
			}
			w.Flush()
			return nil
		},
	}

	return cmd
}
