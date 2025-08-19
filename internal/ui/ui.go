package ui

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/jedib0t/go-pretty/v6/table"
	"github.com/verlyn13/cf-go/internal/api"
)

var (
	// Colors
	successStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#00ff00"))
	errorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#ff0000"))
	warningStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#ffff00"))
	infoStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#00aaff"))
	headerStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#00aaff"))
)

// PrintSuccess prints a success message
func PrintSuccess(msg string) {
	fmt.Println(successStyle.Render("✓ " + msg))
}

// PrintError prints an error message
func PrintError(msg string) {
	fmt.Fprintln(os.Stderr, errorStyle.Render("✗ "+msg))
}

// PrintWarning prints a warning message
func PrintWarning(msg string) {
	fmt.Println(warningStyle.Render("⚠ " + msg))
}

// PrintInfo prints an info message
func PrintInfo(msg string) {
	fmt.Println(infoStyle.Render("ℹ " + msg))
}

// PrintHeader prints a header
func PrintHeader(msg string) {
	fmt.Println(headerStyle.Render(msg))
}

// PrintDNSRecords prints DNS records in a table
func PrintDNSRecords(records []api.DNSRecord, zone string) {
	PrintHeader(fmt.Sprintf("DNS Records for %s:", zone))

	if len(records) == 0 {
		PrintInfo("No DNS records found")
		return
	}

	t := table.NewWriter()
	t.SetOutputMirror(os.Stdout)
	t.AppendHeader(table.Row{"Type", "Name", "Content", "Proxied", "TTL"})

	for _, record := range records {
		proxied := "No"
		if record.Proxied {
			proxied = "Yes"
		}
		ttl := fmt.Sprintf("%d", record.TTL)
		if record.TTL == 1 {
			ttl = "Auto"
		}
		t.AppendRow(table.Row{
			record.Type,
			record.Name,
			record.Content,
			proxied,
			ttl,
		})
	}

	t.SetStyle(table.StyleLight)
	t.Render()
}

// PrintZoneInfo prints zone information
func PrintZoneInfo(zone *api.Zone) {
	PrintHeader("Zone Information:")
	fmt.Printf("  Name: %s\n", zone.Name)
	fmt.Printf("  ID: %s\n", zone.ID)
	fmt.Printf("  Status: %s\n", zone.Status)
	fmt.Printf("  Plan: %s\n", zone.Plan.Name)

	if len(zone.NameServers) > 0 {
		fmt.Println("  Nameservers:")
		for _, ns := range zone.NameServers {
			fmt.Printf("    - %s\n", ns)
		}
	}
}

// PrintNameservers prints nameservers
func PrintNameservers(zone *api.Zone) {
	PrintHeader(fmt.Sprintf("Nameservers for %s:", zone.Name))
	for _, ns := range zone.NameServers {
		fmt.Println(ns)
	}
}

// PrintWorkers prints workers list
func PrintWorkers(workers []api.Worker) {
	PrintHeader("Cloudflare Workers:")

	if len(workers) == 0 {
		PrintInfo("No workers found")
		return
	}

	for _, worker := range workers {
		fmt.Printf("  - %s (modified: %s)\n", worker.ID, worker.ModifiedOn.Format("2006-01-02"))
	}
}

// ConfirmDeletion asks for confirmation before deletion
func ConfirmDeletion(prompt string) bool {
	fmt.Printf("%s [y/N]: ", warningStyle.Render(prompt))

	reader := bufio.NewReader(os.Stdin)
	response, err := reader.ReadString('\n')
	if err != nil {
		return false
	}

	response = strings.ToLower(strings.TrimSpace(response))
	return response == "y" || response == "yes"
}

// PrintProjectInfo prints project information
func PrintProjectInfo(project, context string, hasToken bool) {
	PrintHeader("Cloudflare CLI Info:")
	fmt.Printf("  Context: %s\n", context)
	if project != "" {
		fmt.Printf("  Project: %s\n", project)
	} else {
		fmt.Println("  Project: none")
	}

	if hasToken {
		PrintSuccess("API Token: Loaded")
	} else {
		PrintError("API Token: Not found")
	}
}
