#!/usr/bin/env bash
# Print the Go packages the acceptance tests must cover for HEAD compared with <base> (default
# origin/main): ./... when go.mod, core code or the test harness changed, else the changed
# internal/service packages, else nothing (no Go changes). Reasons go to stderr.
# Used by terraform-test-pr.yml and .gitea/workflows/acceptance.yml.
set -euo pipefail
changed=$(git diff --name-only "${1:-origin/main}"...HEAD)

full() { echo "$1: running full suite" >&2; echo ./...; exit 0; }

if grep -qE '^go\.(mod|sum)$' <<<"$changed"; then full "go.mod/go.sum changed"; fi
# The harness decides what "passing" means, and holds no Go code.
if grep -qE '^(scripts/|\.gitea/workflows/|\.github/workflows/(terraform-test|build-opnsense-image))' <<<"$changed"; then
  full "test harness changed"
fi
go_files=$(grep '\.go$' <<<"$changed" || true)
if [ -z "$go_files" ]; then echo "No Go files changed: skipping tests" >&2; exit 0; fi
if grep -qE '^(main\.go|internal/tools/|internal/acctest/|internal/provider/|internal/validators/)' <<<"$go_files"; then
  full "core files changed"
fi
pkgs=$(grep '^internal/service/' <<<"$go_files" | cut -d/ -f1-3 | sort -u | sed 's|^|./|; s|$|/...|' | paste -sd' ' - || true)
if [ -z "$pkgs" ]; then full "no service packages detected"; fi
echo "Changed service packages: $pkgs" >&2
echo "$pkgs"
