#!/usr/bin/env bash
set -euo pipefail

MOBILE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$MOBILE_DIR"

DEV_ENV=".env.development"
DEV_ENV_BAK=".env.development.bak"

restore() {
  if [[ -f "$DEV_ENV_BAK" ]]; then
    mv "$DEV_ENV_BAK" "$DEV_ENV"
  fi
}
trap restore EXIT INT TERM HUP

if [[ -f "$DEV_ENV" ]]; then
  mv "$DEV_ENV" "$DEV_ENV_BAK"
fi

# shellcheck source=../.env.production
set -a
source "$MOBILE_DIR/.env.production"
set +a

exec "$@"
