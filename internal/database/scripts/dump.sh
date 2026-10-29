#!/bin/sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
OUT_FILE="${SCRIPT_DIR}/../local_dev.dump"

CONTAINER="${PG_CONTAINER:-postgres}"
REMOTE_FILE="/tmp/local_dev.dump"

TMP_FILE="$(mktemp "${OUT_FILE}.XXXXXX")"

cleanup() {
  rm -f "${TMP_FILE}"
  docker exec "${CONTAINER}" rm -f "${REMOTE_FILE}" >/dev/null 2>&1 || true
}
trap cleanup EXIT

docker exec \
  -e REMOTE_FILE="${REMOTE_FILE}" \
  -e DUMP_USER="${PG_USER:-}" \
  -e DUMP_DB="${PG_DB:-}" \
  "${CONTAINER}" sh -c '
    pg_dump \
      -U "${DUMP_USER:-$POSTGRES_USER}" \
      -d "${DUMP_DB:-${POSTGRES_DB:-$POSTGRES_USER}}" \
      --format=custom \
      --no-owner \
      --no-privileges \
      --file="$REMOTE_FILE"
  '

# 2. Copy it out of the container and move it into place
docker cp "${CONTAINER}:${REMOTE_FILE}" "${TMP_FILE}"
mv "${TMP_FILE}" "${OUT_FILE}"

echo "Dump written to ${OUT_FILE}"
