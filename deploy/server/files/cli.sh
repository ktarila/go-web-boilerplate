#!/usr/bin/env bash
# The app's commands, on the server, with the service's settings and user:
#
#   sudo @NAME@-cli doctor
#   sudo @NAME@-cli user:create-admin --email ada@example.com --name "Ada Obi"
set -euo pipefail

[ "$(id -u)" -eq 0 ] || { echo "run with sudo" >&2; exit 1; }
set -a
# shellcheck disable=SC1091
. /etc/@NAME@/env
set +a
cd /
exec runuser -u @NAME@ -- /usr/local/bin/@NAME@ "$@"
