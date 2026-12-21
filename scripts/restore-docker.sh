#!/usr/bin/env bash
# Start a fresh PostgreSQL 19 container and restore liturgy.dump into it.
#
#   scripts/restore-docker.sh [DUMP]
#
# Environment: PG_NAME (postgres19), PG_PORT (5432), PG_DATA
# (/opt/orthodoxy-liturgical-service/postgres19), PG_IMAGE
# (docker.io/library/postgres:19-alpine). Uses podman, or docker if podman is
# missing. The liturgy password is taken from DATABASE_URL in .env.
set -euo pipefail
cd "$(dirname "$0")/.."
dump=${1:-liturgy.dump}
[[ -s "$dump" ]] || { echo "Missing dump: $dump" >&2; exit 1; }
if command -v podman >/dev/null; then engine=podman
elif command -v docker >/dev/null; then engine=docker
else echo "Neither podman nor docker found" >&2; exit 1; fi
name=${PG_NAME:-postgres19}
port=${PG_PORT:-5432}
data=${PG_DATA:-/opt/orthodoxy-liturgical-service/postgres19}
image=${PG_IMAGE:-docker.io/library/postgres:19-alpine}
if "$engine" container inspect "$name" >/dev/null 2>&1; then
  echo "Container $name already exists. Restore cancelled." >&2
  exit 1
fi
if [[ -n "$(ls -A "$data" 2>/dev/null)" ]]; then
  echo "Data directory $data is not empty. Restore cancelled." >&2
  exit 1
fi
mkdir -p "$data"
POSTGRES_PASSWORD=$(python3 - <<'PY'
from urllib.parse import urlparse, unquote
from pathlib import Path
url = urlparse(next(line.split("=", 1)[1] for line in Path(".env").read_text().splitlines() if line.startswith("DATABASE_URL=")))
if (url.hostname, url.username, url.path) != ("127.0.0.1", "liturgy", "/liturgy") or not url.password:
    raise SystemExit("Expected local liturgy database and user in .env")
print(unquote(url.password))
PY
)
export POSTGRES_PASSWORD
"$engine" run -d --name "$name" --restart=always \
  -p "127.0.0.1:$port:5432" -v "$data:/var/lib/postgresql" \
  -e POSTGRES_USER=liturgy -e POSTGRES_DB=liturgy -e POSTGRES_PASSWORD "$image"
unset POSTGRES_PASSWORD
for attempt in {1..90}; do
  # The entrypoint runs a temporary server during initdb; wait for the real one.
  if "$engine" exec "$name" pg_isready -q -h 127.0.0.1 -U liturgy -d liturgy; then
    "$engine" exec -i "$name" pg_restore --single-transaction --no-owner --no-acl -U liturgy -d liturgy < "$dump"
    "$engine" exec "$name" psql -X -U liturgy -d liturgy -c '\dt'
    exit 0
  fi
  sleep 1
done
echo "PostgreSQL startup timed out. Check $engine logs $name" >&2
exit 1
