package tokens

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
	"github.com/verlyn13/cf-go/internal/api"
	"github.com/verlyn13/cf-go/internal/config"
	"github.com/verlyn13/cf-go/internal/ui"
)

// NewTokensCommand creates the tokens management command
func NewTokensCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "tokens",
		Aliases: []string{"token"},
		Short:   "Manage Cloudflare API tokens",
		Long:    "Manage Cloudflare API tokens using the cf-tokens CLI tool",
		RunE: func(cmd *cobra.Command, args []string) error {
			// Default to list if no subcommand
			return runCFTokens("list")
		},
	}

	// Subcommands that proxy to cf-tokens
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List all configured tokens",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCFTokens("list")
		},
	})

	// Terraform helper: print required scopes and TFC steps
	cmd.AddCommand(newTerraformHelperCommand())

	// Bootstrap: create Terraform token using Global API Key and store to gopass
	cmd.AddCommand(newBootstrapTerraformCommand())

	cmd.AddCommand(&cobra.Command{
		Use:   "create <scope> <name> [project]",
		Short: "Create a new token",
		Args:  cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCFTokens(append([]string{"create"}, args...)...)
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "test <path>",
		Short: "Test a token",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runCFTokens("test", args[0])
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "rotate <path>|terraform [project]",
		Short: "Rotate a token (path or terraform project)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Convenience: cf tokens rotate terraform <project>
			if args[0] == "terraform" {
				project := ""
				if len(args) > 1 {
					project = args[1]
				}
				if project == "" {
					if cfg, err := config.Load(); err == nil {
						project = cfg.Project
					}
				}
				if project == "" {
					return fmt.Errorf("project name required (usage: cf tokens rotate terraform <project>)")
				}
				path := fmt.Sprintf("cloudflare/tokens/projects/%s/terraform", project)
				if err := runCFTokens("rotate", path); err != nil {
					return err
				}
				// Print TFC update checklist
				fmt.Println("\nTerraform Cloud Update Checklist:")
				fmt.Println("1) Copy the new token from gopass:")
				fmt.Printf("   gopass show -o %s\n", path)
				fmt.Println("2) Update TFC workspace variable (Sensitive) CLOUDFLARE_API_TOKEN")
				fmt.Println("3) Re-run the plan/apply")
				fmt.Println("4) If IP-restricted, ensure agent egress IP is allowlisted")
				return nil
			}
			// Default path mode
			return runCFTokens("rotate", args[0])
		},
	})

	cmd.AddCommand(newSelectCommand())

	return cmd
}

func newSelectCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "select <operation> [project]",
		Short: "Select appropriate token for operation",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			op := args[0]
			project := ""
			if len(args) > 1 {
				project = args[1]
			}

			if op == "terraform" {
				// Resolve from gopass and print export for local Terraform runs
				if project == "" {
					if cfg, err := config.Load(); err == nil {
						project = cfg.Project
					}
				}
				if project == "" {
					return fmt.Errorf("project name required (usage: cf tokens select terraform <project>)")
				}
				path := fmt.Sprintf("cloudflare/tokens/projects/%s/terraform", project)
				token, err := gopassShow(path)
				if err != nil || token == "" {
					ui.PrintWarning("Token not found in gopass; falling back to cf-tokens CLI")
					return runCFTokens(append([]string{"select"}, args...)...)
				}
				// Print export line for shell eval
				fmt.Printf("export CLOUDFLARE_API_TOKEN=%s\n", token)
				return nil
			}
			// Default: delegate to cf-tokens
			return runCFTokens(append([]string{"select"}, args...)...)
		},
	}
}

