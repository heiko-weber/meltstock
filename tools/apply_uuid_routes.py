#!/usr/bin/env python3
from pathlib import Path
p=Path('services/materials/main.go')
s=p.read_text()
if 'addUUIDRoutes(mux,' in s:
 print('UUID routes already registered')
 raise SystemExit(0)
anchor='return mux'
if s.count(anchor)!=1:
 raise SystemExit('Expected router anchor missing; no changes made')
s=s.replace(anchor,'addUUIDRoutes(mux, os.Getenv("MATERIALS_UUID_INDEX"), os.Getenv("MATERIALS_CATALOG_ROOT"))\n '+anchor,1)
p.write_text(s)
print('UUID routes registered without removing legacy SHA-256 endpoints')
