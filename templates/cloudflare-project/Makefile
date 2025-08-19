.PHONY: help preflight zone ns dns

# Extract ZONE from .cloudflare (simple parser)
ZONE := $(shell awk -F= '/^ZONE=/{print $$2}' .cloudflare 2>/dev/null | tr -d '"' | tr -d "'" )

help:
	@echo "Cloudflare Project - Helper Commands"
	@echo "  preflight - Verify account/token and sync zone IDs via cf-go"
	@echo "  zone      - Show zone information"
	@echo "  ns        - Show nameservers"
	@echo "  dns       - List DNS records"

preflight:
	@which cf-go >/dev/null 2>&1 || (echo "cf-go not found; run 'make install' in cf-go repo" && exit 1)
	@echo "Running diagnostics..."
	@cf-go diag account -v
	@if [ -n "$(ZONE)" ]; then \
		echo "Syncing gopass for zone $(ZONE)..."; \
		cf-go sync gopass --zone $(ZONE) --verify; \
	else \
		echo "No ZONE found in .cloudflare; skipping zone sync."; \
	fi

zone:
	@which cf-go >/dev/null 2>&1 || (echo "cf-go not found; run 'make install' in cf-go repo" && exit 1)
	cf-go zone

ns:
	@which cf-go >/dev/null 2>&1 || (echo "cf-go not found; run 'make install' in cf-go repo" && exit 1)
	cf-go ns

dns:
	@which cf-go >/dev/null 2>&1 || (echo "cf-go not found; run 'make install' in cf-go repo" && exit 1)
	cf-go dns list

