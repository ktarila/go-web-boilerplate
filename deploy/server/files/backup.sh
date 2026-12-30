#!/usr/bin/env bash
# Backs up the database and the files into one zip, as root;
# @NAME@-backup.timer runs it nightly. By hand: sudo @NAME@-backup
#
# Only the newest zip stays on the server, to spare its disk. Each also goes to a
# second bucket (/etc/@NAME@/backup.env), for 30 days. Without that bucket the zip
# is still made, and this fails. On your own computer:
# make restore BACKUP=@NAME@-....zip
set -euo pipefail
umask 077

# shellcheck source=backup-lib.sh
. /usr/local/lib/@NAME@/backup-lib.sh

mkdir -p "$BACKUP_DIR"
work="$(mktemp -d "$BACKUP_DIR/work.XXXXXX")"
trap 'rm -rf "$work" "${zip:-}.part"' EXIT
stamp="$(date -u +%Y%m%dT%H%M%SZ)"
zip="$BACKUP_DIR/@NAME@-$stamp.zip"

log "dumping the database"
# Before the files, so every file the dump names is there to be copied.
as_postgres pg_dump -Fc -d "$DATABASE" > "$work/database.dump"
log "copying the files"
source_bucket
mkdir "$work/files"
rclone copy "$SOURCE" "$work/files"
printf '@NAME@ backup\ntaken: %s\nfrom:  %s\n' "$(date -u +'%F %T UTC')" "$(hostname)" > "$work/MANIFEST.txt"
log "writing $zip"
(cd "$work" && zip -qr "$zip.part" MANIFEST.txt database.dump files)
mv "$zip.part" "$zip"
find "$BACKUP_DIR" -maxdepth 1 -name '@NAME@-*.zip*' ! -name "${zip##*/}" -delete

offsite || die "the backup is on this server only: fill in $BACKUP_ENV"

log "copying it off the server"
rclone copy "$zip" "$REMOTE/"
rclone delete --min-age 30d --include '@NAME@-*.zip' "$REMOTE"
log "done"
