package plugins

import (
	"os"

	"github.com/devsnap-io/devsnap/internal/plugin"
	"github.com/devsnap-io/devsnap/plugins/apt"
	"github.com/devsnap-io/devsnap/plugins/env"
	"github.com/devsnap-io/devsnap/plugins/git"
	"github.com/devsnap-io/devsnap/plugins/shell"
	"github.com/devsnap-io/devsnap/plugins/sysinfo"
	"github.com/devsnap-io/devsnap/plugins/vscode"
)

// BuildRegistry creates and returns a registry populated with all built-in plugins.
func BuildRegistry() *plugin.Registry {
	reg := plugin.NewRegistry()

	homeDir, err := os.UserHomeDir()
	if err != nil {
		// Fallback if home dir cannot be found, though highly unlikely
		homeDir = "/"
	}

	// Register built-in plugins
	reg.MustRegister(sysinfo.New())
	reg.MustRegister(git.New(homeDir))
	reg.MustRegister(shell.New(homeDir))
	reg.MustRegister(env.New(nil))
	reg.MustRegister(apt.New())
	reg.MustRegister(vscode.New())

	return reg
}
