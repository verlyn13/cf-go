package main

import (
	"errors"
	"fmt"
	"os"

	"encoding/json"
	"github.com/spf13/cobra"
	"github.com/verlyn13/cf-go/internal/api"
	"github.com/verlyn13/cf-go/internal/clierr"
	"github.com/verlyn13/cf-go/internal/config"
	"github.com/verlyn13/cf-go/internal/diag"
	"github.com/verlyn13/cf-go/internal/dns"
	"github.com/verlyn13/cf-go/internal/project"
	"github.com/verlyn13/cf-go/internal/sync"
	"github.com/verlyn13/cf-go/internal/tokens"
	"github.com/verlyn13/cf-go/internal/ui"
	"strings"
)

var (
	version = "0.1.0"
	verbose bool
	debug   bool

	rootCmd = &cobra.Command{
		Use:   "cf",
		Short: "Cloudflare CLI - Project and context aware",
		Long: `Cloudflare CLI with integrated token management, project detection,
and context awareness. Integrates with gopass for secrets and ds for
repository management.

Environment Variables:
  CF_VERBOSE=1  Enable verbose output
  CF_DEBUG=1    Enable debug output (includes request/response details)`,
		Version: version,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			// Set environment variables based on flags
			if verbose {
				os.Setenv("CF_VERBOSE", "1")
			}
			if debug {
				os.Setenv("CF_DEBUG", "1")
				os.Setenv("CF_VERBOSE", "1") // Debug implies verbose
			}
		},
	}
)

func init() {
	// Global flags
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")
	rootCmd.PersistentFlags().BoolVarP(&debug, "debug", "d", false, "Enable debug output (includes requests/responses)")

	// DNS commands
	rootCmd.AddCommand(dns.NewDNSCommand())

	// Zone commands
	rootCmd.AddCommand(NewZoneCommand())

	// Project commands
	rootCmd.AddCommand(project.NewProjectCommand())

	// Token commands
	rootCmd.AddCommand(tokens.NewTokensCommand())

	// Sync commands
	rootCmd.AddCommand(sync.NewSyncCommand())

	// Diagnostics commands
	rootCmd.AddCommand(diag.NewDiagCommand())

	// Quick commands
	rootCmd.AddCommand(NewIPCommand())
	rootCmd.AddCommand(NewNSCommand())

	// API command for direct calls
	rootCmd.AddCommand(api.NewAPICommand())

	// Workers command
	rootCmd.AddCommand(NewWorkersCommand())
}

func exitCodeForError(err error) int {
	msg := fmt.Sprintf("%v", err)
	if containsAnyFold(msg, []string{"authentication error", "unauthorized", "forbidden", "9109"}) {
		return 2
	}
	if containsAnyFold(msg, []string{"timeout", "temporarily unavailable", "rate limit", "try again"}) {
		return 3
	}
	if containsAnyFold(msg, []string{"not found", "record not found", "resource not found"}) {
		return 4
	}
	return 1
}

func containsAnyFold(s string, subs []string) bool {
	for _, sub := range subs {
		if strings.Contains(strings.ToLower(s), strings.ToLower(sub)) {
			return true
		}
	}
	return false
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		var ce *clierr.Error
		if errors.As(err, &ce) {
			fmt.Fprintln(os.Stderr, ce.Error())
			os.Exit(ce.Code)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// NewZoneCommand returns the zone info command
func NewZoneCommand() *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "zone",
		Short: "Show zone information",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return clierr.New(1, err)
			}

			client := api.NewClient(cfg)
			zone, err := client.GetZone()
			if err != nil {
				code := exitCodeForError(err)
				return clierr.New(code, err)
			}

			if output == "json" {
				b, _ := json.MarshalIndent(zone, "", "  ")
				fmt.Println(string(b))
			} else {
				ui.PrintZoneInfo(zone)
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&output, "output", "o", "", "Output format (json|text)")
	return cmd
}

// NewIPCommand returns the IP check command
func NewIPCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "ip",
		Short: "Show current public IP",
		RunE: func(cmd *cobra.Command, args []string) error {
			ip, err := api.GetPublicIP()
			if err != nil {
				return err
			}
			fmt.Println(ip)
			return nil
		},
	}
}

// NewNSCommand returns the nameservers command
func NewNSCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "ns",
		Aliases: []string{"nameservers"},
		Short:   "Show nameservers for the zone",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			client := api.NewClient(cfg)
			zone, err := client.GetZone()
			if err != nil {
				return err
			}

			ui.PrintNameservers(zone)
			return nil
		},
	}
	return cmd
}

// NewWorkersCommand returns the workers management command
func NewWorkersCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "workers",
		Aliases: []string{"worker"},
		Short:   "Manage Cloudflare Workers",
	}

	// Subcommands
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List all workers",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			client := api.NewClient(cfg)
			workers, err := client.ListWorkers()
			if err != nil {
				return err
			}

			ui.PrintWorkers(workers)
			return nil
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "deploy",
		Short: "Deploy worker from current project",
		RunE: func(cmd *cobra.Command, args []string) error {
			return fmt.Errorf("deploy command requires wrangler.toml in current directory")
		},
	})

	return cmd
}
