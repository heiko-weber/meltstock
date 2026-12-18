#!/usr/bin/env bash
set -euo pipefail
cd /net/storage/bigShare/gitRepo/meltstock
gofmt -w services/inventory/main.go services/inventory/store.go services/inventory/store_test.go
go test -count=1 ./...
docker compose config -q
printf 'WEB-3a.1 inventory persistence tests passed.\n'
