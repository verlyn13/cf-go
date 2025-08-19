package project

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/verlyn13/cf-go/internal/config"
	"github.com/verlyn13/cf-go/internal/ui"
)

// NewProjectCommand creates the project management command
func NewProjectCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "project",
		Short: "Manage project configuration",
		Long:  "Manage Cloudflare project configuration and settings",
	}

	// Subcommands
	cmd.AddCommand(newInfoCommand())
	cmd.AddCommand(newInitCommand())

	return cmd
}

// newInfoCommand creates the project info command
func newInfoCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "info",
		Short: "Show project context and configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				// Show partial info even if config fails
				ui.PrintProjectInfo("", "unknown", false)
				return err
			}

			ui.PrintProjectInfo(cfg.Project, cfg.Context, cfg.APIToken != "")

			if cfg.ZoneID != "" {
				fmt.Printf("  Zone ID: %s...\n", cfg.ZoneID[:10])
			}

			return nil
		},
	}
}

// newInitCommand creates the project init command
func newInitCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "init [name]",
		Short: "Initialize Cloudflare project configuration",
		Long: `Initialize a Cloudflare project configuration in the current directory.
This creates a .cloudflare file with project-specific settings.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			projectName := ""
			if len(args) > 0 {
				projectName = args[0]
			} else {
				// Use current directory name
				cwd, err := os.Getwd()
				if err != nil {
					return err
				}
				projectName = filepath.Base(cwd)
			}

			ui.PrintInfo(fmt.Sprintf("Initializing Cloudflare for project: %s", projectName))

			// Create .cloudflare config file
			configContent := fmt.Sprintf(`# Cloudflare project configuration
PROJECT_NAME=%s
# Set your primary zone for this project (e.g., example.com)
ZONE=

# Credentials stored in gopass at:
# Per-project token (optional):
#   cloudflare/tokens/projects/%s/terraform
# Global account ID:
#   cloudflare/account/id
# Per-zone IDs (recommended):
#   cloudflare/zones/<zone-with-dashes>/zone-id
`, projectName, projectName)

			configPath := ".cloudflare"
			if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
				return fmt.Errorf("failed to create config file: %w", err)
			}

			ui.PrintSuccess("Created .cloudflare config")
			fmt.Println("\nStore project-specific credentials with:")
			fmt.Printf("  gopass insert cloudflare/%s/api-token\n", projectName)

			return nil
		},
	}
}
