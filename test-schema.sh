#!/usr/bin/env bash
set -euo pipefail
cd /net/storage/bigShare/gitRepo/meltstock
python3 tools/check_inventory_schema.py
printf 'No Docker volumes or running inventory data changed.\n'
