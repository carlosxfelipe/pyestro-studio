#!/usr/bin/env bash
set -euo pipefail

MODULE="github.com/crgimenes/glaze"
TARGET_VERSION="${1:-latest}"

usage() {
  cat <<EOF
Usage: $(basename "$0") [version]

Updates the ${MODULE} Go dependency in go.mod and runs go mod tidy.

Arguments:
  version   Optional version tag or pseudo-version (default: latest)

Examples:
  $(basename "$0")
  $(basename "$0") v0.0.87
EOF
}

if [[ "${TARGET_VERSION}" == "-h" || "${TARGET_VERSION}" == "--help" ]]; then
  usage
  exit 0
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "${SCRIPT_DIR}"

if ! command -v go >/dev/null 2>&1; then
  echo "❌ 'go' not found in PATH." >&2
  exit 1
fi

if [[ ! -f "go.mod" ]]; then
  echo "❌ go.mod not found in ${SCRIPT_DIR}." >&2
  exit 1
fi

CURRENT_VERSION="$(go list -m -f '{{.Version}}' "${MODULE}" 2>/dev/null || echo "unknown")"
echo "📦 Current ${MODULE} version: ${CURRENT_VERSION}"
echo "⬆️  Updating ${MODULE} to '${TARGET_VERSION}'..."

go get "${MODULE}@${TARGET_VERSION}"
go mod tidy

NEW_VERSION="$(go list -m -f '{{.Version}}' "${MODULE}" 2>/dev/null || echo "unknown")"
if [[ "${CURRENT_VERSION}" == "${NEW_VERSION}" ]]; then
  echo "✅ ${MODULE} is already up to date (${NEW_VERSION})."
else
  echo "✅ Updated ${MODULE}: ${CURRENT_VERSION} -> ${NEW_VERSION}"
fi
