package dns

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/verlyn13/cf-go/internal/api"
	"github.com/verlyn13/cf-go/internal/config"
	"github.com/verlyn13/cf-go/internal/ui"
)

// NewDNSCommand creates the DNS management command
func NewDNSCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dns",
		Short: "Manage DNS records",
		Long:  "Manage DNS records for your Cloudflare zone",
	}

	// Subcommands
	cmd.AddCommand(newListCommand())
	cmd.AddCommand(newAddCommand())
	cmd.AddCommand(newUpdateCommand())
	cmd.AddCommand(newDeleteCommand())

	return cmd
}

// newListCommand creates the list DNS records command
func newListCommand() *cobra.Command {
	var output string
	cmd := &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List all DNS records",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			// Check context permissions
			if cfg.IsAgent() && cfg.Context != "human" {
				ui.PrintWarning("Running with limited permissions in agent context")
			}

			client := api.NewClient(cfg)
			records, err := client.ListDNSRecords()
			if err != nil {
				return err
			}

			if output == "json" {
				b, _ := json.MarshalIndent(records, "", "  ")
				fmt.Println(string(b))
			} else {
				ui.PrintDNSRecords(records, cfg.Zone)
			}
			return nil
		},
	}
	cmd.Flags().StringVarP(&output, "output", "o", "", "Output format (json|text)")
	return cmd
}

// newAddCommand creates the add DNS record command
func newAddCommand() *cobra.Command {
	var proxied bool
	var ttl int

	cmd := &cobra.Command{
		Use:   "add <type> <name> <content> [priority]",
		Short: "Add a new DNS record",
		Long: `Add a new DNS record to your zone.

Examples:
  cf dns add A subdomain 1.2.3.4
  cf dns add CNAME www example.com
  cf dns add MX mail mail.example.com 10
  cf dns add TXT @ "v=spf1 -all"`,
		Args: cobra.MinimumNArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			// Check permissions
			if cfg.IsAgent() {
				return fmt.Errorf("agent context cannot modify DNS records")
			}

			recordType := strings.ToUpper(args[0])
			name := args[1]
			content := args[2]

			record := api.DNSRecord{
				Type:    recordType,
				Name:    name,
				Content: content,
				TTL:     ttl,
				Proxied: proxied,
			}

			// Handle MX priority
			if recordType == "MX" && len(args) > 3 {
				priority, err := strconv.Atoi(args[3])
				if err != nil {
					return fmt.Errorf("invalid priority: %w", err)
				}
				record.Priority = &priority
			}

			client := api.NewClient(cfg)
			createdRecord, err := client.CreateDNSRecord(record)
			if err != nil {
				return err
			}

			ui.PrintSuccess(fmt.Sprintf("Created DNS record: %s", createdRecord.Name))
			return nil
		},
	}

	cmd.Flags().BoolVar(&proxied, "proxied", false, "Enable Cloudflare proxy")
	cmd.Flags().IntVar(&ttl, "ttl", 1, "TTL in seconds (1 = automatic)")

	return cmd
}

// newUpdateCommand creates the update DNS record command
func newUpdateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "update <name> <content>",
		Short: "Update an existing DNS record",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			// Check permissions
			if cfg.IsAgent() {
				return fmt.Errorf("agent context cannot modify DNS records")
			}

			name := args[0]
			content := args[1]

			client := api.NewClient(cfg)

			// Find the record
			record, err := client.FindDNSRecord(name)
			if err != nil {
				return err
			}

			// Update the content
			record.Content = content
			updatedRecord, err := client.UpdateDNSRecord(record.ID, *record)
			if err != nil {
				return err
			}

			ui.PrintSuccess(fmt.Sprintf("Updated DNS record: %s → %s", updatedRecord.Name, content))
			return nil
		},
	}
}

// newDeleteCommand creates the delete DNS record command
func newDeleteCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "delete <name>",
		Aliases: []string{"rm", "remove"},
		Short:   "Delete a DNS record",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := config.Load()
			if err != nil {
				return err
			}

			// Check permissions
			if cfg.IsAgent() {
				return fmt.Errorf("agent context cannot modify DNS records")
			}

			name := args[0]

			client := api.NewClient(cfg)

			// Find the record
			record, err := client.FindDNSRecord(name)
			if err != nil {
				return err
			}

			// Confirm deletion
			if !ui.ConfirmDeletion(fmt.Sprintf("Delete DNS record: %s (%s)?", record.Name, record.Content)) {
				return nil
			}

			// Delete the record
			if err := client.DeleteDNSRecord(record.ID); err != nil {
				return err
			}

			ui.PrintSuccess(fmt.Sprintf("Deleted DNS record: %s", record.Name))
			return nil
		},
	}

	return cmd
}
