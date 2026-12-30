#!/usr/bin/env bash
# Proves the backups can be restored, as root; @NAME@-restore-test.timer runs
# it weekly. By hand: sudo @NAME@-restore-test
#
# It fetches the newest zip from the backup bucket, restores it into a
# database of its own, which it then drops, and compares its files with the
# bucket's. The live database and bucket are only read.
set -euo pipefail
umask 077

# shellcheck source=backup-lib.sh
. /usr/local/lib/@NAME@/backup-lib.sh

offsite || die "no backup bucket to restore from: fill in $BACKUP_ENV"

scratch=@NAME@_restore_test
tmp="$(mktemp -d "$BACKUP_DIR/test.XXXXXX")"
trap 'as_postgres dropdb --if-exists "$scratch"; rm -rf "$tmp"' EXIT

newest="$(rclone lsf --files-only --include '@NAME@-*.zip' "$REMOTE/" | sort | tail -n 1)"
[ -n "$newest" ] || die "there is no backup in the backup bucket"
stamp="${newest#@NAME@-}"
stamp="${stamp%.zip}"
taken="$(date -u -d "${stamp:0:8} ${stamp:9:2}:${stamp:11:2}" +%s)"
[ $(($(date -u +%s) - taken)) -lt $((36 * 3600)) ] || die "the newest backup, $newest, is over 36 hours old"

log "restoring $newest"
rclone copy "$REMOTE/$newest" "$tmp/"
unzip -q "$tmp/$newest" -d "$tmp/backup"
as_postgres dropdb --if-exists "$scratch"
as_postgres createdb "$scratch"
as_postgres pg_restore --exit-on-error --no-owner -d "$scratch" < "$tmp/backup/database.dump"
query() { as_postgres psql -v ON_ERROR_STOP=1 -tAq -d "$scratch" -c "$1"; }
version="$(query 'SELECT max(version_id) FROM goose_db_version')"
users="$(query 'SELECT count(*) FROM users')"
log "restored: schema version $version, $users users"

log "comparing the files"
# Those newer than the last backup are not expected in it.
rclone check --one-way --min-age 36h "$SOURCE" "$tmp/backup/files"
log "the backup restores"
