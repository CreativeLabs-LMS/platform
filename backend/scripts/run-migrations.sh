#!/bin/sh
set -eu

: "${POSTGRES_HOST:?POSTGRES_HOST required}"
: "${POSTGRES_USER:?POSTGRES_USER required}"
: "${POSTGRES_DB:?POSTGRES_DB required}"
: "${POSTGRES_PASSWORD:?POSTGRES_PASSWORD required}"

export PGPASSWORD="$POSTGRES_PASSWORD"

psql_cmd() {
  psql -h "$POSTGRES_HOST" -U "$POSTGRES_USER" -d "$POSTGRES_DB" -v ON_ERROR_STOP=1 "$@"
}

echo "Waiting for Postgres at ${POSTGRES_HOST}..."
until pg_isready -h "$POSTGRES_HOST" -U "$POSTGRES_USER" -d "$POSTGRES_DB" >/dev/null 2>&1; do
  sleep 2
done

psql_cmd -c "
  CREATE TABLE IF NOT EXISTS schema_migrations (
    version VARCHAR(255) PRIMARY KEY,
    applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
  );
"

for f in $(ls /migrations/*.sql 2>/dev/null | sort); do
  version=$(basename "$f")
  applied=$(psql_cmd -tAc "SELECT 1 FROM schema_migrations WHERE version = '${version}'" || true)
  if [ "$applied" = "1" ]; then
    echo "Skip (already applied): $version"
    continue
  fi
  echo "Applying: $version"
  psql_cmd -f "$f"
  psql_cmd -c "INSERT INTO schema_migrations (version) VALUES ('${version}')"
done

echo "Migrations complete."
