package cli

import (
	"fmt"

	"github.com/devsnap-io/devsnap/sdk/loader"
	"github.com/devsnap-io/devsnap/sdk/manifest"
	"github.com/devsnap-io/devsnap/sdk/pkg"
	"github.com/devsnap-io/devsnap/sdk/scaffold"
	"github.com/devsnap-io/devsnap/sdk/validator"
	"github.com/spf13/cobra"
)

func NewPluginCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "plugin",
		Short: "Manage third-party DevSnap plugins",
	}

	cmd.AddCommand(newPluginInitCmd())
	cmd.AddCommand(newPluginValidateCmd())
	cmd.AddCommand(newPluginPackageCmd())
	cmd.AddCommand(newPluginListCmd())
	cmd.AddCommand(newPluginInspectCmd())

	return cmd
}

func newPluginInitCmd() *cobra.Command {
	var dest, name, id string
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Generate a new DevSnap plugin project",
		RunE: func(cmd *cobra.Command, args []string) error {
			gen := scaffold.New()
			if err := gen.Generate(dest, name, id); err != nil {
				return err
			}
			fmt.Printf("Plugin %s generated at %s\n", name, dest)
			return nil
		},
	}
	cmd.Flags().StringVar(&dest, "dest", "./myplugin", "Destination directory")
	cmd.Flags().StringVar(&name, "name", "MyPlugin", "Plugin name")
	cmd.Flags().StringVar(&id, "id", "com.example.myplugin", "Plugin ID")
	return cmd
}

func newPluginValidateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "validate [path-to-manifest]",
		Short: "Validate a plugin manifest",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			m, err := manifest.Load(args[0])
			if err != nil {
				return fmt.Errorf("failed to load manifest: %w", err)
			}
			val := validator.New()
			if err := val.ValidateManifest(m); err != nil {
				return fmt.Errorf("validation failed: %w", err)
			}
			fmt.Println("Manifest is valid!")
			return nil
		},
	}
}

func newPluginPackageCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "package [source-dir] [output-file]",
		Short: "Package a plugin into a distributable archive",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			packager := pkg.New()
			if err := packager.Package(args[0], args[1]); err != nil {
				return err
			}
			fmt.Printf("Plugin packaged successfully: %s\n", args[1])
			return nil
		},
	}
}

func newPluginListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list [dir]",
		Short: "List discovered plugins in a directory",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			l := loader.New([]string{args[0]})
			plugins, err := l.Discover()
			if err != nil {
				return err
			}
			for _, p := range plugins {
				fmt.Printf("Found plugin: %s (Version: %s)\n", p.Manifest.Name, p.Manifest.Version)
			}
			return nil
		},
	}
}

func newPluginInspectCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "inspect [path-to-manifest]",
		Short: "Inspect a plugin manifest",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			m, err := manifest.Load(args[0])
			if err != nil {
				return err
			}
			fmt.Printf("Plugin: %s (%s)\n", m.Name, m.ID)
			fmt.Printf("Version: %s\n", m.Version)
			fmt.Printf("Author: %s\n", m.Author)
			fmt.Printf("Capabilities: %v\n", m.Capabilities)
			return nil
		},
	}
}