func gopassShow(path string) (string, error) {
	out, err := exec.Command("gopass", "show", "-o", path).Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func newTerraformHelperCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "terraform [project]",
		Short: "Print Terraform token scopes and TFC steps",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			project := ""
			if len(args) > 0 {
				project = args[0]
			}
			cfg, _ := config.Load()
			if project == "" {
				project = cfg.Project
			}

			fmt.Println("Terraform Token Guidance")
			if project != "" {
				fmt.Printf("Project: %s\n", project)
				fmt.Printf("gopass path (recommended): cloudflare/tokens/projects/%s/terraform\n", project)
			}

			fmt.Println("\nResources:")
			fmt.Println("- Account: your Cloudflare account (specific account, not All)")
			fmt.Println("- Zones: All zones in account (if Terraform creates zones) or specific zones")

			fmt.Println("\nPermissions:")
			fmt.Println("- Zone: DNS — Edit")
			fmt.Println("- Zone: Zone Settings — Edit")
			fmt.Println("- Zone: Page Rules — Edit (if used)")
			fmt.Println("- Zone: Rulesets — Edit (rate limiting/WAF)")
			fmt.Println("- Zone: Zone — Read")
			fmt.Println("- Account: Workers KV Storage — Edit")
			fmt.Println("- Account: Workers D1 Databases — Edit")
			fmt.Println("- Account: Workers Scripts — Read (or Edit if deploying)")
			fmt.Println("- Account: Zones — Edit (required to create zones)")

			fmt.Println("\nTerraform Cloud Workspace Variables:")
			fmt.Println("- CLOUDFLARE_API_TOKEN (Sensitive)")
			fmt.Println("- CLOUDFLARE_ACCOUNT_ID")
			fmt.Println("- (optional) CLOUDFLARE_ZONE_ID")

			fmt.Println("\nIP Allowlist (9109 errors):")
			fmt.Println("- If the token is IP-restricted, allowlist the agent egress IP:")
			fmt.Println("  On agent host: curl -s https://ipv4.icanhazip.com")

			fmt.Println("\nChecklist:")
			fmt.Println("1) Create API Token in Cloudflare Dashboard with the above permissions")
			fmt.Println("2) Store it in gopass:")
			if project != "" {
				fmt.Printf("   gopass insert -m cloudflare/tokens/projects/%s/terraform\n", project)
			} else {
				fmt.Println("   gopass insert -m cloudflare/tokens/projects/<project>/terraform")
			}
			fmt.Println("3) Add the token as TFC workspace variable CLOUDFLARE_API_TOKEN (Sensitive)")
			fmt.Println("4) Set CLOUDFLARE_ACCOUNT_ID in TFC (and CLOUDFLARE_ZONE_ID if needed)")
			fmt.Println("5) If token is IP-restricted, add the agent IP to Allowed IPs")

			return nil
		},
	}
}

// runCFTokens runs the cf-tokens CLI with the given arguments
func runCFTokens(args ...string) error {
	// Check if cf-tokens is available
	cfTokensPath, err := exec.LookPath("cf-tokens")
	if err != nil {
		ui.PrintWarning("cf-tokens CLI not found")
		fmt.Println("\nThe token management features require the cf-tokens CLI.")
		fmt.Println("It should be available at: ~/bin/cf-tokens")
		return fmt.Errorf("cf-tokens not found in PATH")
	}

	// Run cf-tokens with the provided arguments
	cmd := exec.Command(cfTokensPath, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("cf-tokens command failed: %w", err)
	}

	return nil
}

func newBootstrapTerraformCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "bootstrap terraform [project]",
		Short: "Create Terraform token via API and store in gopass",
		Args:  cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			project := ""
			// Support both forms:
			// 1) cf tokens bootstrap terraform <project>
			// 2) cf tokens bootstrap <project>
			if len(args) == 0 {
				project = cfg.Project
			} else if args[0] == "terraform" {
				if len(args) > 1 {
					project = args[1]
				}
			} else {
				project = args[0]
			}
			if project == "" {
				return fmt.Errorf("project name required (usage: cf tokens bootstrap terraform <project>)")
			}

			if cfg.APIToken != "" {
				ui.PrintWarning("API token is set; proceeding with Global API Key preferred for token creation")
			}
			if cfg.GlobalAPIKey == "" || cfg.Email == "" {
				return fmt.Errorf("Global API Key and email are required to create tokens. Ensure gopass has cloudflare/accounts/<account-id>/global-api-key and cloudflare/account/email, or set CLOUDFLARE_API_KEY/CLOUDFLARE_EMAIL")
			}
			if cfg.AccountID == "" {
				return fmt.Errorf("Account ID is required. Ensure CLOUDFLARE_ACCOUNT_ID or gopass cloudflare/account/id is set")
			}

			client := api.NewClient(cfg)

			// 1) Fetch permission groups
			resp, err := client.DirectRequest("GET", "user/tokens/permission_groups", nil)
			if err != nil {
				return fmt.Errorf("failed to fetch permission groups: %w", err)
			}
			var groups []struct {
				ID   string `json:"id"`
				Name string `json:"name"`
			}
			if err := json.Unmarshal(resp, &groups); err != nil {
				return fmt.Errorf("failed to parse permission groups: %w", err)
			}

			// Zone permissions
			zonePerms := []string{
				"DNS Write",
				"Zone Settings Write",
				"Page Rules Write",
				"Zone Read",
				"Zone Write",
				"Zone Transform Rules Write",
				"Zone WAF Write",
			}
			// Account permissions
			accountPerms := []string{
				"Workers KV Storage Write",
				"Workers Scripts Read",
				"D1 Write",
			}

			pickPerms := func(wanted []string) []map[string]string {
				out := []map[string]string{}
				for _, w := range wanted {
					for _, g := range groups {
						if g.Name == w {
							out = append(out, map[string]string{"id": g.ID})
							break
						}
					}
				}
				return out
			}

			zonePermGroups := pickPerms(zonePerms)
			accountPermGroups := pickPerms(accountPerms)

			if len(zonePermGroups) == 0 && len(accountPermGroups) == 0 {
				return fmt.Errorf("no matching permission groups found; names may have changed")
			}

			// 2) Build token creation payload with separate policies
			name := fmt.Sprintf("terraform-%s", project)
			policies := []map[string]interface{}{}

			// Zone policy
			if len(zonePermGroups) > 0 {
				policies = append(policies, map[string]interface{}{
					"effect": "allow",
					"resources": map[string]string{
						"com.cloudflare.api.account.zone.*": "*",
					},
					"permission_groups": zonePermGroups,
				})
			}

			// Account policy for Workers
			if len(accountPermGroups) > 0 {
				policies = append(policies, map[string]interface{}{
					"effect": "allow",
					"resources": map[string]string{
						fmt.Sprintf("com.cloudflare.api.account.%s", cfg.AccountID): "*",
					},
					"permission_groups": accountPermGroups,
				})
			}

			payload := map[string]interface{}{
				"name":     name,
				"policies": policies,
			}

			// 3) Create token
			createdRaw, err := client.DirectRequest("POST", "user/tokens", payload)
			if err != nil {
				return fmt.Errorf("failed to create token: %w", err)
			}
			var created struct {
				ID    string `json:"id"`
				Value string `json:"value"`
				Name  string `json:"name"`
			}
			if err := json.Unmarshal(createdRaw, &created); err != nil {
				return fmt.Errorf("failed to parse token create response: %w", err)
			}
			if created.Value == "" {
				return fmt.Errorf("API did not return a token value; cannot store to gopass")
			}

			// 4) Store in gopass
			path := fmt.Sprintf("cloudflare/tokens/projects/%s/terraform", project)
			if err := gopassInsert(path, created.Value); err != nil {
				return fmt.Errorf("failed to store token in gopass at %s: %w", path, err)
			}
			ui.PrintSuccess(fmt.Sprintf("Token created and stored at %s", path))
			return nil
		},
	}
}

// gopassInsert writes a secret value to the given gopass path
func gopassInsert(path, value string) error {
	cmd := exec.Command("gopass", "insert", "-m", "-f", path)
	cmd.Stdin = strings.NewReader(value + "\n")
	return cmd.Run()
}
