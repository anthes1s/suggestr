#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PG_OUT_FILE="${SCRIPT_DIR}/../postgres.dump"
QDRANT_OUT_FILE="${SCRIPT_DIR}/../qdrant.snapshot"

CONTAINER="${PG_CONTAINER:-postgres}"
REMOTE_FILE="/tmp/postgres.dump"

QDRANT_URL="${QDRANT_URL:-http://localhost:6333}"
QDRANT_COLLECTION="${QDRANT_COLLECTION:-movie}"

PG_TMP_FILE=""
QDRANT_TMP_FILE=""
SNAPSHOT_NAME=""

qdrant_curl() {
  if [ -n "${QDRANT_API_KEY:-}" ]; then
    curl -fsS -H "api-key: ${QDRANT_API_KEY}" "$@"
  else
    curl -fsS "$@"
  fi
}

cleanup() {
  if [ -n "${PG_TMP_FILE}" ]; then rm -f "${PG_TMP_FILE}"; fi
  if [ -n "${QDRANT_TMP_FILE}" ]; then rm -f "${QDRANT_TMP_FILE}"; fi
  docker exec "${CONTAINER}" rm -f "${REMOTE_FILE}" >/dev/null 2>&1 || true
  # remove the snapshot from the Qdrant server so they don't pile up
  if [ -n "${SNAPSHOT_NAME}" ]; then
    qdrant_curl -X DELETE \
      "${QDRANT_URL}/collections/${QDRANT_COLLECTION}/snapshots/${SNAPSHOT_NAME}" \
      >/dev/null 2>&1 || true
  fi
}
trap cleanup EXIT

# Always overwrite the destination with a plain file.
# If the destination is a directory (Docker creates one when a bind-mounted
# file is missing on the host), remove it first. Otherwise `mv` would move
# the file *into* the directory instead of replacing it.
install_file() {
  local src="$1" dst="$2"
  if [ -d "${dst}" ]; then
    echo "Replacing directory ${dst} with a file" >&2
    rm -rf "${dst}"
  fi
  chmod 644 "${src}" # mktemp creates 0600; the containers need to read these
  mv -f "${src}" "${dst}"
}

PG_TMP_FILE="$(mktemp "${PG_OUT_FILE}.XXXXXX")"
QDRANT_TMP_FILE="$(mktemp "${QDRANT_OUT_FILE}.XXXXXX")"

# 1. Postgres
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
docker cp "${CONTAINER}:${REMOTE_FILE}" "${PG_TMP_FILE}"

# 2. Qdrant: create a snapshot, then download it
echo "Creating Qdrant snapshot of '${QDRANT_COLLECTION}'..."
SNAPSHOT_NAME="$(
  qdrant_curl -X POST "${QDRANT_URL}/collections/${QDRANT_COLLECTION}/snapshots" \
    | sed -n 's/.*"name" *: *"\([^"]*\)".*/\1/p'
)"

if [ -z "${SNAPSHOT_NAME}" ]; then
  echo "Failed to create Qdrant snapshot" >&2
  exit 1
fi

qdrant_curl -o "${QDRANT_TMP_FILE}" \
  "${QDRANT_URL}/collections/${QDRANT_COLLECTION}/snapshots/${SNAPSHOT_NAME}"

# 3. Move both into place only after both succeeded
install_file "${PG_TMP_FILE}" "${PG_OUT_FILE}"
install_file "${QDRANT_TMP_FILE}" "${QDRANT_OUT_FILE}"

echo "Postgres dump written to ${PG_OUT_FILE}"
echo "Qdrant snapshot written to ${QDRANT_OUT_FILE}"
