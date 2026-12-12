#!/usr/bin/env bash
set -euo pipefail
cd /net/storage/bigShare/gitRepo/meltstock
reference/openprinttag-database/.venv/bin/python tools/build-material-details.py --index material-uuid-index-rosa3d-cleaned.json --data catalog-snapshots/catalog-rosa3d-cleaned/data --out material-details-rosa3d-cleaned.json
gofmt -w services/materials/material_details.go services/materials/main.go services/web/material_details_proxy.go services/web/main.go
go test -count=1 ./...
docker compose -f compose.yaml -f compose.override.yaml -f compose.catalog.yaml -f compose.uuid.yaml -f compose.search.yaml -f compose.details.yaml config -q
