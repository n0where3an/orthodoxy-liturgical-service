#!/usr/bin/env bash
# Start a fresh PostgreSQL instance for the local project.
set -euo pipefail
cd "$(dirname "$0")/.."
dump=${1:-liturgy.dump}
[[ -s "$dump" ]] || { echo "Missing dump: $dump" >&2; exit 1; }
docker info >/dev/null
name=liturgy-postgres
volume=liturgy-pg18
if docker container inspect "$name" >/dev/null 2>&1 || docker volume inspect "$volume" >/dev/null 2>&1; then
  echo "Container $name or volume $volume already exists. Restore cancelled." >&2
  exit 1
fi
POSTGRES_PASSWORD=$(python3 - <<'PY'
from urllib.parse import urlparse, unquote
from pathlib import Path
url = urlparse(next(line.split("=", 1)[1] for line in Path(".env").read_text().splitlines() if line.startswith("DATABASE_URL=")))
if (url.hostname, url.port, url.username, url.path) != ("127.0.0.1", 5432, "liturgy", "/liturgy") or not url.password:
    raise SystemExit("Expected local liturgy database and user in .env")
print(unquote(url.password))
PY
)
export POSTGRES_PASSWORD
docker run -d --name "$name" --restart unless-stopped \
  -p 127.0.0.1:5432:5432 -v "$volume:/var/lib/postgresql" \
  -e POSTGRES_USER=liturgy -e POSTGRES_DB=liturgy -e POSTGRES_PASSWORD postgres:18
unset POSTGRES_PASSWORD
for attempt in {1..90}; do
  if docker exec "$name" pg_isready -q -h 127.0.0.1 -U liturgy -d liturgy; then
    docker exec -i "$name" pg_restore --single-transaction --no-owner --no-acl -U liturgy -d liturgy < "$dump"
    docker exec "$name" psql -X -U liturgy -d liturgy -c '\dt'
    exit 0
  fi
  sleep 1
done
echo "PostgreSQL startup timed out. Check docker logs $name" >&2
exit 1
