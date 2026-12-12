#!/usr/bin/env bash
set -euo pipefail
cd /net/storage/bigShare/gitRepo/meltstock
python3 -m py_compile tools/prepare-catalog-source.py
reference/openprinttag-database/.venv/bin/python -c 'import jsonschema, yaml, referencing; print("venv dependencies OK")'
python3 tools/prepare-catalog-source.py
printf 'WEB-2d interpreter fix checks passed.\n'
