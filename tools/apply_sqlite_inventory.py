#!/usr/bin/env python3
from pathlib import Path
p=Path('services/inventory/main.go');s=p.read_text()
if 'openSQLiteInventory(dir)' in s:print('Already integrated');raise SystemExit(0)
anchor='store,err:=openInventoryStore(dir);if err!=nil{log.Fatal(err)}'
if s.count(anchor)!=1:raise SystemExit('Inventory entrypoint differs; no changes made')
s=s.replace(anchor,anchor+'\n sqliteStore,err:=openSQLiteInventory(dir);if err!=nil{log.Fatal(err)}\n defer sqliteStore.close()',1)
p.write_text(s)
print('SQLite migration startup integrated; existing storage.json preserved')
