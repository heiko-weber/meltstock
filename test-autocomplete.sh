#!/usr/bin/env bash
set -euo pipefail
cd /net/storage/bigShare/gitRepo/meltstock
gofmt -w services/materials/search_routes.go services/materials/brand_suggestions.go services/web/materials_page.go
go test -count=1 ./...
docker compose -f compose.yaml -f compose.override.yaml -f compose.catalog.yaml -f compose.uuid.yaml -f compose.search.yaml config -q
printf 'WEB-2c.2e full-file replacement tests passed.\n'
