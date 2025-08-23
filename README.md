# cf-go - Cloudflare CLI in Go

A fast, context-aware Cloudflare CLI written in Go. Integrates with gopass for secrets management, ds for repository detection, and cf-tokens for token management.

> Command legend: All examples use `cf-go`.
> If you've run `make replace`, you may use `cf` interchangeably.
> Otherwise, substitute `cf-go` for `cf`.

## CLI Names and Aliases

- Primary binary: `cf-go` (installed via `make install`)
- Optional compatibility name: `cf` (use `make replace` to replace any existing bash wrapper; the old one is backed up as `cf.bash`)

Docs use `cf-go` in examples. If you have replaced the bash version, you may also use `cf` as a drop-in. Quick check:

```bash
cf-go --version         # always the Go CLI
```
If you ran `make replace`, the `cf` command will now invoke the Go CLI as well.

## Features

- 🚀 **Fast**: Native Go binary, no shell overhead
- 🔐 **Secure**: Integrates with gopass for secret management
- 🎯 **Context-Aware**: Detects human/agent/CI context automatically
- 📁 **Project-Aware**: Auto-detects project from git repository
- 🔑 **Token Management**: Integrates with cf-tokens CLI
- 🌐 **DNS Management**: Full CRUD operations for DNS records
- 👷 **Workers Support**: List and deploy Cloudflare Workers
- 🎨 **Beautiful Output**: Colored output with tables and formatting

## Installation

### Quick Install

```bash
make install
```

This installs the CLI as `cf-go` to avoid conflicts with the existing bash version.

### Replace Bash Version

To replace the existing bash `cf` with the Go version:

```bash
make replace
```

This backs up the bash version to `cf.bash` before replacing it.

### Build from Source

```bash
make build
make install
cf-go --help
```

## Usage

### DNS Management

```bash
# List all DNS records
cf-go dns list

# Add a new A record
cf-go dns add A subdomain 1.2.3.4

# Add a CNAME record
cf-go dns add CNAME www example.com

# Update an existing record
cf-go dns update subdomain 2.3.4.5

# Delete a record
cf-go dns delete subdomain
```

### Zone Information

```bash
# Show zone details
cf-go zone

# Show nameservers
cf-go ns
```

### Project Management

```bash
# Show current project context
cf-go project info

# Initialize project configuration
cf-go project init [name]
```

### Token Management

```bash
# List all tokens (via cf-tokens)
cf-go tokens list

# Create a new token (via cf-tokens)
cf-go tokens create terraform main <project>

# Test a token
cf-go tokens test cloudflare/tokens/projects/<project>/terraform

# Rotate a token by path
cf-go tokens rotate cloudflare/tokens/projects/<project>/terraform

# Rotate a Terraform project token and print TFC checklist
cf-go tokens rotate terraform <project>

# Bootstrap a Terraform token using Global API Key (creates via API and stores in gopass)
cf-go tokens bootstrap terraform <project>

### Sync gopass with Cloudflare

```bash
# Preview account/zone entries to be written
cf-go sync gopass --zone example.com --verify

# Write entries to gopass
cf-go sync gopass --zone example.com --apply --email you@example.com
```

### Terraform Helper

```bash
# Print required scopes/resources and TFC checklist for a project
cf-go tokens terraform cloudflare-management
```

### Bootstrap Terraform Token

```bash
# Create a Terraform token using your Global API Key and store it in gopass
cf-go tokens bootstrap terraform cloudflare-management
```

### Direct API Calls

```bash
# GET request
cf-go api GET zones

# POST request with data
cf-go api POST zones/ZONE_ID/dns_records --data '{"type":"A","name":"test","content":"1.2.3.4"}'
```

### Workers

```bash
# List all workers
cf-go workers list

# Deploy worker (requires wrangler.toml)
cf-go workers deploy
```

### Quick Commands

```bash
# Show current public IP
cf-go ip

