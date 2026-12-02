#!/usr/bin/env bash
set -euo pipefail

# MW-OPS-02: Encrypted PostgreSQL backup with age, 35-day retention in separate R2 bucket.
STAMP=$(date -u +%Y%m%dT%H%M%SZ)
OUT="/tmp/mindwell-pg-${STAMP}.sql.zst.age"

pg_dump "${DATABASE_URL}" | zstd -3 | age -r "${BACKUP_AGE_PUBLIC_KEY}" -o "${OUT}"
aws s3 cp "${OUT}" "s3://${BACKUP_R2_BUCKET}/pg/${STAMP}.sql.zst.age" --endpoint-url "${R2_ENDPOINT}"
rm -f "${OUT}"
