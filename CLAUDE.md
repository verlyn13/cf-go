# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) and Codex CLI when working with code in this repository.

## Allowed Directories for Development

The following directories are authorized for reading, writing, and modification:

```
/home/verlyn13/Projects/verlyn13/cf-go/     # Main project directory
├── cmd/                                    # Command entry points
├── internal/                               # Internal packages
├── pkg/                                    # Public packages (if created)
├── test/                                   # Test fixtures and e2e tests
├── docs/                                   # Documentation
├── scripts/                                # Build and utility scripts
├── .github/                                # GitHub Actions workflows
└── .codex/                                 # Codex configuration and templates
```

These directories can be freely created, modified, and reorganized as needed for development.

## Project Overview

cf-go is a fast, context-aware Cloudflare CLI written in Go. It integrates with gopass for secrets management, ds for repository detection, and cf-tokens for token management, providing a robust interface for managing Cloudflare resources.

## Quick Context

- **Language**: Go 1.21+
- **Binary**: Installs as `cf-go` (or replaces `cf` bash version)
- **Purpose**: Manage Cloudflare DNS, Workers, and API resources
- **Integration**: Works with gopass, ds CLI, and cf-tokens

## Essential Commands

### Development

```bash
make build         # Build binary to ./cf
make test          # Run all tests
make fmt           # Format code with gofmt
make install       # Install as cf-go
make replace       # Replace bash cf with Go version
make clean         # Clean build artifacts
```

### Testing & Verification

```bash
go test ./...                      # Run all tests
go test -v ./internal/dns          # Test DNS module
go test -cover ./...               # Coverage report
go vet ./...                       # Static analysis
golangci-lint run                  # Comprehensive linting
```

## Architecture Overview

### Module Structure

```
cf-go/
├── cmd/cf/          # Main entry point
├── internal/        # Private packages
│   ├── api/         # Cloudflare API client
│   ├── config/      # Configuration management
│   ├── diag/        # Diagnostics commands
│   ├── dns/         # DNS operations
│   ├── project/     # Project detection
│   ├── tokens/      # Token management
│   └── ui/          # Terminal UI components
```

### Core Components

1. **API Client** (`internal/api/`)
   - HTTP client with retry logic
   - Rate limiting awareness
   - Error handling with context

2. **Configuration** (`internal/config/`)
   - Environment variable loading
   - Gopass integration
   - Project context detection

3. **DNS Management** (`internal/dns/`)
   - CRUD operations for records
   - Bulk operations support
   - Zone information queries

4. **Token Management** (`internal/tokens/`)
   - Integration with cf-tokens CLI
   - Context-aware token selection
   - Secure token rotation

## Development Guidelines

### Code Style

- Follow standard Go conventions (gofmt, golint)
- Use meaningful variable names
- Keep functions small and focused
- Add comments for exported functions
- Use error wrapping for context

### Error Handling

```go
// Good: Wrap errors with context
if err != nil {
    return fmt.Errorf("failed to fetch DNS records: %w", err)
}

// Bad: Raw error return
if err != nil {
    return err
}
```

### Testing Patterns

- Table-driven tests for multiple scenarios
- Mock external dependencies
- Test both success and error paths
- Use testify for assertions when appropriate

### Command Structure

Commands follow cobra pattern:
- Root command with global flags
- Subcommands for resource types
- Actions as sub-subcommands

Example: `cf dns add A subdomain 1.2.3.4`

## Secret Management

### Gopass Integration

```bash
# Token paths in gopass
cloudflare/tokens/projects/PROJECT_NAME/dns
cloudflare/tokens/projects/PROJECT_NAME/terraform
cloudflare/tokens/human/full
cloudflare/tokens/human/readonly
```

### Context Detection

The CLI detects three contexts:
- **human**: Full access (USER=verlyn13)
- **agent**: Limited access (CLAUDE_CODE set)
- **ci**: CI/CD access (CI or GITHUB_ACTIONS set)

