#!/usr/bin/env python3
from pathlib import Path
p=Path('services/web/main.go')
s=p.read_text()
if 'addMaterialsPage(mux,' in s:
 print('Materials page already registered');raise SystemExit(0)
anchor='mux.HandleFunc("GET /",'
if s.count(anchor)!=1:raise SystemExit('Expected web router anchor not found; no changes made')
s=s.replace(anchor,'addMaterialsPage(mux, materials)\n '+anchor,1)
p.write_text(s)
print('Materials page and same-origin search proxy registered.')
