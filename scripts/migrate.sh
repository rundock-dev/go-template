#!/usr/bin/env bash
#
# migrate.sh — thin wrapper around the golang-migrate CLI (`migrate`).
#
# Reads the database DSN from DB_DSN (falling back to the local dev default) and
# operates on the ./migrations directory.
#
# Usage:
#   ./scripts/migrate.sh up                 # apply all pending up migrations
#   ./scripts/migrate.sh down [N]           # roll back N steps (default 1)
#   ./scripts/migrate.sh create <name>      # scaffold a new NNNN_<name>.{up,down}.sql pair
#   ./scripts/migrate.sh version            # print the current schema version
#
# Environment:
#   DB_DSN   PostgreSQL connection string. Defaults to the local dev DSN.
#
set -euo pipefail

# Run from the repository root (this script lives in ./scripts).
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$REPO_ROOT"

readonly MIGRATIONS_DIR="./migrations"
DB_DSN="${DB_DSN:-postgres://postgres:postgres@localhost:5432/app?sslmode=disable}"

if ! command -v migrate >/dev/null 2>&1; then
  echo "error: 'migrate' CLI not found on PATH." >&2
  echo "Install it with:" >&2
  echo "  go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest" >&2
  echo "(or run 'make tools'; see tools/README.md)." >&2
  exit 1
fi

if [ "$#" -lt 1 ]; then
  echo "Usage: $0 up | down [N] | create <name> | version" >&2
  exit 1
fi

cmd="$1"
shift

case "$cmd" in
  up)
    migrate -path "$MIGRATIONS_DIR" -database "$DB_DSN" up
    ;;
  down)
    # Optional step count; default to a single step.
    steps="${1:-1}"
    migrate -path "$MIGRATIONS_DIR" -database "$DB_DSN" down "$steps"
    ;;
  create)
    if [ "$#" -lt 1 ]; then
      echo "error: 'create' requires a migration name, e.g. $0 create add_orders" >&2
      exit 1
    fi
    # -seq gives sequential numbering; -digits 4 matches the 0001_ convention.
    migrate create -ext sql -dir "$MIGRATIONS_DIR" -seq -digits 4 "$1"
    ;;
  version)
    migrate -path "$MIGRATIONS_DIR" -database "$DB_DSN" version
    ;;
  *)
    echo "error: unknown subcommand '$cmd'" >&2
    echo "Usage: $0 up | down [N] | create <name> | version" >&2
    exit 1
    ;;
esac