## Common Tasks

### Adding a New Command

1. Create command file in appropriate package
2. Register with parent command
3. Add tests for the command
4. Update README documentation

### Extending API Client

1. Add method to `internal/api/client.go`
2. Define request/response types
3. Handle pagination if needed
4. Add retry logic for transient errors

### Improving Error Messages

1. Use descriptive error messages
2. Include relevant context (zone, record, etc.)
3. Suggest fixes when possible
4. Use color for terminal output

## Dependencies

### Direct Dependencies

- `github.com/spf13/cobra` - Command-line interface
- `github.com/fatih/color` - Terminal colors
- `github.com/olekukonko/tablewriter` - Table formatting
- `github.com/zalando/go-keyring` - OS keyring access

### Development Tools

```bash
# Install development tools
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install golang.org/x/tools/cmd/goimports@latest
```

## Performance Considerations

- Minimize API calls through caching
- Use concurrent requests where appropriate
- Stream large responses instead of buffering
- Implement progress indicators for long operations

## Security Best Practices

- Never log sensitive tokens
- Use secure token storage (gopass/keyring)
- Validate all user input
- Use HTTPS for all API calls
- Implement proper permission checks

## Testing Strategy

### Unit Tests

- Test individual functions in isolation
- Mock external dependencies
- Cover edge cases and error conditions

### Integration Tests

- Test with real Cloudflare API (test account)
- Verify end-to-end workflows
- Test token rotation and management

### Manual Testing

- Test all commands before release
- Verify context detection works correctly
- Test error handling and recovery

## Release Process

1. Update version in code
2. Run full test suite
3. Build binaries for multiple platforms
4. Create GitHub release with changelog
5. Update installation documentation

## Bootstrap Token Creation - Production Lessons

### Complete Permission Set for Terraform

The `cf tokens bootstrap terraform <project>` command creates tokens with these permissions:

**Zone-level permissions**:
- DNS Write
- Zone Settings Write
- Page Rules Write
- Zone Read
- Zone Write
- Zone Transform Rules Write
- Zone WAF Write

**Account-level permissions**:
- Workers KV Storage Write
- Workers Scripts Read
- D1 Write

### Critical Bootstrap Workflow Fixes Applied

#### 1. Permission Group Name Evolution
**Issue**: Cloudflare permission group names changed from the original bootstrap implementation.
**Solution**: Updated from old-style names like "dns:edit" to current API names like "DNS Write".

#### 2. Workers Resources Scope Requirements
**Issue**: Workers KV and D1 permissions failed with "Resource not found" errors.
**Solution**: Split policies - zone permissions use `com.cloudflare.api.account.zone.*`, account permissions use specific account ID `com.cloudflare.api.account.<ACCOUNT_ID>`.

#### 3. Rate Limiting Requires Zone WAF Write
**Issue**: Rate limiting rulesets failed with "request is not authorized".
**Solution**: Added "Zone WAF Write" permission for `http_ratelimit` phase rulesets.

#### 4. Terraform Configuration Alignment
**Issue**: TFC was using old config with `resource "cloudflare_zone"` causing 1061 "already exists" errors.
**Solution**: Use `data "cloudflare_zone"` for existing zones instead of trying to create them.

### Plan Entitlement Limitations Discovered

#### 1. Minify Settings Format
**Issue**: Zone settings minify block caused validation error 1007.
**Solution**: Comment out minify block - modern format requirements vary by provider version.

#### 2. Rate Limiting Period Restrictions
**Issue**: Free/Pro/Business plans only allow `period = 10` seconds, not 60.
**Solution**: Use 10-second periods with `requests_per_period = ceil(target_per_minute / 6)`.

#### 3. Challenge Actions Not Entitled
**Issue**: Plans don't support `challenge` or `managed_challenge` actions in rate limiting.
**Solution**: Use `action = "block"` with custom 429 JSON response for better UX.

