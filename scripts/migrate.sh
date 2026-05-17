#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
MIGRATIONS_DIR="${ROOT_DIR}/internal/db/migrations"
ENV_NAME="${APP_ENV:-${GO_ENV:-default}}"
CONFIG_FILE="${CONFIG_FILE:-${ROOT_DIR}/configs/default.toml}"

if [[ "${ENV_NAME}" != "default" && -f "${ROOT_DIR}/configs/${ENV_NAME}.toml" ]]; then
  ENV_CONFIG="${ROOT_DIR}/configs/${ENV_NAME}.toml"
else
  ENV_CONFIG=""
fi

if ! command -v migrate >/dev/null 2>&1; then
  echo "golang-migrate CLI not found. Install with: make deps"
  exit 1
fi

# Read dsn from env-specific config when present, otherwise default.toml.
read_dsn() {
  local file="${ROOT_DIR}/configs/default.toml"
  if [[ -n "${ENV_CONFIG}" ]] && grep -qE '^dsn\s*=' "${ENV_CONFIG}" 2>/dev/null; then
    file="${ENV_CONFIG}"
  fi
  if [[ -f "${file}" ]]; then
    DB_DSN=$(grep -E '^dsn[[:space:]]*=' "${file}" | head -1 | sed -n 's/^dsn[[:space:]]*=[[:space:]]*"\([^"]*\)".*/\1/p')
  fi
}

# golang-migrate expects mysql:// URL, not a bare Go DSN.
# Strip Go-only query params (e.g. parseTime) that confuse the migrate driver.
to_migrate_url() {
  local dsn="$1"
  if [[ -z "${dsn}" ]]; then
    echo ""
    return
  fi
  if [[ "${dsn}" == mysql://* ]]; then
    dsn="${dsn#mysql://}"
  fi
  local base="${dsn%%\?*}"
  echo "mysql://${base}?multiStatements=true"
}

read_dsn
DEFAULT_URL="mysql://root:@tcp(localhost:3306)/visa?multiStatements=true"
DATABASE_URL="${DATABASE_URL:-$(to_migrate_url "${DB_DSN:-}")}"
DATABASE_URL="${DATABASE_URL:-${DEFAULT_URL}}"

ACTION="${1:-up}"

case "${ACTION}" in
  up)
    migrate -path "${MIGRATIONS_DIR}" -database "${DATABASE_URL}" up
    ;;
  down)
    migrate -path "${MIGRATIONS_DIR}" -database "${DATABASE_URL}" down 1
    ;;
  version)
    migrate -path "${MIGRATIONS_DIR}" -database "${DATABASE_URL}" version
    ;;
  *)
    echo "Usage: $0 [up|down|version]"
    exit 1
    ;;
esac
