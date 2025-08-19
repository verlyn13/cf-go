package diag

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/verlyn13/cf-go/internal/api"
	"github.com/verlyn13/cf-go/internal/clierr"
	"github.com/verlyn13/cf-go/internal/config"
	"github.com/verlyn13/cf-go/internal/ui"
)

// NewDiagCommand creates the diagnostics command
func NewDiagCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "diag",
		Short: "Diagnostic tools for troubleshooting",
		Long:  "Run diagnostics to troubleshoot API tokens, connections, and configuration",
	}

	// Subcommands
	cmd.AddCommand(newTokenCommand())
	cmd.AddCommand(newConfigCommand())
	cmd.AddCommand(newConnectionCommand())
	cmd.AddCommand(newAccountCommand())

	return cmd
}

// newTokenCommand creates the token diagnostics command
func newTokenCommand() *cobra.Command {
	var verbose bool
	var output string

	cmd := &cobra.Command{
		Use:   "token",
		Short: "Diagnose token issues",
		Long: `Run comprehensive token diagnostics including:
- Token validation
- IP restrictions check
- Zone access verification
- Permission analysis`,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return fmt.Errorf("failed to load config: %w", err)
			}

			if cfg.APIToken == "" {
				ui.PrintError("No API token found")
				fmt.Println("\nToken search paths checked:")
				fmt.Println("  1. Environment: CLOUDFLARE_API_TOKEN")
				fmt.Println("  2. cf-tokens CLI (if available)")
				fmt.Println("  3. Gopass paths:")
				fmt.Println("     - cloudflare/tokens/projects/PROJECT/*")
				fmt.Println("     - cloudflare/<zone>/api-token (legacy, optional)")
				fmt.Println("     - cloudflare/api/token")
				return nil
			}

			client := api.NewClient(cfg)
			if verbose {
				client.SetVerbose(true)
			}

			ui.PrintHeader("Token Diagnostics")
			fmt.Printf("Token: %s...\n", cfg.APIToken[:min(20, len(cfg.APIToken))])
			fmt.Println()

			// Run diagnostics
			diag, err := api.DiagnoseToken(client)
			if err != nil {
				return fmt.Errorf("diagnostics failed: %w", err)
			}

			// Display results
			if output == "json" {
				b, _ := json.MarshalIndent(diag, "", "  ")
				fmt.Println(string(b))
			} else {
				printDiagnostics(diag)
			}

			return nil
		},
	}

	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "Enable verbose output")
	cmd.Flags().StringVarP(&output, "output", "o", "", "Output format (json|text)")
	return cmd
}

// newConfigCommand creates the config diagnostics command
func newConfigCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "config",
		Short: "Show current configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				ui.PrintError(fmt.Sprintf("Failed to load config: %v", err))
				// Show partial config even on error
				cfg = &config.Config{}
			}

			ui.PrintHeader("Configuration Diagnostics")

			fmt.Println("Context Detection:")
			fmt.Printf("  User: %s\n", os.Getenv("USER"))
			fmt.Printf("  Context: %s\n", cfg.Context)
			fmt.Printf("  Project: %s\n", valueOrNone(cfg.Project))
			fmt.Println()

			fmt.Println("Credentials:")
			fmt.Printf("  API Token: %s\n", maskValue(cfg.APIToken, 10))
			fmt.Printf("  Account ID: %s\n", maskValue(cfg.AccountID, 10))
			fmt.Printf("  Zone ID: %s\n", maskValue(cfg.ZoneID, 10))
			fmt.Printf("  Zone: %s\n", valueOrNone(cfg.Zone))
			fmt.Println()

			fmt.Println("Environment Variables:")
			printEnvVar("CLOUDFLARE_API_TOKEN")
			printEnvVar("CLOUDFLARE_ACCOUNT_ID")
			printEnvVar("CLOUDFLARE_ZONE_ID")
			printEnvVar("CF_VERBOSE")
			printEnvVar("CF_DEBUG")
			printEnvVar("CLAUDE_CODE")
			printEnvVar("CI")
			printEnvVar("GITHUB_ACTIONS")

			return nil
		},
	}
}

