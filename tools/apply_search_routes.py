#!/usr/bin/env python3
from pathlib import Path
p=Path('services/materials/main.go')
s=p.read_text()
if 'addSearchRoutes(mux,' in s:
 print('Search route already integrated');raise SystemExit(0)
anchor='return mux'
if s.count(anchor)!=1:raise SystemExit('Router anchor differs; no changes made')
s=s.replace(anchor,'addSearchRoutes(mux, searchIndexPath())\n '+anchor,1)
p.write_text(s)
print('Search route registered; existing API routes retained')
