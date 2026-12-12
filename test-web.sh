#!/usr/bin/env bash
set -euo pipefail
cd /net/storage/bigShare/gitRepo/meltstock
gofmt -w services/web/main.go services/web/materials_page.go services/web/materials_page_test.go
go test -count=1 ./...
docker compose -f compose.yaml -f compose.override.yaml -f compose.catalog.yaml -f compose.uuid.yaml -f compose.search.yaml config -q
printf 'WEB-2c.2d web page and proxy tests passed.\n'