// newConnectionCommand creates the connection test command
func newConnectionCommand() *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:   "connection",
		Short: "Test API connectivity",
		RunE: func(cmd *cobra.Command, args []string) error {
			type result struct {
				PublicIP        string `json:"public_ip,omitempty"`
				PublicIPError   string `json:"public_ip_error,omitempty"`
				TokenConfigured bool   `json:"token_configured"`
				VerifySuccess   bool   `json:"verify_success,omitempty"`
				VerifyError     string `json:"verify_error,omitempty"`
			}
			r := result{}

			if output != "json" {
				ui.PrintHeader("Connection Diagnostics")
			}

			// Test public IP
			if output != "json" {
				fmt.Print("Getting public IP... ")
			}
			ip, err := api.GetPublicIP()
			if err != nil {
				r.PublicIPError = err.Error()
				if output != "json" {
					ui.PrintError(fmt.Sprintf("Failed: %v", err))
				}
			} else {
				r.PublicIP = ip
				if output != "json" {
					ui.PrintSuccess(ip)
				}
			}

			// Test Cloudflare API endpoint
			if output != "json" {
				fmt.Print("Testing Cloudflare API... ")
			}
			cfg, _ := config.Load()
			if cfg == nil || cfg.APIToken == "" {
				r.TokenConfigured = false
				if output == "json" {
					b, _ := json.MarshalIndent(r, "", "  ")
					fmt.Println(string(b))
					return nil
				}
				ui.PrintWarning("No token configured, skipping API test")
				return nil
			}
			r.TokenConfigured = true

			client := api.NewClient(cfg)
			resp, err := client.DirectRequest("GET", "user/tokens/verify", nil)
			if err != nil {
				r.VerifyError = err.Error()
				if output == "json" {
					b, _ := json.MarshalIndent(r, "", "  ")
					fmt.Println(string(b))
					// Auth/permission or network error exit code hint
					code := 2
					em := strings.ToLower(err.Error())
					if strings.Contains(em, "timeout") || strings.Contains(em, "rate limit") {
						code = 3
					}
					return clierr.New(code, err)
				}
				if strings.Contains(err.Error(), "9109") {
					ui.PrintError("IP restricted")
					if ip != "" {
						fmt.Printf("\nYour IP %s is not authorized for this token.\n", ip)
					}
					fmt.Println("Add your IP at: https://dash.cloudflare.com/profile/api-tokens")
				} else {
					ui.PrintError(fmt.Sprintf("Failed: %v", err))
				}
				return clierr.New(2, err)
			}

			r.VerifySuccess = true
			if output == "json" {
				// include raw verify payload without parsing further
				_ = resp // already implies success
				b, _ := json.MarshalIndent(r, "", "  ")
				fmt.Println(string(b))
			} else {
				ui.PrintSuccess("Connected")
				if resp != nil {
					fmt.Println("\nToken verified successfully")
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&output, "output", "o", "", "Output format (json|text)")
	return cmd
}

// newAccountCommand validates account access using API token or Global API Key
func newAccountCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "account",
		Short: "Validate account access (token or global key)",
		RunE: func(cmd *cobra.Command, args []string) error {
			ui.PrintHeader("Account Diagnostics")

			cfg, err := config.Load()
			if err != nil {
				return err
			}

			fmt.Printf("Configured Account ID: %s\n", valueOrNone(cfg.AccountID))
			if cfg.APIToken != "" {
				fmt.Println("\nTesting with API token...")
				client := api.NewClient(cfg)
				if _, err := client.DirectRequest("GET", "zones?per_page=1", nil); err != nil {
					ui.PrintError(fmt.Sprintf("Token access failed: %v", err))
				} else {
					ui.PrintSuccess("Token can access zones")
				}
			} else {
				ui.PrintWarning("No API token configured")
			}

			if cfg.GlobalAPIKey != "" && cfg.Email != "" {
				fmt.Println("\nTesting with Global API Key...")
				// Force global key by cloning config without token
				cfgGK := *cfg
				cfgGK.APIToken = ""
				clientGK := api.NewClient(&cfgGK)

				// List accounts and verify configured Account ID
				resp, err := clientGK.DirectRequest("GET", "accounts", nil)
				if err != nil {
					ui.PrintError(fmt.Sprintf("Global key access failed: %v", err))
					return nil
				}
				var accounts []struct {
					ID   string `json:"id"`
					Name string `json:"name"`
				}
				if err := json.Unmarshal(resp, &accounts); err != nil {
					ui.PrintError(fmt.Sprintf("Failed to parse accounts: %v", err))
				} else {
					found := false
					for _, a := range accounts {
						if cfg.AccountID != "" && a.ID == cfg.AccountID {
							ui.PrintSuccess(fmt.Sprintf("Found account: %s (%s)", a.Name, a.ID))
							found = true
							break
						}
					}
					if !found {
						if len(accounts) > 0 {
							fmt.Println("Accounts:")
							for _, a := range accounts {
								fmt.Printf("  - %s (%s)\n", a.Name, a.ID)
							}
						}
						if cfg.AccountID != "" {
							ui.PrintWarning("Configured account ID not found in API response")
						}
					}
				}

				// Quick zone probe
				if _, err := clientGK.DirectRequest("GET", "zones?per_page=1", nil); err != nil {
					ui.PrintWarning(fmt.Sprintf("Global key zones probe failed: %v", err))
				} else {
					ui.PrintSuccess("Global key can access zones")
				}
			} else {
				ui.PrintWarning("No Global API Key or email configured")
			}
			return nil
		},
	}
}

