# What the scripts beside this one share; sourced, not run.
log() { printf '\n==> %s\n' "$*"; }
die() { printf 'ERROR: %s\n' "$*" >&2; exit 1; }

here="$(cd "$(dirname "$0")" && pwd)"
# shellcheck source=site.conf
. "$here/site.conf"
[[ "$NAME" =~ ^[a-z][a-z0-9_]{1,29}$ ]] || die "NAME in site.conf: small letters, numbers and _ only"
[ "$DOMAIN" != app.example.com ] || die "fill in site.conf first"
[[ "$DOMAIN" =~ ^[a-z0-9.-]+\.[a-z0-9-]+$ ]] || die "DOMAIN in site.conf: a name such as app.example.com"
[[ "$PORT" =~ ^[0-9]+$ ]] || die "PORT in site.conf: a number"

# connect opens one connection for every step, so that a password is asked once.
connect() {
  [[ "$SERVER" == ?*@?* && "$SERVER" != *YOUR_SERVER_IP ]] ||
    die "SERVER in site.conf: the login and the address, such as root@ and its IP address"
  tmp="$(mktemp -d)"
  opts=(-o ControlMaster=auto -o "ControlPath=$tmp/ssh" -o ControlPersist=10m)
  trap 'ssh "${opts[@]}" -O exit "$SERVER" 2>/dev/null || true; rm -rf "$tmp"' EXIT
  ssh "${opts[@]}" "$SERVER" true || die "cannot sign in as $SERVER"
}
# as_root runs a command there as root. It may ask for the password sudo wants.
as_root() {
  ssh "${opts[@]}" -t "$SERVER" "s=; [ \"\$(id -u)\" -eq 0 ] || s=sudo; \$s $1"
}
