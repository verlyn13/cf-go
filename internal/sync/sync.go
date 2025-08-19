package sync

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"
	"github.com/verlyn13/cf-go/internal/api"
	"github.com/verlyn13/cf-go/internal/config"
	"github.com/verlyn13/cf-go/internal/ui"
)

// NewSyncCommand creates the sync command group
func NewSyncCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Sync configuration and secrets with gopass",
		Long:  "Populate/repair gopass entries for account and zone IDs using Cloudflare API access.",
	}

	cmd.AddCommand(newGopassCommand())
	return cmd
}

func newGopassCommand() *cobra.Command {
	var zone string
	var apply bool
	var email string
	var verify bool
	var check bool

	cmd := &cobra.Command{
		Use:   "gopass",
		Short: "Sync account/zone IDs into gopass",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}
			if zone == "" {
				zone = cfg.Zone
			}

			client := api.NewClient(cfg)

			// Discover account
			type account struct{ ID, Name string }
			var accounts []account
			if resp, err := client.DirectRequest("GET", "accounts", nil); err == nil {
				if err := json.Unmarshal(resp, &accounts); err != nil {
					ui.PrintWarning(fmt.Sprintf("Failed to parse accounts: %v", err))
				}
			} else {
				ui.PrintWarning(fmt.Sprintf("Failed to list accounts: %v", err))
			}

			acctID := cfg.AccountID
			acctName := ""
			for _, a := range accounts {
				if acctID == "" || a.ID == acctID {
					acctID = a.ID
					acctName = a.Name
					break
				}
			}
			if acctID == "" {
				return fmt.Errorf("could not resolve account ID; set CLOUDFLARE_ACCOUNT_ID or add gopass cloudflare/account/id")
			}

			// Discover zone (if provided)
			zoneID := ""
			zoneName := zone
			if zone != "" {
				// GET zones?name=<zone>
				ep := fmt.Sprintf("zones?name=%s", zone)
				if resp, err := client.DirectRequest("GET", ep, nil); err == nil {
					var zones []struct{ ID, Name string }
					if err := json.Unmarshal(resp, &zones); err == nil {
						if len(zones) > 0 {
							zoneID = zones[0].ID
							zoneName = zones[0].Name
						}
					}
				}
			}

			// Prepare writes
			writes := [][2]string{}
			// Account
			writes = append(writes, [2]string{"cloudflare/account/id", acctID})
			if acctName != "" {
				writes = append(writes, [2]string{"cloudflare/account/name", acctName})
			}
			if email != "" {
				writes = append(writes, [2]string{"cloudflare/account/email", email})
			}
			// Zone
			if zoneName != "" && zoneID != "" {
				zk := normalizeZone(zoneName)
				writes = append(writes, [2]string{fmt.Sprintf("cloudflare/zones/%s/name", zk), zoneName})
				writes = append(writes, [2]string{fmt.Sprintf("cloudflare/zones/%s/zone-id", zk), zoneID})
				writes = append(writes, [2]string{fmt.Sprintf("cloudflare/zones/%s/account-id", zk), acctID})
			}

			// Execute or print
			if len(writes) == 0 {
				ui.PrintInfo("Nothing to sync")
				return nil
			}

			ui.PrintHeader("Gopass Sync")
			diffCount := 0
			if verify || check {
				fmt.Println("Planned updates (current -> target):")
				for _, w := range writes {
					path, value := w[0], w[1]
					cur := gopassShow(path)
					if cur == "" {
						fmt.Printf("  %s: (empty) -> %s\n", path, value)
						diffCount++
					} else if cur == value {
						fmt.Printf("  %s: already up to date\n", path)
					} else {
						fmt.Printf("  %s: %s -> %s\n", path, cur, value)
						diffCount++
					}
				}
				if check && diffCount > 0 {
					// Drift detected
					return fmt.Errorf("gopass entries differ: %d change(s) needed", diffCount)
				}
				if verify && !apply {
					fmt.Println("\nRun again with --apply to write these values.")
					return nil
				}
				fmt.Println()
			}
			for _, w := range writes {
				path, value := w[0], w[1]
				if apply {
					if err := gopassInsert(path, value); err != nil {
						ui.PrintError(fmt.Sprintf("%s: %v", path, err))
					} else {
						ui.PrintSuccess(fmt.Sprintf("Updated %s", path))
					}
				} else {
					fmt.Printf("gopass insert -m %s\n", path)
					fmt.Printf("# value: %s\n", value)
				}
			}
			if !apply {
				fmt.Println("\nRun with --apply to write these values.")
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&zone, "zone", "", "Zone name (defaults to ZONE from .cloudflare)")
	cmd.Flags().BoolVar(&apply, "apply", false, "Actually write to gopass (otherwise print commands)")
	cmd.Flags().StringVar(&email, "email", "", "Account email to store at cloudflare/account/email")
	cmd.Flags().BoolVar(&verify, "verify", false, "Show current vs target values before applying")
	cmd.Flags().BoolVar(&check, "check", false, "Exit non-zero if drift is detected (no writes)")
	return cmd
}

func gopassInsert(path, value string) error {
	cmd := exec.Command("gopass", "insert", "-m", "-f", path)
	cmd.Stdin = strings.NewReader(value + "\n")
	return cmd.Run()
}

func gopassShow(path string) string {
	out, err := exec.Command("gopass", "show", "-o", path).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func normalizeZone(zone string) string {
	z := strings.ToLower(strings.TrimSpace(zone))
	return strings.ReplaceAll(z, ".", "-")
}

func escapeSingleQuotes(s string) string { return s }
