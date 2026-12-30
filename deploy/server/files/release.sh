#!/usr/bin/env bash
# Puts a new binary live, as root. deploy.sh copies one here and runs this.
#
#   sudo @NAME@-release path/to/binary
#
# It migrates while the old binary still serves, swaps, restarts, checks /healthz,
# and puts the old binary back if that fails. The database is not rolled back, so a
# migration must leave the previous release working: drop or rename a column only in
# a deploy after the code stops using it.
#
# The new binary only ever runs as the @NAME@ user, never as root.
set -euo pipefail

BIN=/usr/local/bin/@NAME@
ENV_FILE=/etc/@NAME@/env

log() { printf '==> %s\n' "$*"; }
die() { printf 'ERROR: %s\n' "$*" >&2; exit 1; }

[ "$(id -u)" -eq 0 ] || die "must run as root (via sudo)"
[ $# -eq 1 ] && [ -f "$1" ] || die "usage: sudo @NAME@-release path/to/binary"
[ -f "$ENV_FILE" ] || die "no $ENV_FILE: finish make server-setup first"

trap 'rm -f "$BIN.new"' EXIT
install -m 0755 -o root -g root "$1" "$BIN.new"
set -a
# shellcheck disable=SC1090
. "$ENV_FILE"
set +a
cd /
runuser -u @NAME@ -- "$BIN.new" version || die "the new binary does not run here"

log "applying migrations (the old binary is still serving)"
runuser -u @NAME@ -- "$BIN.new" db:migrate ||
  die "a migration failed; the live binary was not touched"

had_prev=0
if [ -f "$BIN" ]; then
  cp -p "$BIN" "$BIN.prev"
  had_prev=1
fi
mv -f "$BIN.new" "$BIN"

healthy() {
  for _ in $(seq 1 40); do
    if curl -fsS -o /dev/null --max-time 2 "http://127.0.0.1:${APP_ADDR##*:}/healthz" 2>/dev/null; then
      return 0
    fi
    sleep 0.5
  done
  return 1
}
restart() {
  systemctl reset-failed @NAME@ 2>/dev/null || true
  systemctl restart @NAME@ && healthy
}

log "restarting @NAME@"
if restart; then
  log "healthy"
  exit 0
fi
journalctl -u @NAME@ -n 50 --no-pager >&2 || true
if [ "$had_prev" -eq 1 ]; then
  log "the new binary is not healthy; putting the old one back"
  mv -f "$BIN.prev" "$BIN"
  if restart; then log "the old one is running"; else log "the old one is not healthy either"; fi
fi
die "the deploy failed; see the log above"
