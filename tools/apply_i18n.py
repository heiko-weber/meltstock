#!/usr/bin/env python3
from pathlib import Path
html=Path('services/web/static/materials.html')
main=Path('services/web/main.go')
a=html.read_text(encoding='utf-8');b=main.read_text(encoding='utf-8')
if 'src="/i18n.js"' in a and 'addI18nRoutes(mux)' in b:
 print('WEB-2c.2h already integrated');raise SystemExit(0)
if a.count('</head>')!=1 or b.count('addMaterialsPage(mux, materials)')!=1:
 raise SystemExit('Expected current sources differ; no files modified')
a=a.replace('</head>','<script defer src="/i18n.js"></script></head>',1)
b=b.replace('addMaterialsPage(mux, materials)','addI18nRoutes(mux)\n addMaterialsPage(mux, materials)',1)
html.write_text(a,encoding='utf-8');main.write_text(b,encoding='utf-8')
print('Language assets and browser detection integrated.')
