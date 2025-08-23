# Repository Guidelines

## Project Structure & Modules
- `cmd/cf/`: CLI entrypoint (`main.go`, Cobra commands)
- `internal/`: packages (`api`, `config`, `dns`, `project`, `tokens`, `sync`, `ui`)
- `templates/`: `cloudflare-project` bootstrap template
- `docs/`: reference docs (e.g., `terraform.md`)
- Root: `Makefile`, `go.mod`, `README.md`

## Build, Test, Develop
```bash
make build           # build ./cf
make install         # install as ~/bin/cf-go
make replace         # replace existing bash cf (backs up cf.bash)
make test            # run tests
make test-coverage   # coverage.out + coverage.html
make fmt             # go fmt ./...
make lint            # golangci-lint (optional)
make help            # list targets
```
- Run locally: `./cf --help` or installed `cf-go --help`.

## Coding Style & Naming
- Go standard style; always run `make fmt` before pushing.
- Packages: short, lower-case (e.g., `dns`, `api`).
- Files: `feature.go`, tests as `feature_test.go`.
- Functions/types: `CamelCase`; errors wrap context; return Go-style errors, not prints.
- Imports grouped and ordered (stdlib → external → internal).
- CLI: add subcommands via Cobra; prefer clear, action-oriented names.

## Testing Guidelines
- Framework: standard `go test`.
- Place tests alongside code with `_test.go`; use table-driven tests.
- Avoid real network calls; mock via small interfaces around HTTP/API.
- Coverage: target ≥80% locally; CI gate runs at 40% for now (`make test-coverage`).

## Commit & PRs
- Branches: `git pull origin main` then `git switch -c feat/<scope>-<desc>`.
- Conventional Commits (e.g., `feat: add dns list formatter`).
- PRs: clear description, linked issues, sample CLI output/screenshots when UX changes.
- Docs guard: use `cf-go` in docs or include the legend; bare `cf ` is blocked by `.github/workflows/docs-guard.yml`.

## Security & Config
- Never commit secrets; use gopass (`development/` path available to agents).
- Auth via env vars: `CLOUDFLARE_API_TOKEN` (preferred) or API key/email.
- Principle of least privilege; validate/sanitize all input.

## Agent Notes
- Use Codex profiles for automation (e.g., `codex --profile agent ...`).
- Respect sandboxed tools defined in `codex.toml`; prefer `make` targets and `go` commands.
