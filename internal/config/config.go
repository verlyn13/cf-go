package config

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	// DefaultZone is intentionally empty; zones are discovered per project/repo.
	DefaultZone  = ""
	GopassPrefix = "cloudflare"
	GlobalCFDir  = "~/Projects/Jefahnierocks-Infra/cloudflare-management"
)

// Config holds the Cloudflare configuration
type Config struct {
	APIToken     string
	GlobalAPIKey string
	Email        string
	AccountID    string
	ZoneID       string
	Zone         string
	Project      string
	Context      string // human, agent, ci
}

// Load loads the configuration from environment and gopass
func Load() (*Config, error) {
	cfg := &Config{
		Zone: DefaultZone,
	}

	// Detect context
	cfg.Context = detectContext()

	// Detect project
	cfg.Project = detectProject()

	// Load zone from .cloudflare if present
	if zone := detectZoneFromDotCloudflare(); zone != "" {
		cfg.Zone = zone
	}

	// Get credentials
	if err := cfg.loadCredentials(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// detectContext determines if we're running as human, agent, or CI
func detectContext() string {
	if os.Getenv("CLAUDE_CODE") != "" || os.Getenv("USER") == "agent" {
		return "agent"
	}
	if os.Getenv("CI") != "" || os.Getenv("GITHUB_ACTIONS") != "" {
		return "ci"
	}
	if os.Getenv("USER") == "verlyn13" || os.Getenv("USER") == "verlyn" {
		return "human"
	}
	return "unknown"
}

// detectProject tries to detect the current project from git
func detectProject() string {
	// Check if we're in a git repo
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}

	repoPath := strings.TrimSpace(string(output))
	repoName := filepath.Base(repoPath)

	// Check for Cloudflare config files
	cfConfigPath := filepath.Join(repoPath, ".cloudflare")
	wranglerPath := filepath.Join(repoPath, "wrangler.toml")

	if _, err := os.Stat(cfConfigPath); err == nil {
		return repoName
	}
	if _, err := os.Stat(wranglerPath); err == nil {
		return repoName
	}

	return ""
}

// detectZoneFromDotCloudflare reads ZONE from a .cloudflare file if present
func detectZoneFromDotCloudflare() string {
	// Prefer repo root if in a git repo
	repoPath := ""
	if out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output(); err == nil {
		repoPath = strings.TrimSpace(string(out))
	}
	// Fallback to current directory
	if repoPath == "" {
		if cwd, err := os.Getwd(); err == nil {
			repoPath = cwd
		}
	}
	if repoPath == "" {
		return ""
	}

	cfPath := filepath.Join(repoPath, ".cloudflare")
	data, err := os.ReadFile(cfPath)
	if err != nil {
		return ""
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Accept KEY=VALUE form
		if idx := strings.IndexByte(line, '='); idx > 0 {
			key := strings.TrimSpace(line[:idx])
			val := strings.TrimSpace(line[idx+1:])
			// Strip optional quotes
			val = strings.Trim(val, "\"'")
			if strings.EqualFold(key, "ZONE") {
				return val
			}
		}
	}
	return ""
}

// loadCredentials loads API credentials from gopass or environment
func (c *Config) loadCredentials() error {
	// Load API token if available (but don't fail if missing; we may use Global API Key)
	if token := os.Getenv("CLOUDFLARE_API_TOKEN"); token != "" {
		c.APIToken = token
	} else if token := c.getTokenFromCFTokens(); token != "" {
		c.APIToken = token
	} else {
		if token, err := c.getTokenFromGopass(); err == nil {
			c.APIToken = token
		}
	}

	// Get Account ID
	if accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID"); accountID != "" {
		c.AccountID = accountID
	} else {
		// Preferred global location
		c.AccountID = getFromGopass("cloudflare/account/id")
		// If still empty and zone known, try per-zone mapping
		if c.AccountID == "" && c.Zone != "" {
			c.AccountID = getFromGopass(fmt.Sprintf("cloudflare/zones/%s/account-id", normalizeZone(c.Zone)))
		}
	}

	// Load Global API Key (optional; used for bootstrap/management)
	if apiKey := os.Getenv("CLOUDFLARE_API_KEY"); apiKey != "" {
		c.GlobalAPIKey = apiKey
	} else if c.AccountID != "" {
		c.GlobalAPIKey = getFromGopass(fmt.Sprintf("cloudflare/accounts/%s/global-api-key", c.AccountID))
	}

	// Load Email (needed with Global API Key)
	if email := os.Getenv("CLOUDFLARE_EMAIL"); email != "" {
		c.Email = email
	} else {
		c.Email = getFromGopass("cloudflare/account/email")
		if c.Email == "" {
			// Fallback: parse from account name like "<email>'s Account"
			name := getFromGopass("cloudflare/account/name")
			if i := strings.Index(name, "'s Account"); i > 0 {
				c.Email = name[:i]
			}
		}
	}

	// Get Zone ID
	if zoneID := os.Getenv("CLOUDFLARE_ZONE_ID"); zoneID != "" {
		c.ZoneID = zoneID
	} else if c.Zone != "" {
		// Zone IDs are stored per-zone under cloudflare/zones/<zone>/zone-id
		c.ZoneID = getFromGopass(fmt.Sprintf("cloudflare/zones/%s/zone-id", normalizeZone(c.Zone)))
	}

	if c.APIToken == "" && c.GlobalAPIKey == "" {
		return fmt.Errorf("no Cloudflare API credentials found (API token or global API key)")
	}

	return nil
}

