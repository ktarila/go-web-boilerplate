#!/usr/bin/env bash
# Zips the local database and files into backups/: make backup.
set -euo pipefail
cd "$(dirname "$0")/.."
. scripts/local.sh

mkdir -p backups "$tmp/files"
zip="$PWD/backups/$database-$(date -u +%Y%m%dT%H%M%SZ).zip"
# The database first, so every file it names is there to be copied.
log "copying the database"
pg 'pg_dump -Fc' > "$tmp/database.dump"
log "copying the files"
go run ./cmd/app storage:save "$tmp/files"
printf 'Backup of %s\ntaken: %s\n' "$database" "$(date -u +'%F %T UTC')" > "$tmp/MANIFEST.txt"
(cd "$tmp" && zip -qr "$tmp/backup.zip" MANIFEST.txt database.dump files)
mv "$tmp/backup.zip" "$zip"
log "wrote ${zip#"$PWD"/}"
