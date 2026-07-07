#!/usr/bin/env bash
#
# init.sh — one-command template initialiser.
#
# Renames this template's Go module path to your new project's path across go.mod
# and every .go, .md, and .yml/.yaml file in the tree. No files are deleted.
#
# Usage:
#   ./scripts/init.sh <new-module-path>
#
# Example:
#   ./scripts/init.sh github.com/acme/orders
#
set -euo pipefail

readonly OLD_MODULE="github.com/dockrun-dev/go-template"

usage() {
  echo "Usage: $0 <new-module-path>" >&2
  echo "Example: $0 github.com/acme/orders" >&2
}

# --- Validate arguments ---------------------------------------------------------
if [ "$#" -ne 1 ]; then
  echo "error: exactly one argument (the new module path) is required" >&2
  usage
  exit 1
fi

readonly NEW_MODULE="$1"

if [ -z "$NEW_MODULE" ]; then
  echo "error: the new module path must not be empty" >&2
  usage
  exit 1
fi

if [ "$NEW_MODULE" = "$OLD_MODULE" ]; then
  echo "error: the new module path is identical to the current one; nothing to do" >&2
  exit 1
fi

# --- Move to the repository root (this script lives in ./scripts) ---------------
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$REPO_ROOT"

echo "Renaming module:"
echo "  from: $OLD_MODULE"
echo "  to:   $NEW_MODULE"
echo

# --- Prepare the sed program ----------------------------------------------------
# Escape regex metacharacters in the (constant) search string — only '.' matters
# in the current module path, but escape defensively.
escaped_old="$(printf '%s' "$OLD_MODULE" | sed 's/[.[\*^$]/\\&/g')"
# Escape characters special to the sed replacement: backslash, ampersand, and the
# '|' delimiter used below. Module paths never contain these, but be safe.
escaped_new="$(printf '%s' "$NEW_MODULE" | sed 's/[\\&|]/\\&/g')"

# --- Rewrite matching files -----------------------------------------------------
# A temp-file in-place edit works identically under GNU and BSD sed (unlike the
# non-portable `sed -i`). Only files that actually contain the old module path
# are touched. -print0/read -d '' handles any filename safely.
changed=0
while IFS= read -r -d '' file; do
  if grep -q "$OLD_MODULE" "$file"; then
    tmp="$(mktemp)"
    sed "s|${escaped_old}|${escaped_new}|g" "$file" > "$tmp"
    cat "$tmp" > "$file"
    rm -f "$tmp"
    echo "  updated: $file"
    changed=$((changed + 1))
  fi
done < <(
  find . \
    -type f \
    \( -name '*.go' -o -name '*.md' -o -name '*.yml' -o -name '*.yaml' -o -name 'go.mod' \) \
    -not -path './.git/*' \
    -print0
)

echo
echo "Done. Updated ${changed} file(s)."
echo
echo "Next steps:"
echo "  1. go mod tidy"
echo "  2. cp .env.example .env"
echo "  3. make setup    # or: ./scripts/setup.sh"
