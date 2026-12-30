#!/usr/bin/env bash
# Builds the app and puts it live on the server in site.conf: make deploy.
set -euo pipefail
# shellcheck source=lib.sh
. "$(dirname "$0")/lib.sh"
cd "$here/../.."
connect

case "$(ssh "${opts[@]}" "$SERVER" uname -m)" in
  x86_64) arch=amd64 ;;
  aarch64) arch=arm64 ;;
  *) die "the server is neither x86_64 nor ARM64" ;;
esac
[ -z "$(git status --porcelain 2>/dev/null)" ] || log "note: this includes changes that are not committed"

# Go builds for the server's kind of machine from any other.
log "building for linux/$arch"
make -s build BIN="$tmp/binary" GOOS=linux GOARCH="$arch"

log "copying it to $SERVER"
ssh "${opts[@]}" "$SERVER" "umask 077; cat > $NAME-upload" < "$tmp/binary"

log "putting it live"
status=0
as_root "/usr/local/sbin/$NAME-release $NAME-upload" || status=$?
ssh "${opts[@]}" "$SERVER" "rm -f $NAME-upload"
[ "$status" -eq 0 ] || die "nothing new is live"

curl -fsS --retry 3 --retry-delay 2 --max-time 10 -o /dev/null "https://$DOMAIN/healthz" ||
  die "it runs on the server, but https://$DOMAIN does not answer: check the DNS record and the firewall"
log "live at https://$DOMAIN"