# Show nameservers
cf-go ns
```

## Configuration

The CLI automatically loads configuration from:

1. **Environment Variables**:
   - `CLOUDFLARE_API_TOKEN`
   - `CLOUDFLARE_API_KEY` (Global API Key)
   - `CLOUDFLARE_EMAIL` (for Global API Key)
   - `CLOUDFLARE_ACCOUNT_ID`
   - `CLOUDFLARE_ZONE_ID`

2. **Gopass** (in order of preference):
   - Project-specific: `cloudflare/tokens/projects/PROJECT/*`
   - Global account: `cloudflare/account/id`, `cloudflare/account/email`
   - Global API Key: `cloudflare/accounts/<account-id>/global-api-key`
   - Zone-specific: `cloudflare/zones/<zone-with-dashes>/*`
   - Legacy: `cloudflare/api/token`

3. **cf-tokens CLI**: Automatically selects appropriate token based on context

## Terraform Integration

This repo is used from a Terraform Cloud workspace (cloudflare-management) with a self‑hosted
agent on Hetzner. The Cloudflare provider uses `CLOUDFLARE_API_TOKEN` for auth. See
`docs/terraform.md` for:

- Required token scopes and resources for this project
- IP allowlist guidance for the TFC Agent
- Workspace variables to set (env and tfvars)
- gopass token layout and conventions

## Context Detection

The CLI detects three contexts:

- **human**: Full access (when USER=verlyn13)
- **agent**: Limited access (when CLAUDE_CODE is set)
- **ci**: CI/CD access (when CI or GITHUB_ACTIONS is set)

## Project Detection

Automatically detects project from:
- Git repository name
- Presence of `.cloudflare` file
- Presence of `wrangler.toml` file

If a `.cloudflare` file exists at the repo root, `cf-go` reads `ZONE=` from it to resolve
the zone ID via gopass (path: `cloudflare/zones/<zone-with-dashes>/zone-id`). Example:

```
# .cloudflare
PROJECT_NAME=my-app
ZONE=example.com
```

## Development

### Project Structure

```
cf-go/
├── cmd/cf/          # Main entry point
├── internal/
│   ├── api/         # Cloudflare API client
│   ├── config/      # Configuration management
│   ├── dns/         # DNS commands
│   ├── project/     # Project management
│   ├── tokens/      # Token management
│   └── ui/          # UI components
├── Makefile         # Build automation
└── go.mod           # Go dependencies
```

## Automation Contracts (for agents)

Environment variables:
- `CF_GO_NONINTERACTIVE=1` to disable any interactive prompts (default behavior is non-interactive already)
- `CF_GO_OUTPUT=json|text` to request JSON output when supported (planned for diag/list commands)
- `CF_GO_ZONE` to override zone selection (bypass `.cloudflare`)
- `CLOUDFLARE_API_TOKEN` or `CLOUDFLARE_API_KEY`/`CLOUDFLARE_EMAIL` for auth

Exit codes (target semantics):
- `0` success
- `1` usage/config error
- `2` auth/permission error
- `3` network/API transient
- `4` data not found
- `>10` internal error

JSON output plan:
- `cf-go diag account -o json`, `cf-go diag token -o json`, `cf-go zone -o json`, `cf-go dns list -o json`
  will emit machine-readable results for CI/agents. Until then, prefer text output or the Cloudflare API directly in CI environments.

## Project Templates

To bootstrap a new repo that interacts with Cloudflare using this CLI, copy the template from:

```
templates/cloudflare-project/
```

It includes:
- `.cloudflare.example` to configure `PROJECT_NAME` and `ZONE`
- A Makefile with `preflight`, `zone`, `ns`, and `dns` helpers
- A README explaining gopass paths and `cf-go` usage

### Using in Other Projects

1. Install CLI: `make install` (binary at `~/bin/cf-go`).
2. Copy `templates/cloudflare-project/` into your repo and adapt `.cloudflare` and Makefile.
3. Store tokens in gopass per docs and set required env vars.
4. Run `cf-go project init`, validate with `cf-go zone` and `cf-go ns`.

### Building

```bash
# Build binary
make build

# Run tests
make test

# Format code
make fmt
```

## Differences from Bash Version

### Improvements

- **Performance**: 10x faster startup time
- **Error Handling**: Proper error propagation and messages
- **Type Safety**: Compile-time type checking
- **Testability**: Unit tests for all components
- **Maintainability**: Structured codebase with clear separation

### Feature Parity

All features from the bash version are implemented:
- ✅ DNS management
- ✅ Zone information
- ✅ Project detection
- ✅ Context awareness
- ✅ Token management
- ✅ Workers support
- ✅ Direct API calls

## License

MIT
