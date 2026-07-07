package cli

import (
	"fmt"
	"os"

	"github.com/devsnap-io/devsnap/internal/config"
	"github.com/devsnap-io/devsnap/internal/platform"
	"github.com/devsnap-io/devsnap/internal/plugin"
	"github.com/devsnap-io/devsnap/internal/ui"
	"github.com/devsnap-io/devsnap/plugins"
	"github.com/spf13/cobra"
)

type cliContext struct {
	logger   *ui.Logger
	config   *config.Config
	platform *platform.Info
	registry *plugin.Registry
}

// setupContext initializes the common dependencies for CLI commands.
func setupContext(cmd *cobra.Command) (*cliContext, error) {
	verbose, _ := cmd.Flags().GetBool("verbose")

	logger := ui.NewLogger(os.Stdout, verbose)

	plat, err := platform.Detect()
	if err != nil {
		return nil, fmt.Errorf("detecting platform: %w", err)
	}

	cfg, err := config.Load(plat.HomeDir)
	if err != nil {
		logger.Warn("Failed to load config, using defaults: %v", err)
		cfg = config.Default(plat.HomeDir)
	}
	if err := cfg.EnsureDirectories(); err != nil {
		return nil, fmt.Errorf("creating directories: %w", err)
	}

	reg := plugins.BuildRegistry()

	return &cliContext{
		logger:   logger,
		config:   cfg,
		platform: plat,
		registry: reg,
	}, nil
}
