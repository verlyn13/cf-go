package api

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/verlyn13/cf-go/internal/config"
)

// NewAPICommand creates the direct API call command
func NewAPICommand() *cobra.Command {
	var data string

	cmd := &cobra.Command{
		Use:   "api <method> <endpoint>",
		Short: "Make direct API calls to Cloudflare",
		Long: `Make direct API calls to the Cloudflare API.
The endpoint should be relative to the API base URL.

Examples:
  cf api GET zones
  cf api GET zones/ZONE_ID/dns_records
  cf api POST zones/ZONE_ID/dns_records --data '{"type":"A","name":"test","content":"1.2.3.4"}'`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			method := strings.ToUpper(args[0])
			endpoint := args[1]

			cfg, err := config.Load()
			if err != nil {
				return err
			}

			client := NewClient(cfg)

			var body interface{}
			if data != "" {
				if err := json.Unmarshal([]byte(data), &body); err != nil {
					return fmt.Errorf("invalid JSON data: %w", err)
				}
			}

			result, err := client.DirectRequest(method, endpoint, body)
			if err != nil {
				return err
			}

			// Pretty print the JSON response
			formatted, err := json.MarshalIndent(result, "", "  ")
			if err != nil {
				return fmt.Errorf("failed to format response: %w", err)
			}

			fmt.Println(string(formatted))
			return nil
		},
	}

	cmd.Flags().StringVar(&data, "data", "", "JSON data for POST/PUT/PATCH requests")

	return cmd
}
