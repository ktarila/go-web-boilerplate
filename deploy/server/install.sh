#!/usr/bin/env bash
# Prepares the server in site.conf, from your own computer: make server-setup.
# Safe to run again, which is how a change to these files reaches the server.
set -euo pipefail
# shellcheck source=lib.sh
. "$(dirname "$0")/lib.sh"
connect

log "copying the setup files to $SERVER"
tar -C "$here" -cz lib.sh setup.sh site.conf files |
  ssh "${opts[@]}" "$SERVER" "mkdir -p $NAME-setup && tar -xz --no-same-owner -C $NAME-setup"

log "setting up the server"
as_root "./$NAME-setup/setup.sh" || die "not finished: put right what it says, and run this again"
log "ready. Now: make deploy"
