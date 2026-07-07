#!/usr/bin/env bash
#
# setup.sh — first-time developer setup.
#
#   1. Creates .env from .env.example if it does not already exist.
#   2. Downloads Go module dependencies.
#   3. Installs developer tooling (via `make tools` when available).
#
# Usage:
#   ./scripts/setup.sh
#
set -euo pipefail

# Run from the repository root (this script lives in ./scripts).
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$REPO_ROOT"

# --- 1. Environment file --------------------------------------------------------
if [ -f .env ]; then
  echo "==> .env already exists; leaving it untouched"
elif [ -f .env.example ]; then
  cp .env.example .env
  echo "==> created .env from .env.example"
else
  echo "warning: .env.example not found; skipping .env creation" >&2
fi

# --- 2. Go dependencies ---------------------------------------------------------
if command -v go >/dev/null 2>&1; then
  echo "==> downloading Go module dependencies"
  go mod download
else
  echo "warning: 'go' not found on PATH; install Go 1.26+ and re-run" >&2
fi

# --- 3. Developer tooling -------------------------------------------------------
if command -v make >/dev/null 2>&1 && [ -f Makefile ]; then
  echo "==> installing developer tools via 'make tools'"
  make tools
else
  echo "==> no Makefile/make available; install tools manually (see tools/README.md)"
fi

echo
echo "Setup complete. Review .env, then run 'make run' to start the service."
