# What @NAME@-backup, @NAME@-restore and @NAME@-restore-test share; sourced,
# not run.

ENV_FILE="/etc/@NAME@/env"
BACKUP_ENV="/etc/@NAME@/backup.env"
BACKUP_DIR="/var/backups/@NAME@"
DATABASE=@NAME@

log() { printf '==> %s\n' "$*"; }
die() { printf 'ERROR: %s\n' "$*" >&2; exit 1; }
as_postgres() { (cd / && runuser -u postgres -- "$@"); }

[ "$(id -u)" -eq 0 ] || die "must run as root (via sudo)"
[ -f "$ENV_FILE" ] || die "no $ENV_FILE"
# shellcheck disable=SC1090
. "$ENV_FILE"
# shellcheck disable=SC1090
if [ -f "$BACKUP_ENV" ]; then . "$BACKUP_ENV"; fi

# source_bucket sets up rclone's end at the app's bucket. The settings go
# through the environment: no keys on a command line.
source_bucket() {
  remote SRC "$APP_S3_ENDPOINT" "$APP_S3_REGION" "$APP_S3_ACCESS_KEY" \
    "$APP_S3_SECRET_KEY" "${APP_S3_USE_SSL:-true}"
  SOURCE="src:$APP_S3_BUCKET"
  export RCLONE_CONFIG=/dev/null
}

# offsite sets up both ends, or says there is no backup bucket yet.
offsite() {
  local name
  for name in ENDPOINT REGION BUCKET ACCESS_KEY SECRET_KEY; do
    name="BACKUP_S3_$name"
    [ -n "${!name:-}" ] || return 1
  done
  [ "$BACKUP_S3_ENDPOINT/$BACKUP_S3_BUCKET" != "$APP_S3_ENDPOINT/$APP_S3_BUCKET" ] ||
    die "the backup bucket is the app's own bucket"
  source_bucket
  remote DST "$BACKUP_S3_ENDPOINT" "$BACKUP_S3_REGION" "$BACKUP_S3_ACCESS_KEY" \
    "$BACKUP_S3_SECRET_KEY" "${BACKUP_S3_USE_SSL:-true}"
  REMOTE="dst:$BACKUP_S3_BUCKET"
}

# remote NAME endpoint region access-key secret-key use-ssl
remote() {
  local scheme=https
  [ "$6" = false ] && scheme=http
  export "RCLONE_CONFIG_$1_TYPE=s3" "RCLONE_CONFIG_$1_PROVIDER=Other" \
    "RCLONE_CONFIG_$1_ENDPOINT=$scheme://$2" "RCLONE_CONFIG_$1_REGION=$3" \
    "RCLONE_CONFIG_$1_ACCESS_KEY_ID=$4" "RCLONE_CONFIG_$1_SECRET_ACCESS_KEY=$5" \
    "RCLONE_CONFIG_$1_NO_CHECK_BUCKET=true"
}
