#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"

APP_ENV="${APP_ENV:-dev}"
export APP_ENV

if [[ ! -x "${ROOT_DIR}/bin/service" ]]; then
  make build
fi

exec "${ROOT_DIR}/bin/service" -env "${APP_ENV}"
