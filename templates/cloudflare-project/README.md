# Cloudflare Project Template

> Command legend: All examples use `cf-go`.
> If you've run `make replace`, you may use `cf` interchangeably.
> Otherwise, substitute `cf-go` for `cf`.

Use this template to bootstrap a new project that interacts with Cloudflare using the `cf-go` CLI and gopass for secrets.

## 1) Configure `.cloudflare`

Copy the example and edit:

```bash
cp .cloudflare.example .cloudflare
```

Set:
- `PROJECT_NAME`: Name of this repo/project
- `ZONE`: Primary DNS zone for this project (e.g., `example.com`)

Example `.cloudflare`:

```
PROJECT_NAME=my-app
ZONE=example.com
```

The `cf-go` CLI will read `ZONE` from this file to resolve the zone ID from gopass.

## 2) gopass Secrets Layout

Global account (shared across projects):
- `cloudflare/account/id` → Your account ID (e.g., `13eb584192d9cefb730fde0cfd271328`)
- `cloudflare/account/name` → Account display name
- `cloudflare/account/email` → Account email
- `cloudflare/accounts/<account-id>/global-api-key` → Global API Key (for bootstrap/diagnostics)

Per-zone entries:
- `cloudflare/zones/<zone-with-dashes>/name` → `example.com`
- `cloudflare/zones/<zone-with-dashes>/zone-id` → Cloudflare Zone ID
- `cloudflare/zones/<zone-with-dashes>/account-id` → Account ID

Example zone key: `example.com` → `example-com`.

Per-project tokens (optional; for Terraform or specific operations):
- `cloudflare/tokens/projects/<project>/terraform` → Project Terraform token

## 3) Install `cf-go`

From the `cf-go` repo:

```bash
make install   # installs as cf-go in ~/bin
```

## 4) Preflight & Diagnostics

From this project:

```bash
# Show available helper targets
make help

# Verify account/token and (if ZONE set) sync zone IDs into gopass
make preflight

# Inspect
make zone
make ns
make dns
```

Alternatively, run the underlying commands directly:

```bash
cf-go diag account -v
cf-go sync gopass --zone example.com --verify
cf-go dns list
```

## 5) Token Management (optional)

If this project needs a Terraform token (for its own infra), create one via Global API Key and store in gopass:

```bash
# In cf-go repo or with installed cf-go
cf-go tokens bootstrap terraform <project>

gopass show -o cloudflare/tokens/projects/<project>/terraform
```

For local Terraform runs, inject the token into the shell:

```bash
eval "$(cf-go tokens select terraform <project>)"
```

## 6) CI Preflight (optional)

Use a lightweight preflight to verify token and validate configs before merging:

```yaml
jobs:
  preflight:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Verify token
        env:
          CLOUDFLARE_API_TOKEN: ${{ secrets.CLOUDFLARE_API_TOKEN }}
        run: |
          set -euo pipefail
          curl -s -H "Authorization: Bearer $CLOUDFLARE_API_TOKEN" \
            https://api.cloudflare.com/client/v4/user/tokens/verify | jq .
```

## Notes

- `cf-go` prefers API Token for normal operations; falls back to Global API Key + Email for bootstrap/diagnostics.
- `.cloudflare` is read at repo root; `ZONE` should be set for zone-aware commands.
- Keep tokens per project minimal and scoped; use the account/global entries for shared configuration.
