#!/usr/bin/env bash
set -euo pipefail

if [[ $# -lt 1 ]]; then
  echo "Usage: $0 <migration_name>"
  exit 1
fi

NAME="$1"
TIMESTAMP="$(date +%Y%m%d%H%M%S)"
DIR="internal/database/postgres/migrations"

UP_FILE="${DIR}/${TIMESTAMP}_${NAME}.up.sql"
DOWN_FILE="${DIR}/${TIMESTAMP}_${NAME}.down.sql"

touch "${UP_FILE}" "${DOWN_FILE}"

echo "Created: ${UP_FILE}"
echo "Created: ${DOWN_FILE}"
