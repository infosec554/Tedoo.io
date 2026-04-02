#!/usr/bin/env sh
set -e

HOST="${POSTGRES_HOST:-localhost}"
PORT="${POSTGRES_PORT:-5432}"
USER="${POSTGRES_USER:-postgres}"
DB="${POSTGRES_DB:-aeo}"
export PGPASSWORD="${POSTGRES_PASSWORD:-secret}"

ATTEMPTS=60    
SLEEP=2      

echo "⏳ Waiting for PostgreSQL ($HOST:$PORT) to be ready..."

until pg_isready -h "$HOST" -p "$PORT" -U "$USER"; do
  ATTEMPTS=$((ATTEMPTS - 1))
  if [ "$ATTEMPTS" -le 0 ]; then
    echo "❌ PostgreSQL is not ready after $((60*SLEEP)) seconds."
    exit 1
  fi
  sleep "$SLEEP"
done

echo "✅ PostgreSQL is ready!"

echo "🔄 Running migrations..."
for f in /app/migrations/*.up.sql; do
  echo "  → $f"
  psql -h "$HOST" -p "$PORT" -U "$USER" -d "$DB" -f "$f" || true
done
echo "✅ Migrations done!"

exec "$@"
