#!/usr/bin/env bash
set -euo pipefail
cd /net/storage/bigShare/gitRepo/meltstock
python3 -m py_compile tools/search-qa.py
python3 tools/search-qa.py
