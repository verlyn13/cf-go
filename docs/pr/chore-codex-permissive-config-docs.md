Title: chore(codex): permissive config, docs cleanup, and repo readiness

Summary
- Expand Codex profiles (agent, maintainer, release) with longer timeouts.
- Add permissive tool tiers (safe/permissive/unsafe), broaden allowlists, and new commands (preflight, token-audit, docs-fix).
- Strengthen redaction for CF/GitHub/TFC/OpenAI tokens.
- Makefile: sandbox-friendly test cache (GOCACHE/GOTMPDIR), coverage target mkdir, Codex wrappers.
- API: replace dynamic fmt.Errorf with errors.New in formatted error builder.
- Docs: standardize examples to cf-go, fix code fences and sections, add "Using in Other Projects", update Terraform docs and CI snippet.

Changes
- AGENTS.md: concise contributor guide for this repo.
- codex.toml: profiles, tools, commands; add wrangler/go build/goreleaser tool defaults; expanded allowed_directories.
- .codex/templates: preflight.md, token_audit.md, docs_fix.md.
- Makefile: new targets preflight, token-audit, docs-fix; improved test/coverage env.
- internal/api/errors.go: errors.New for aggregated error message.
- README.md and docs/terraform.md: cf-go usage everywhere; CI/build examples corrected.

Repository Hygiene
- Added CODEOWNERS to request reviews from @verlyn13 by area.
- Added PR Labeler to auto-apply labels based on changed paths (docs, build, ci, codex, api, cli, security, templates).

Verification
- Build: make build → produces ./cf.
 - Docs guard: compliant (all examples use cf-go or include the legend).
- Make targets: make help shows new commands; wrappers are non-fatal if Codex not installed.

Risk
- Low. Behavior change limited to error creation method; no API surface changes.

Checklist
- [x] Compiles locally
- [x] Docs updated
- [x] Makefile targets documented via `make help`
- [x] No secrets committed; redaction patterns extended
