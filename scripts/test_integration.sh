#!/usr/bin/env bash
set -euo pipefail

name="go-gin-test-$$"
trap 'docker rm -f "$name" >/dev/null 2>&1 || true' EXIT

docker run -d --rm --name "$name" --tmpfs /var/lib/postgresql/data \
    -e POSTGRES_PASSWORD=test -e POSTGRES_DB=app -p 127.0.0.1:0:5432 \
    postgres:17-alpine -c fsync=off -c max_connections=300 >/dev/null

for _ in $(seq 1 60); do
    if docker exec "$name" pg_isready -h 127.0.0.1 -U postgres -q; then
        address=$(docker port "$name" 5432 | head -n 1)
        TEST_DATABASE_URL="postgres://postgres:test@$address/app?sslmode=disable" go test -count=1 ./...
        exit
    fi
    sleep 0.5
done

echo "postgres did not become ready" >&2
exit 1
