# What backup.sh and restore.sh share. It is sourced from the project's folder.
# Both work on the services of deploy/compose.yml alone, never on a server's.
log() { printf '==> %s\n' "$*"; }
die() { printf 'ERROR: %s\n' "$*" >&2; exit 1; }

for tool in zip unzip; do command -v "$tool" >/dev/null || die "install $tool first"; done
[ -f .env ] || die "there is no .env: run make setup"
set -a
# shellcheck disable=SC1091
. ./.env
set +a
[ "${APP_ENV:-}" = dev ] || die "this is for development, and APP_ENV is not dev"

# local_only NAME ADDRESS: the setting has to lead to this computer.
local_only() {
  case "$2" in
    127.0.0.1 | 127.0.0.1:* | localhost | localhost:*) ;;
    *) die "$1 is not on this computer: this is for the local services alone" ;;
  esac
}
address="${APP_DATABASE_URL#*://}" # user:password@host:port/database?options
address="${address#*@}"
local_only APP_DATABASE_URL "${address%%/*}"
local_only APP_S3_ENDPOINT "${APP_S3_ENDPOINT:-}"

# Postgres's own programs, from the container, so they are of its version.
# $PGDATABASE is the app's, and this logs in as its owner.
pg() { # quietly: a database that is not there to drop is no news
  docker compose -f deploy/compose.yml exec -T postgres \
    sh -c 'export PGOPTIONS="-c client_min_messages=warning" PGUSER="$POSTGRES_USER" PGDATABASE="$POSTGRES_DB"; '"$1"
}
database="$(pg 'printf %s "$PGDATABASE"')"
[ "$(basename "${address%%\?*}")" = "$database" ] ||
  die "APP_DATABASE_URL is not the database of deploy/compose.yml, $database"

umask 077
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
