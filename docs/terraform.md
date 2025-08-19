# Terraform Integration and Tokens

> Command legend: All examples use `cf-go`.
> If you've run `make replace`, you may use `cf` interchangeably.
> Otherwise, substitute `cf-go` for `cf`.

This repository manages Cloudflare via Terraform. Runs execute in Terraform Cloud
(`https://app.terraform.io/app/Jefahnierocks-Infra/workspaces/cloudflare-management`) using a
Terraform Cloud Agent hosted on your Hetzner server. The Cloudflare provider authenticates with
`CLOUDFLARE_API_TOKEN`.

## Execution Environment

- Runtime: Terraform 1.12.2 on Terraform Cloud
- Agent: Self‑hosted TFC Agent on Hetzner (egress IP must be allowed if the token is IP‑restricted)

## Tokens by Project (gopass layout)

Use one API token per project. Store tokens in gopass using the following convention:

- `cloudflare/tokens/projects/<project>/<purpose>`
  - Example (this repo): `cloudflare/tokens/projects/cloudflare-management/terraform`
  - Example (app repo): `cloudflare/tokens/projects/<project>/terraform`

Optional metadata (recommended):

- `cloudflare/tokens/projects/<project>/<purpose>/meta` (YAML/JSON)
  - Include: `scopes`, `resources`, `created_at`, `allowed_ips`, `notes`

Resolution order used by tooling:

1) `CLOUDFLARE_API_TOKEN` env var
2) Project token in gopass (as above)
3) Zone‑specific legacy paths (if present)

Keep project tokens scoped to the smallest set of zones/accounts needed.

## Terraform Cloud Workspace Variables

Set the following in the `cloudflare-management` workspace (mark secrets as Sensitive):

- `CLOUDFLARE_API_TOKEN` (Sensitive): token for this project
- `CLOUDFLARE_ACCOUNT_ID`: your Cloudflare account ID
- Optional: `CLOUDFLARE_ZONE_ID` if your configs reference a fixed zone ID

Provider typically reads the token from the environment; no hardcoding required.

### Which CLI to Run

- Preferred: `cf-go` (installed via `make install` in the cf-go repo)
- If you have replaced the old bash `cf` with the Go version (`make replace`), you can run the same commands with `cf`.
- Docs may use `cf`; substitute `cf-go` if you did not replace `cf`.

### Bootstrapping the Token via cf-go

You can create the Terraform token using your Global API Key and store it in gopass:

```bash
# From the cf-go repo or installed binary
cf tokens bootstrap terraform cloudflare-management

# Copy value for TFC workspace secret
gopass show -o cloudflare/tokens/projects/cloudflare-management/terraform
```

## Token: Required Permissions (cloudflare-management)

Grant the token the minimal permissions required for the managed resources below.
In the Cloudflare dashboard when creating an API token:

- Set Resources:
  - Account: the specific target account
  - Zones: All zones in account (recommended if Terraform creates zones), or specific zones if not creating

- Add Permissions:
  - Zone: DNS — Edit
  - Zone: Zone Settings — Edit
  - Zone: Page Rules — Edit (if using `cloudflare_page_rule`)
  - Zone: Rulesets — Edit (for rate limiting and WAF rulesets)
  - Zone: Zone — Read (implicit when others added, but safe to include)
  - Account: Workers KV Storage — Edit
  - Account: Workers D1 Databases — Edit
  - Account: Workers Scripts — Read (Edit if Terraform will deploy workers)
  - Account: Zones — Edit (required for creating new zones)

Notes:

- If the workspace will never create zones, you can scope Zones to the exact list and drop
  “Account: Zones — Edit”.
- If you also manage firewall/WAF via Terraform, include the appropriate WAF/Rulesets permissions.

## IP Allowlist (Error 9109)

If the token has an IP allowlist, the Terraform Cloud Agent egress IP must be allowed. Otherwise
you’ll see errors like: “Cannot use the access token from location: <IP> (9109)”.

- Find agent egress IP (run on the agent host):
  - `curl -s https://ipv4.icanhazip.com`
- Either:
  - Add this IP to the token’s Allowed IPs, or
  - Create a Terraform‑dedicated token without IP restrictions (recommended for CI), or
  - Route the agent egress via a static, allowlisted IP (VPN/proxy).

## Matching Permissions to Current Terraform Resources

The last failed run attempted to manage these resources:

- `cloudflare_zone` (create): needs “Account: Zones — Edit”
- `cloudflare_record` (DNS): needs “Zone: DNS — Edit”
- `cloudflare_page_rule`: needs “Zone: Page Rules — Edit”
- `cloudflare_zone_settings_override`: needs “Zone: Zone Settings — Edit”
- `cloudflare_ruleset` (rate limiting): needs “Zone: Rulesets — Edit”
- `cloudflare_workers_kv_namespace`: needs “Account: Workers KV Storage — Edit”
- `cloudflare_d1_database`: needs “Account: Workers D1 Databases — Edit”

Ensure your token includes all of the above.

## Provider Example

The Cloudflare provider will read `CLOUDFLARE_API_TOKEN` from the environment automatically. A minimal
configuration for zone‑by‑name resources looks like:

```hcl
terraform {
  required_providers {
    cloudflare = {
      source  = "cloudflare/cloudflare"
      version = ">= 4.0"
    }
  }
}

provider "cloudflare" {
  # api_token comes from CLOUDFLARE_API_TOKEN
}
```

## Troubleshooting

- Preflight drift check before Plan (CI example using GitHub Actions to gate TFC run):
  ```yaml
  jobs:
    preflight:
      runs-on: ubuntu-latest
      steps:
        - uses: actions/checkout@v4
        - name: Install cf-go
          run: |
            go build -o cf cmd/cf/main.go
        - name: Preflight gopass sync check
          env:
            # Ensure gopass, store access, and any needed envs are available
            ZONE: homerenrichment.com
          run: |
            ./cf sync gopass --zone "$ZONE" --check --verify
        - name: Queue TFC Run (on success)
          uses: hashicorp/tfc-workflows-action@v3
          with:
            workspace: cloudflare-management
            organization: Jefahnierocks-Infra
            token: ${{ secrets.TFC_TOKEN }}
            run_message: "Preflight passed: queue run"
            plan_only: true
  ```

- Validate the token and list accessible zones:
  - `cf diag token`
- Check current public IP of the agent:
  - `cf diag connection`
- Common errors:
  - 9109: IP not in token allowlist — update Allowed IPs or remove IP restriction
  - 10000 (Authentication): wrong/missing token or insufficient scopes
