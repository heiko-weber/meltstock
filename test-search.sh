#!/usr/bin/env bash
set -euo pipefail
cd /net/storage/bigShare/gitRepo/meltstock
reference/openprinttag-database/.venv/bin/python -m py_compile tools/build-search-index.py
reference/openprinttag-database/.venv/bin/python tools/build-search-index.py --uuid-index material-uuid-index-rosa3d-cleaned.json --snapshot catalog-snapshots/catalog-rosa3d-cleaned --out material-search-rosa3d-cleaned.json
gofmt -w services/materials/search_index.go services/materials/search_index_test.go
go test -count=1 ./...
printf 'WEB-2c.2a search-index generation and Go tests passed.\n'