#### 4. Required Characteristics
**Issue**: Rate limiting failed with "cf.colo.id missing" error.
**Solution**: Always include `["ip.src", "cf.colo.id"]` in characteristics - required by API.

### Working Rate Limiting Configuration

```hcl
resource "cloudflare_ruleset" "rate_limiting" {
  zone_id     = data.cloudflare_zone.example.id
  name        = "Rate limiting for API"
  kind        = "zone"
  phase       = "http_ratelimit"

  rules {
    action      = "block"  # Only action that works on all plans
    expression  = "(http.host eq \"api.example.com\")"
    description = "Rate limit API: 17 requests per 10s (~100/min)"
    
    action_parameters {
      response {
        status_code  = 429
        content_type = "application/json" 
        content      = "{\"error\":\"rate_limited\",\"message\":\"Too many requests. Please try again later.\"}"
      }
    }
    
    ratelimit {
      characteristics     = ["ip.src", "cf.colo.id"]  # cf.colo.id is REQUIRED
      period              = 10   # Only period allowed on Free/Pro/Business
      requests_per_period = 17   # ceil(100/6) for ~100 requests/minute
      mitigation_timeout  = 10   # Block duration in seconds
    }
  }
}
```

### Token Creation Success Criteria

A successful bootstrap token must:

1. **Authenticate properly**: Use Global API Key + email for creation
2. **Include all required permissions**: Zone + Account level permissions as separate policies  
3. **Work with TFC**: Be stored correctly in gopass and set in Terraform Cloud
4. **Handle plan limitations**: Configuration must comply with plan entitlements
5. **Create all resources**: DNS, Workers, rate limiting, zone settings

### Bootstrap Command Final Form

```bash
# Creates complete token with all required permissions
cf tokens bootstrap terraform cloudflare-management

# Stores at: cloudflare/tokens/projects/cloudflare-management/terraform
# Use in TFC as: CLOUDFLARE_API_TOKEN (Sensitive variable)
```

## Troubleshooting

### Common Issues

1. **Token not found**: Check gopass paths and permissions
2. **API errors**: Verify token has correct permissions
3. **Context detection**: Check environment variables
4. **DNS updates failing**: Ensure correct zone ID
5. **Rate limiting fails**: Check plan entitlements and use block action
6. **Workers resources fail**: Ensure separate account-level policy

### Debug Mode

```bash
# Enable debug output
export CF_DEBUG=1
cf dns list

# Verbose API logging
export CF_VERBOSE=1
cf api GET zones
```

## AI Assistant Guidelines

### When Adding Features

1. Follow existing code patterns
2. Add comprehensive tests
3. Update documentation
4. Consider backward compatibility
5. Use existing UI components

### When Fixing Bugs

1. Reproduce the issue first
2. Add a test that fails
3. Fix the bug
4. Verify test passes
5. Check for similar issues

### Code Review Checklist

- [ ] Tests added/updated
- [ ] Documentation updated
- [ ] Error handling appropriate
- [ ] No sensitive data logged
- [ ] Follows Go conventions
- [ ] Performance considered
- [ ] Security reviewed

## Integration Points

### With gopass

- Auto-retrieves tokens based on context
- Supports multiple token paths
- Falls back gracefully if unavailable

### With ds CLI

- Detects project from repository
- Uses project name for token selection
- Integrates with repository management

### With cf-tokens

- Lists available tokens
- Creates project-specific tokens
- Handles token rotation

## Future Enhancements

- [ ] Terraform import/export
- [ ] Bulk DNS operations from file
- [ ] Interactive mode for complex operations
- [ ] Backup and restore functionality
- [ ] Advanced filtering and search
- [ ] Webhook management
- [ ] Analytics integration

## Support

For issues or questions:
- Check existing GitHub issues
- Review test cases for examples
- Consult Cloudflare API documentation
- Use debug mode for troubleshooting