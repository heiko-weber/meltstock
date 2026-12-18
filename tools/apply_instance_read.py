#!/usr/bin/env python3
from pathlib import Path
p=Path('services/inventory/main.go');s=p.read_text()
if 'addInstanceReadRoutes(' in s:print('Already integrated');raise SystemExit(0)
old='func inventoryRouter(store *inventoryStore) http.Handler {'
if s.count(old)!=1 or s.count('return mux')!=1 or s.count('inventoryRouter(store)')!=1:raise SystemExit('Inventory entrypoint differs; no changes made')
s=s.replace(old,'func inventoryRouter(store *inventoryStore, sqliteStore *sqliteInventory) http.Handler {',1)
s=s.replace('return mux','addInstanceReadRoutes(mux, sqliteStore)\n return mux',1)
s=s.replace('inventoryRouter(store)','inventoryRouter(store, sqliteStore)',1)
p.write_text(s)
print('Read-only instance routes registered; no write API added')
