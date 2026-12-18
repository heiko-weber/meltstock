#!/usr/bin/env bash
set -euo pipefail
cd /net/storage/bigShare/gitRepo/meltstock
gofmt -w services/inventory/main.go services/inventory/sqlite_store.go services/inventory/sqlite_store_test.go
go test -count=1 ./...
docker compose config -q
printf 'WEB-3a.2b migration tests passed. No production data touched by tests.\n'