// getTokenFromCFTokens tries to get token using cf-tokens CLI
func (c *Config) getTokenFromCFTokens() string {
	operation := "read" // default operation

	// Check if cf-tokens exists
	if _, err := exec.LookPath("cf-tokens"); err != nil {
		return ""
	}

	// Run cf-tokens select
	cmd := exec.Command("cf-tokens", "select", operation, c.Project)
	if err := cmd.Run(); err != nil {
		return ""
	}

	// Check if token was set in environment
	return os.Getenv("CLOUDFLARE_API_TOKEN")
}

// getTokenFromGopass tries various gopass paths for the token
func (c *Config) getTokenFromGopass() (string, error) {
	// Build search paths in descending precedence
	var paths []string

	// Project-specific tokens
	if c.Project != "" {
		paths = append(paths,
			fmt.Sprintf("cloudflare/tokens/projects/%s/terraform", c.Project),
			fmt.Sprintf("cloudflare/tokens/projects/%s/dns", c.Project),
		)
	}

	// Zone-derived token path (if project unset but zone known)
	if c.Project == "" && c.Zone != "" {
		zoneKey := normalizeZone(c.Zone)
		paths = append(paths,
			fmt.Sprintf("cloudflare/tokens/projects/%s/terraform", zoneKey),
			fmt.Sprintf("cloudflare/tokens/projects/%s/dns", zoneKey),
		)
	}

	// Generic fallbacks (legacy -> global token)
	if c.Zone != "" {
		paths = append(paths,
			fmt.Sprintf("cloudflare/%s/api-token", c.Zone),
		)
	}
	paths = append(paths,
		"cloudflare/api/token",
	)

	// No need to re-prepend project paths; they are already at highest precedence

	for _, path := range paths {
		if token := getFromGopass(path); token != "" {
			return token, nil
		}
	}

	return "", fmt.Errorf("no token found in gopass")
}

// getFromGopass retrieves a value from gopass
func getFromGopass(path string) string {
	cmd := exec.Command("gopass", "show", "-o", path)
	output, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

// normalizeZone converts example.com -> example-com for secret path keys
func normalizeZone(zone string) string {
	z := strings.ToLower(strings.TrimSpace(zone))
	z = strings.ReplaceAll(z, ".", "-")
	return z
}

// IsHuman returns true if the context is human
func (c *Config) IsHuman() bool {
	return c.Context == "human"
}

// IsAgent returns true if the context is agent
func (c *Config) IsAgent() bool {
	return c.Context == "agent"
}

// IsCI returns true if the context is CI
func (c *Config) IsCI() bool {
	return c.Context == "ci"
}
