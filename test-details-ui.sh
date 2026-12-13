#!/usr/bin/env bash
set -euo pipefail
cd /net/storage/bigShare/gitRepo/meltstock
python3 -m py_compile tools/apply_details_labels.py
python3 - <<'PY'
from pathlib import Path
s=Path('services/web/static/materials.html').read_text()
assert 'function prettyProperties(' in s
assert 'Tags:prettyTags(m.tags)' in s
assert "prettyProperties(m.properties||{})" in s
print('WEB-2c.2g HTML integration checks passed')
PY
go test -count=1 ./...
