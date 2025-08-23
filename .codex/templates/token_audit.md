Goal: Audit Cloudflare token configuration for this repo and produce a concise, actionable report.

Inputs/assumptions:
- Preferred auth: CLOUDFLARE_API_TOKEN (scoped) from env or gopass
- Conventions from README.md and docs/terraform.md for gopass paths

Tasks:
1) Parse README.md and docs/terraform.md to extract required scopes/resources for Terraform and CLI operations.
2) Check env presence (do not print values): CLOUDFLARE_API_TOKEN, CLOUDFLARE_ACCOUNT_ID, CLOUDFLARE_ZONE_ID.
3) Infer gopass paths (do not read secrets):
   - cloudflare/tokens/projects/<project>/*
   - cloudflare/account/id, cloudflare/account/email
   - cloudflare/zones/<zone-with-dashes>/*
4) Produce a minimal permissions plan: list scopes per role (terraform, human, ci/agent) with justification.
5) Emit a migration checklist to move any Global API Key usages to scoped tokens.

Output (Markdown):
- Sections: Required Scopes, Current Signals, Gopass Layout, Gaps & Risks, Action Plan
- Use bullet lists; keep it <= 150 lines; no secrets, no .gopass lookups.
