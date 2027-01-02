.PHONY: release-firefox bump-patch bump-minor bump-major bump help get-version get-latest-release check-readmes

help:
	@echo "Usage:"
	@echo "  make release-firefox    - Commit and tag an add-on revision (optional public NOTES)"
	@echo "  make bump               - Bump patch version (e.g., 1.0.0 -> 1.0.1)"
	@echo "  make bump-patch         - Bump patch version (e.g., 1.0.0 -> 1.0.1)"
	@echo "  make bump-minor         - Bump minor version (e.g., 0.0.22 -> 0.1.0)"
	@echo "  make bump-major         - Bump major version (e.g., 0.1.0 -> 1.0.0)"
	@echo "  make get-version        - Get current version (like goreleaser)"
	@echo "  make get-latest-release - Get latest release tag"
	@echo "  make check-readmes      - Diff plugin README frontmatter against runtime (warn-only)"

# check-readmes runs the doc drift detector. Always exits 0 — the goal
# is to surface stale READMEs without gating merges. Suitable for CI as
# an informational job.
check-readmes:
	@go run ./cmd/tinct-check-readmes builtin --root internal/plugin/output

# Get the latest tag
CURRENT_VERSION := $(shell git tag --sort=-v:refname | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$$' | head -1)

get-version:
	@CURRENT_COMMIT=$$(git rev-parse HEAD 2>/dev/null); \
	if [ -z "$(CURRENT_VERSION)" ]; then \
		SHORT_COMMIT=$$(git rev-parse --short HEAD 2>/dev/null || echo "unknown"); \
		echo "v0.0.1-$$SHORT_COMMIT-SNAPSHOT"; \
	else \
		TAG_COMMIT=$$(git rev-parse $(CURRENT_VERSION)^{commit} 2>/dev/null); \
		if [ "$$CURRENT_COMMIT" = "$$TAG_COMMIT" ]; then \
			echo $(CURRENT_VERSION); \
		else \
			NEXT_VERSION=$$(echo $(CURRENT_VERSION) | sed 's/^v//' | awk -F. '{print "v"$$1"."$$2"."$$3+1}'); \
			SHORT_COMMIT=$$(git rev-parse --short HEAD); \
			if git diff --quiet 2>/dev/null; then \
				echo "$$NEXT_VERSION-$$SHORT_COMMIT-SNAPSHOT"; \
			else \
				echo "$$NEXT_VERSION-$$SHORT_COMMIT-SNAPSHOT-dirty"; \
			fi; \
		fi; \
	fi

get-latest-release:
	@if [ -z "$(CURRENT_VERSION)" ]; then \
		echo "No release tags found"; \
	else \
		echo $(CURRENT_VERSION); \
	fi

# Default to patch if no target specified
bump: bump-patch

bump-patch bump-minor bump-major:
	@bash scripts/bump-release.sh $(@:bump-%=%) "$(CURRENT_VERSION)" "$(FORCE)"

# Treat reviewer notes as data even if they contain Make expressions.
release-firefox: override export NOTES := $(value NOTES)
release-firefox:
	@bash scripts/bump-release.sh firefox "$(CURRENT_VERSION)"
