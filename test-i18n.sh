#!/usr/bin/env bash
set -euo pipefail
cd /net/storage/bigShare/gitRepo/meltstock
python3 - <<'PY'
import json
from pathlib import Path
files=[Path('services/web/static/i18n')/(x+'.json') for x in ('de','en','fr')]
sets=[set(json.loads(p.read_text())) for p in files]
assert sets[0]==sets[1]==sets[2], 'translation keys differ'
print('Three translation catalogs consistent:',len(sets[0]),'keys')
PY
if command -v node >/dev/null 2>&1; then
    node --check services/web/static/i18n.js
else
    docker run --rm -v "$PWD:/src:ro" -w /src node:22-alpine node --check services/web/static/i18n.js
fi
gofmt -w services/web/main.go services/web/i18n_routes.go services/web/i18n_routes_test.go
go test -count=1 ./...
