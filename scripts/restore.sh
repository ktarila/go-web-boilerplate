#!/usr/bin/env bash
# REPLACES the local database, and adds the files, from a zip of make backup:
#
#   make restore BACKUP=backups/app-20261213T011500Z.zip
#
# YES=1 skips the question.
set -euo pipefail
[ $# -eq 1 ] && [ -f "$1" ] || { echo "usage: make restore BACKUP=path/to/backup.zip" >&2; exit 1; }
zip="$(realpath "$1")"
cd "$(dirname "$0")/.."
. scripts/local.sh

# A restored database may hold emails still to be sent, to real people.
local_only APP_SMTP_HOST "${APP_SMTP_HOST:-}"

unzip -q "$zip" -d "$tmp" || die "$zip cannot be unzipped; nothing was changed"
[ -f "$tmp/database.dump" ] && [ -d "$tmp/files" ] ||
  die "$zip is not a backup: it has no database.dump and files/"
cat "$tmp/MANIFEST.txt" 2>/dev/null || true
if [ "${YES:-}" != 1 ]; then
  read -rp "This REPLACES your local database, $database. Type yes to go on: " answer || true
  [ "${answer:-}" = yes ] || die "nothing was changed"
fi

# Into a database on the side first, and brought up to date there, as a backup
# may be older than the code. So one that fails leaves yours alone, and a running
# app never sees half a database.
log "restoring the database"
pg 'dropdb --if-exists --force "${PGDATABASE}_restore" && createdb "${PGDATABASE}_restore"'
pg 'pg_restore --exit-on-error --no-owner -d "${PGDATABASE}_restore"' < "$tmp/database.dump" ||
  die "the database in $zip cannot be restored; yours is as it was"
export APP_DATABASE_URL="${APP_DATABASE_URL%"$address"}${address/"/$database"/"/${database}_restore"}"
go run ./cmd/app db:migrate
log "restoring the files"
go run ./cmd/app storage:add "$tmp/files"

pg 'dropdb --if-exists --force "$PGDATABASE" &&
  psql -qd postgres -c "ALTER DATABASE \"${PGDATABASE}_restore\" RENAME TO \"$PGDATABASE\""'
log "done: sign in with the passwords the backup had"