// printDiagnostics prints the diagnostic results
func printDiagnostics(diag *api.TokenDiagnostics) {
	if diag.Valid {
		ui.PrintSuccess("Token is valid")
		fmt.Printf("  ID: %s\n", diag.TokenID)
		fmt.Printf("  Status: %s\n", diag.Status)
	} else {
		ui.PrintError("Token validation failed")
		if diag.Error != "" {
			fmt.Printf("  Error: %s\n", diag.Error)
			if diag.ErrorCode > 0 {
				fmt.Printf("  Code: %d\n", diag.ErrorCode)
			}
		}
	}
	fmt.Println()

	fmt.Printf("Current IP: %s\n", valueOrNone(diag.CurrentIP))

	if diag.IPRestricted {
		ui.PrintWarning("Token has IP restrictions")
		fmt.Println("Your IP is not in the allowed list.")
	}
	fmt.Println()

	if len(diag.AccessibleZones) > 0 {
		fmt.Println("Accessible Zones:")
		for _, zone := range diag.AccessibleZones {
			fmt.Printf("  - %s\n", zone)
		}
	} else if diag.ZonesError != "" {
		fmt.Println("Zone Access:")
		ui.PrintError(fmt.Sprintf("Failed: %s", diag.ZonesError))
	} else {
		fmt.Println("Zone Access: No zones accessible")
	}
}

// Helper functions
func valueOrNone(v string) string {
	if v == "" {
		return "none"
	}
	return v
}

func valueOrDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func maskValue(v string, show int) string {
	if v == "" {
		return "not set"
	}
	if len(v) <= show {
		return v + "..."
	}
	return v[:show] + "..."
}

func printEnvVar(name string) {
	value := os.Getenv(name)
	if value != "" {
		if strings.Contains(name, "TOKEN") || strings.Contains(name, "KEY") {
			fmt.Printf("  %s: %s\n", name, maskValue(value, 10))
		} else {
			fmt.Printf("  %s: %s\n", name, value)
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
