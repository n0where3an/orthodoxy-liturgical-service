#!/usr/bin/env bash
# Deploy on a host with a native PostgreSQL (Ubuntu 26.04, apt package):
#
#   1. drop the database and restore it from liturgy.dump
#   2. build the binaries (CMake -> go build)
#   3. install binaries and configs into $PREFIX
#   4. install the systemd unit if missing, restart the service
#   5. check that the service answers on $LISTEN_HOST:$PORT
#
# Run from the repository checkout as a regular user with sudo (the build
# runs as that user, everything else through sudo), or as root.
#
#   scripts/deploy.sh                     # port 8080, ./liturgy.dump
#   PORT=9090 DUMP=/srv/liturgy.dump scripts/deploy.sh
#   SKIP_DB=1 scripts/deploy.sh           # code only, keep the database
#
# The database name, role and password come from DATABASE_URL in
# $PREFIX/conf/liturgy.env (or .env.example on the first install), so the
# role's password always matches what the service uses.
set -euo pipefail

REPO=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
PREFIX=${PREFIX:-/opt/orthodoxy-liturgical-service}
DUMP=$(realpath -m "${DUMP:-$REPO/liturgy.dump}")
PORT=${PORT:-8080}
LISTEN_HOST=${LISTEN_HOST:-127.0.0.1}
SERVICE=${SERVICE:-liturgy}
SERVICE_USER=${SERVICE_USER:-liturgy}
BUILD_DIR=${BUILD_DIR:-$REPO/build}
SKIP_DB=${SKIP_DB:-0}
CHECK_TIMEOUT=${CHECK_TIMEOUT:-30}

UNIT=/etc/systemd/system/$SERVICE.service
ENV_FILE=$PREFIX/conf/liturgy.env

log()  { printf '\033[1;34m==>\033[0m %s\n' "$*"; }
die()  { printf '\033[1;31merror:\033[0m %s\n' "$*" >&2; exit 1; }

if [[ $EUID -eq 0 ]]; then SUDO=(); else SUDO=(sudo); fi
# From /: the postgres user usually cannot enter the caller's directory.
if [[ $EUID -eq 0 ]]; then
  as_postgres() { (cd / && runuser -u postgres -- "$@"); }
else
  as_postgres() { (cd / && sudo -u postgres "$@"); }
fi

# --- preflight ---------------------------------------------------------------

for c in go cmake curl psql pg_restore systemctl; do
  command -v "$c" >/dev/null || die "$c not found"
done
[[ $SKIP_DB == 1 || -r $DUMP ]] || die "dump not readable: $DUMP"
[[ $PORT =~ ^[0-9]+$ ]] || die "PORT must be a number: $PORT"
systemctl is-active --quiet postgresql || die "postgresql is not running (systemctl start postgresql)"
[[ $EUID -eq 0 ]] || sudo -v

# DATABASE_URL: postgres://user:password@host:port/dbname?params
env_src=$ENV_FILE
"${SUDO[@]}" test -r "$env_src" || env_src=$REPO/.env.example
db_url=$("${SUDO[@]}" sed -n 's/^DATABASE_URL=//p' "$env_src" | tail -n1 | tr -d '"'"'")
[[ -n $db_url ]] || die "DATABASE_URL not set in $env_src"
re='^postgres(ql)?://([^:/@]+):([^@]*)@[^/]+/([^?]+)'
[[ $db_url =~ $re ]] || die "cannot parse DATABASE_URL in $env_src (expected postgres://user:pass@host/db)"
DB_USER=${BASH_REMATCH[2]}
DB_PASS=${BASH_REMATCH[3]}
DB_NAME=${BASH_REMATCH[4]}
log "database $DB_NAME, role $DB_USER (from $env_src)"

# --- build (before touching anything: a broken build leaves the host as is) ---

log "build"
cmake -S "$REPO" -B "$BUILD_DIR" -DCMAKE_BUILD_TYPE=Release -DCMAKE_INSTALL_PREFIX="$PREFIX" >/dev/null
cmake --build "$BUILD_DIR"

# --- stop the service: dropdb fails while it holds connections ------------------

if systemctl cat "$SERVICE.service" >/dev/null 2>&1; then
  log "stop $SERVICE"
  "${SUDO[@]}" systemctl stop "$SERVICE"
fi

# --- database --------------------------------------------------------------------

