#!/usr/bin/env bash
# REPLACES the live database, and adds the files, from a backup zip, as root:
#
#   sudo @NAME@-restore /var/backups/@NAME@/@NAME@-20261213T011500Z.zip
#
# It restores into a database on the side, so a bad zip changes nothing, then
# stops the app and swaps the two. The old database is kept as
# @NAME@_before_restore_<time>. If anything fails after the swap starts, the
# old database is put back. YES=1 skips the question.
set -euo pipefail
umask 077

# shellcheck source=backup-lib.sh
. /usr/local/lib/@NAME@/backup-lib.sh

[ $# -eq 1 ] && [ -f "$1" ] || die "usage: sudo @NAME@-restore path/to/backup.zip"
zip="$(realpath "$1")"

scratch=@NAME@_restore
kept="@NAME@_before_restore_$(date -u +%Y%m%d%H%M%S)"
tmp=""
# How far the swap got: what finish has to undo.
stopped=0 moved=0 swapped=0 done=0

sql() { as_postgres psql -v ON_ERROR_STOP=1 -tAq -d postgres -c "$1"; }
rename() {
  sql "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = '$1' AND pid <> pg_backend_pid()" > /dev/null
  sql "ALTER DATABASE $1 RENAME TO $2"
}

finish() {
  set +e
  if [ "$done" -eq 0 ] && [ "$moved" -eq 1 ]; then
    log "failed: putting the old database back"
    systemctl stop @NAME@
    [ "$swapped" -eq 0 ] || rename "$DATABASE" "$scratch"
    rename "$kept" "$DATABASE" || log "the old database is still $kept: rename it to $DATABASE by hand"
  fi
  if [ "$done" -eq 0 ] && [ "$stopped" -eq 1 ]; then systemctl start @NAME@; fi
  as_postgres dropdb --if-exists "$scratch"
  [ -z "$tmp" ] || rm -rf "$tmp"
}
trap finish EXIT

mkdir -p "$BACKUP_DIR"
tmp="$(mktemp -d "$BACKUP_DIR/restore.XXXXXX")"
unzip -q "$zip" -d "$tmp"
[ -f "$tmp/database.dump" ] && [ -d "$tmp/files" ] || die "not a backup: no database.dump and files/"
cat "$tmp/MANIFEST.txt" 2>/dev/null || true

source_bucket
rclone lsf --max-depth 1 "$SOURCE" > /dev/null || die "cannot read the app's bucket; nothing changed"

if [ "${YES:-}" != 1 ]; then
  echo "This REPLACES the live database. Work done since the backup will not be in the app,"
  echo "and emails that were waiting to be sent when it was taken may be sent again."
  read -rp "Type yes to go on: " answer
  [ "$answer" = yes ] || die "nothing changed"
fi

log "restoring the database on the side"
as_postgres dropdb --if-exists "$scratch"
as_postgres createdb -O @NAME@ "$scratch"
as_postgres pg_restore --exit-on-error --no-owner --role=@NAME@ -d "$scratch" < "$tmp/database.dump"

# Before the swap: it only adds or overwrites, and the database needs them.
log "restoring the files"
rclone copy "$tmp/files" "$SOURCE"

log "stopping the app and swapping the databases"
stopped=1
systemctl stop @NAME@
rename "$DATABASE" "$kept"
moved=1
rename "$scratch" "$DATABASE"
swapped=1
# The backup may be older than the app.
@NAME@-cli db:migrate

systemctl start @NAME@
done=1
log "restored; check it with: sudo @NAME@-cli doctor"
log "the old database is $kept; once you are happy: sudo -u postgres dropdb $kept"
