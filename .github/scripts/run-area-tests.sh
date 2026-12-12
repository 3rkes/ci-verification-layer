#!/usr/bin/env bash
# Runs the tests of every component found under the given folders.
# A component is a folder with go.mod, pyproject.toml or package.json.
# Passes when a folder has no components yet.
set -euo pipefail
found=0
for root in "$@"; do
  [ -d "$root" ] || continue
  while IFS= read -r manifest; do
    dir=$(dirname "$manifest"); found=1
    echo "::group::$manifest"
    case "$(basename "$manifest")" in
      go.mod)        (cd "$dir" && go vet ./... && go test -race ./...) ;;
      pyproject.toml) (cd "$dir" && python -m pip install -q -e ".[test]" && python -m pytest -q) ;;
      package.json)  (cd "$dir" && { [ -f package-lock.json ] && npm ci || npm install; } && npm test --if-present) ;;
    esac
    echo "::endgroup::"
  done < <(find "$root" \( -name node_modules -o -name .venv \) -prune -o \( -name go.mod -o -name pyproject.toml -o -name package.json \) -print | sort)
done
[ "$found" = 1 ] || echo "No components yet under: $*"
