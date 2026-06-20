#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT_DIR"

DB_CONTAINER="foraging_postgres"
DB_NAME="foraging_map"
DB_USER="foraging"

if [[ "${1:-}" == "reset" ]]; then
  echo "Resetting local Postgres/PostGIS data..."
  docker compose down -v
elif [[ "${1:-}" != "" ]]; then
  echo "Usage: ./setup-dev.sh [reset]"
  exit 1
fi

echo "Checking local development tools..."

if ! command -v docker >/dev/null 2>&1; then
  echo "ERROR: docker is not installed."
  exit 1
fi

if ! docker compose version >/dev/null 2>&1; then
  echo "ERROR: docker compose is not available."
  exit 1
fi

if ! command -v go >/dev/null 2>&1; then
  echo "ERROR: go is not installed."
  exit 1
fi

if [[ ! -f backend/.env ]]; then
  cp backend/.env.example backend/.env
  echo "Created backend/.env from backend/.env.example"
fi

echo "Starting Postgres/PostGIS..."
docker compose up -d postgres

echo "Waiting for database..."
until docker exec "$DB_CONTAINER" pg_isready -U "$DB_USER" -d "$DB_NAME" >/dev/null 2>&1; do
  sleep 1
done

echo "Tidying Go module..."
go mod tidy

cat <<'MSG'

Setup complete.

Run the API:
  go run ./backend/cmd/server

Try it:
  curl http://localhost:8080/health
  curl http://localhost:8080/api/species
  curl http://localhost:8080/api/trees
  curl "http://localhost:8080/api/trees/near?lat=35.0456&lng=-85.3097&radius_m=1609"

Reset the dev database:
  ./setup-dev.sh reset
MSG
