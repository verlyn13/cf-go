# Cloudflare Pages Token (semester-2025-fall)

Purpose: create and store a permissive Cloudflare API token with “Account: Pages — Edit” for the semester-2025-fall project, and verify access using `cf-go`.

## Gopass Paths
- Token: `cloudflare/tokens/projects/semester-2025-fall/pages`
- Metadata (YAML): `cloudflare/tokens/projects/semester-2025-fall/pages/meta`
- Account ID (existing): `cloudflare/account/id`

## Steps
1) Resolve Account ID (from gopass)
```bash
export CLOUDFLARE_ACCOUNT_ID=$(gopass show -o cloudflare/account/id)
```

2) Create the API token (Dashboard)
- Go to Cloudflare → My Profile → API Tokens → Create Custom Token
- Name: `semester-2025-fall-pages`
- Permissions: Account → Pages — Edit (Read is implied/ok to add)
- Resources: Account → <your account> (match `$CLOUDFLARE_ACCOUNT_ID`)
- Allowed IPs: leave empty (permissive; for CI/automation)
- Create and copy the token value

3) Store token and metadata in gopass
```bash
# Store the token (paste when prompted)
gopass insert -m cloudflare/tokens/projects/semester-2025-fall/pages

# Store metadata (edit as needed)
cat <<'YAML' | gopass insert -m cloudflare/tokens/projects/semester-2025-fall/pages/meta
name: semester-2025-fall-pages
account_id: ${CLOUDFLARE_ACCOUNT_ID}
permissions:
  - Account: Pages — Edit
resources:
  - account: ${CLOUDFLARE_ACCOUNT_ID}
allowed_ips: []
notes: |
  Permissive Pages token for automation in semester-2025-fall.
YAML
```

4) Verify with `cf-go`
```bash
export CLOUDFLARE_API_TOKEN=$(gopass show -o cloudflare/tokens/projects/semester-2025-fall/pages)
cf-go api GET accounts/$CLOUDFLARE_ACCOUNT_ID/pages/projects
```
Expected: a JSON list of Pages projects (or empty array if none).

## Optional Make Targets
```make
pages-list:
	cf-go api GET accounts/$(CLOUDFLARE_ACCOUNT_ID)/pages/projects

pages-project:
	@test -n "$(PROJECT)" || (echo "PROJECT required" && exit 1)
	cf-go api GET accounts/$(CLOUDFLARE_ACCOUNT_ID)/pages/projects/$(PROJECT)
```
