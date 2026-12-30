#!/usr/bin/env bash
# Prepares the server, as root. install.sh copies this folder there and runs it.
# Safe to run again: it keeps the settings and the database, and puts the scripts,
# the service and the nginx site back as they are here.
set -euo pipefail
# shellcheck source=lib.sh
. "$(dirname "$0")/lib.sh"
[ "$(id -u)" -eq 0 ] || die "must run as root"
command -v apt-get >/dev/null || die "this is for Ubuntu and Debian"
export DEBIAN_FRONTEND=noninteractive

# put FILE PATH MODE: a file of this folder, with site.conf's values, as root's.
put() {
  local text
  text="$(mktemp)"
  sed -e "s|@NAME@|$NAME|g" -e "s|@DOMAIN@|$DOMAIN|g" -e "s|@PORT@|$PORT|g" "$here/files/$1" > "$text"
  install -m "$3" -o root -g root "$text" "$2"
  rm -f "$text"
}

log "packages"
apt-get update -q
apt-get install -y -q --no-upgrade postgresql-common ca-certificates curl openssl
# PostgreSQL's own packages: the version of deploy/compose.yml, on any release.
if ! apt-cache show postgresql-19 >/dev/null 2>&1; then
  /usr/share/postgresql-common/pgdg/apt.postgresql.org.sh -y
fi
apt-get install -y -q --no-upgrade postgresql-19 nginx certbot python3-certbot-nginx nano rclone zip unzip
systemctl enable --now postgresql

log "user, and settings"
if id "$NAME" >/dev/null 2>&1 && [ ! -d "/etc/$NAME" ]; then
  die "the server has an account called $NAME already: choose another NAME in site.conf"
fi
id "$NAME" >/dev/null 2>&1 || useradd -r -s /usr/sbin/nologin "$NAME"
install -d -m 0750 -o root -g "$NAME" "/etc/$NAME"
env="/etc/$NAME/env"
draft="$here/.env"
if [ -f "$env" ] || [ -f "$draft" ]; then
  echo "keeping the settings and the database"
else
  psql() { (cd / && runuser -u postgres -- psql -v ON_ERROR_STOP=1 -tAq "$@"); }
  password="$(openssl rand -hex 24)"
  verb=CREATE
  [ -z "$(psql -c "SELECT 1 FROM pg_roles WHERE rolname='$NAME'")" ] || verb=ALTER
  # On stdin, so the password is not in the list of processes.
  printf "%s ROLE \"%s\" LOGIN PASSWORD '%s';\n" "$verb" "$NAME" "$password" | psql
  [ -n "$(psql -c "SELECT 1 FROM pg_database WHERE datname='$NAME'")" ] ||
    psql -c "CREATE DATABASE \"$NAME\" OWNER \"$NAME\""
  put env.example "$draft" 0600
  secret="$(openssl rand -base64 48 | tr -d '\n')"
  sed -i -e "s|@DB_PASSWORD@|$password|" -e "s|@DB_PORT@|$(psql -c 'SHOW port')|" -e "s|@SECRET@|$secret|" "$draft"
fi

log "service and scripts"
put app.service "/etc/systemd/system/$NAME.service" 0644
put release.sh "/usr/local/sbin/$NAME-release" 0755
put cli.sh "/usr/local/sbin/$NAME-cli" 0755
install -d -m 0755 "/usr/local/lib/$NAME"
put backup-lib.sh "/usr/local/lib/$NAME/backup-lib.sh" 0644
for job in backup restore restore-test; do put "$job.sh" "/usr/local/sbin/$NAME-$job" 0755; done
for unit in backup.service backup.timer restore-test.service restore-test.timer; do
  put "$unit" "/etc/systemd/system/$NAME-$unit" 0644
done
install -d -m 0700 "/var/backups/$NAME"
[ -f "/etc/$NAME/backup.env" ] || put backup.env.example "/etc/$NAME/backup.env" 0600
systemctl daemon-reload
systemctl enable -q "$NAME" # started by the first deploy
systemctl enable -q --now "$NAME-backup.timer" "$NAME-restore-test.timer"

log "nginx"
site="/etc/nginx/sites-available/$NAME"
put nginx.conf "$site" 0644
# Before 1.25.1, nginx does not know this line. The app works without it.
version="$(nginx -v 2>&1 | sed 's|.*/\([0-9.]*\).*|\1|')"
if dpkg --compare-versions "$version" lt 1.25.1; then sed -i '/http2 on;/d' "$site"; fi
ln -sfn "../sites-available/$NAME" "/etc/nginx/sites-enabled/$NAME"
nginx -t -q
systemctl enable -q --now nginx
systemctl reload nginx
# Only if there is a firewall: turning one on could shut you out.
if command -v ufw >/dev/null; then
  ufw allow 80/tcp >/dev/null
  ufw allow 443/tcp >/dev/null
fi

log "certificate, from Let's Encrypt"
# Every time: it puts the certificate back into the file just installed, and asks
# for a new one only when due. certbot's own timer renews it.
certificate=0
certbot --nginx -d "$DOMAIN" --non-interactive --agree-tos --register-unsafely-without-email \
  --redirect --keep-until-expiring || certificate=1

if [ ! -f "$env" ]; then
  if [ -t 0 ] && [ -t 1 ]; then
    log "fill in the APP_S3_ values, save with Ctrl-O then Enter, and close with Ctrl-X"
    read -rp "Press Enter to open the settings "
    nano "$draft"
  fi
  bash -n "$draft" || die "the settings have a mistake in their quotes"
  for name in ENDPOINT REGION BUCKET ACCESS_KEY SECRET_KEY; do
    grep -q "^APP_S3_$name=..*" "$draft" || die "APP_S3_$name is not filled in"
  done
  install -m 0640 -o root -g "$NAME" "$draft" "$env"
  rm -f "$draft"
fi
[ "$certificate" -eq 0 ] ||
  die "no certificate: check that $DOMAIN points at this server, and that ports 80 and 443 are open"
log "the server is ready"
