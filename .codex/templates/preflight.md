Objective: Perform a cf-go preflight on this repo and return a concise report with PASS/FAIL per check and actionable fixes.

Context:
- Go CLI repo at github.com/verlyn13/cf-go
- Build via Makefile; entrypoint cmd/cf/main.go
- Uses gopass, ds, wrangler, golangci-lint (optional)
- Docs guard requires using "cf-go" or including the command legend

Checks to run (best-effort, skip if tool missing):
1) Go toolchain: `go version`, `go env GOPATH`, modules tidy (no change expected)
2) Build: `make build` and existence of `./cf`
3) Tests: `make test` and `make test-coverage` (report coverage pct if present)
4) Lint: `golangci-lint run` (optional; summarize issues or note not installed)
5) Wrangler: `wrangler --version` (optional; note if absent)
6) Terraform: `terraform -v` (optional; note if absent)
7) Docs guard pre-check: grep README.md and docs/**/*.md for bare "\bcf\s" unless legend present

Output format (Markdown):
- Title: "cf-go Preflight Report"
- Table with columns: Check | Result | Details
- Summary bullets: overall status, coverage %, next steps
- Keep total length <= 200 lines; include only the most relevant logs

If failures are fixable automatically, propose a minimal patch as a diff block (unified) but do not apply it.