if [[ $SKIP_DB != 1 ]]; then
  log "role $DB_USER"
  as_postgres psql -v ON_ERROR_STOP=1 -q -d postgres \
    -v role="$DB_USER" -v pass="$DB_PASS" <<'SQL'
SELECT format('CREATE ROLE %I LOGIN', :'role')
 WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = :'role') \gexec
SELECT format('ALTER ROLE %I WITH LOGIN PASSWORD %L', :'role', :'pass') \gexec
SQL

  log "drop and create $DB_NAME"
  as_postgres dropdb --if-exists --force "$DB_NAME"
  as_postgres createdb -O "$DB_USER" "$DB_NAME"

  log "restore $DUMP"
  # Read through stdin: the postgres user need not see the checkout.
  # --role makes the restored objects belong to $DB_USER.
  as_postgres pg_restore --no-owner --no-acl --role="$DB_USER" \
    --exit-on-error -d "$DB_NAME" < "$DUMP"
  tables=$(as_postgres psql -tA -d "$DB_NAME" \
    -c "SELECT count(*) FROM pg_tables WHERE schemaname NOT IN ('pg_catalog','information_schema')")
  log "restored: $tables tables"
  [[ $tables -gt 0 ]] || die "no tables after restore"
fi

# --- install ---------------------------------------------------------------------

log "install into $PREFIX"
# Data files that left the repository must leave the installation too;
# liturgy.env next to data/ is kept (cmake never overwrites it).
"${SUDO[@]}" rm -rf "$PREFIX/conf/data"
"${SUDO[@]}" cmake --install "$BUILD_DIR"

if ! id "$SERVICE_USER" >/dev/null 2>&1; then
  log "create system user $SERVICE_USER"
  "${SUDO[@]}" useradd --system --no-create-home --home-dir "$PREFIX" \
    --shell /usr/sbin/nologin "$SERVICE_USER"
fi
# liturgy.env holds the DB password: root-owned, readable by the service only.
"${SUDO[@]}" chown "root:$SERVICE_USER" "$ENV_FILE"
"${SUDO[@]}" chmod 640 "$ENV_FILE"

# --- systemd unit ----------------------------------------------------------------

unit_content="[Unit]
Description=Orthodox liturgical service generator
After=network-online.target postgresql.service
Wants=network-online.target
Requires=postgresql.service

[Service]
User=$SERVICE_USER
Group=$SERVICE_USER
WorkingDirectory=$PREFIX
ExecStart=$PREFIX/bin/liturgy serve -addr $LISTEN_HOST:$PORT
Restart=on-failure
RestartSec=3
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes

[Install]
WantedBy=multi-user.target
"
if ! "${SUDO[@]}" test -f "$UNIT" || [[ $("${SUDO[@]}" cat "$UNIT") != "${unit_content%$'\n'}" ]]; then
  log "write $UNIT"
  printf '%s' "$unit_content" | "${SUDO[@]}" tee "$UNIT" >/dev/null
  "${SUDO[@]}" systemctl daemon-reload
fi
"${SUDO[@]}" systemctl enable --quiet "$SERVICE"

log "restart $SERVICE"
"${SUDO[@]}" systemctl restart "$SERVICE"

# --- health check ----------------------------------------------------------------

url="http://$LISTEN_HOST:$PORT/?service=ninth_hour"
[[ $LISTEN_HOST == 0.0.0.0 ]] && url="http://127.0.0.1:$PORT/?service=ninth_hour"
log "wait for $url (up to ${CHECK_TIMEOUT}s)"
code=000
for ((i = 0; i < CHECK_TIMEOUT; i++)); do
  if ! systemctl is-active --quiet "$SERVICE"; then
    [[ $(systemctl show -p ActiveState --value "$SERVICE") == activating ]] || break
  fi
  code=$(curl -s -o /dev/null -w '%{http_code}' --max-time 5 "$url" || true)
  [[ $code != 000 ]] && break
  sleep 1
done

# 200: rendered. 501: the server works, the service type is not supported
# for that day. Anything else (000 no answer, 500 DB/template error) fails.
if [[ $code == 200 || $code == 501 ]]; then
  log "OK: $SERVICE answers on $LISTEN_HOST:$PORT (HTTP $code)"
else
  "${SUDO[@]}" journalctl -u "$SERVICE" -n 30 --no-pager >&2 || true
  die "$SERVICE does not answer on $LISTEN_HOST:$PORT (HTTP $code)"
fi
